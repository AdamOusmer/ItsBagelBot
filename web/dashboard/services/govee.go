// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"ItsBagelBot/internal/domain/invalidate"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	goveerpc "ItsBagelBot/internal/domain/rpc/govee"
	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
)

const (
	GoveeGroupMinLights = 2
	GoveeGroupMaxLights = 32
	GoveeGroupNameMax   = 60

	goveeKeyTimeout  = 3 * time.Second
	goveeListTimeout = 9 * time.Second
	goveePrompt      = "Type a colour: a name like blue, or a hex code like #00ccff"

	KeyInvalid   = "key_invalid"
	KeyUnchecked = "key_unchecked"
	KeyRejected  = "key_rejected"
	Unreachable  = "unreachable"
)

var GoveeColorNames = []string{"red", "orange", "yellow", "green", "lime", "teal", "cyan", "blue", "navy", "purple", "violet", "indigo", "pink", "magenta", "white", "warm", "gold"}

type GoveeLight struct {
	Device string `json:"device"`
	SKU    string `json:"sku"`
	Name   string `json:"name"`
}

type GoveeReward struct {
	RewardID string `json:"rewardId"`
	Title    string `json:"title"`
	Cost     int    `json:"cost"`
	Color    string `json:"color"`
	Cooldown int    `json:"cooldown"`
}

type GoveeRewardBinding struct {
	OnRedeem     string       `json:"onRedeem"`
	RewardID     string       `json:"rewardId"`
	Reward       *GoveeReward `json:"reward"`
	AllowOffline bool         `json:"allowOffline"`
	AllowOff     bool         `json:"allowOff"`
	ReplyMessage string       `json:"replyMessage"`
}

type GoveeBinding struct {
	GoveeRewardBinding
	Device     string `json:"device"`
	SKU        string `json:"sku"`
	DeviceName string `json:"deviceName"`
}

type GoveeGroup struct {
	GoveeRewardBinding
	Name   string       `json:"name"`
	Lights []GoveeLight `json:"lights"`
}

type GoveeView struct {
	Enabled    bool           `json:"enabled"`
	KeyPresent bool           `json:"keyPresent"`
	KeyUnknown bool           `json:"keyUnknown"`
	Bindings   []GoveeBinding `json:"bindings"`
	Groups     []GoveeGroup   `json:"groups"`
}

type GoveeGroupInput struct {
	RewardID string
	Name     string
	Lights   []GoveeLight
}

type RewardCore struct {
	Title        string
	Cost         int
	OnRedeem     string
	Color        string
	Cooldown     int
	ReplyMessage string
}

type RewardDraft struct {
	RewardCore
	AllowOff     bool
	AllowOffline bool
}

type GoveeKeyResult struct {
	Error string
	Code  string
}

func (r GoveeKeyResult) OK() bool { return r.Error == "" && r.Code == "" }

type GoveeDeviceList struct {
	Devices []gossiprpc.GoveeDevice `json:"devices"`
	Error   string                  `json:"error,omitempty"`
	Code    string                  `json:"code,omitempty"`
}

type GoveeScenesResult struct {
	Scenes []gossiprpc.GoveeScene `json:"scenes"`
	Error  string                 `json:"error,omitempty"`
	Code   string                 `json:"code,omitempty"`
}

type GoveeTarget struct{ Device, SKU string }

type lookupError struct {
	message     string
	keyRejected bool
}

func (e *lookupError) Error() string { return e.message }

func asText(value any) string {
	text, _ := value.(string)
	return text
}

func asNumber(value any) int {
	number, _ := value.(float64)
	return int(number)
}

func asObject(value any) map[string]any {
	object, _ := value.(map[string]any)
	return object
}

func coerceOnRedeem(value any) string {
	if text := asText(value); text == "cancel" || text == "leave" {
		return text
	}
	return "fulfill"
}

func readRewardBinding(configs map[string]any) GoveeRewardBinding {
	binding := GoveeRewardBinding{
		OnRedeem:     coerceOnRedeem(configs["onRedeem"]),
		RewardID:     asText(configs["rewardId"]),
		AllowOffline: configs["allowOffline"] == true,
		AllowOff:     configs["allowOff"] == true,
		ReplyMessage: asText(configs["replyMessage"]),
	}
	if reward := asObject(configs["reward"]); reward != nil {
		binding.Reward = &GoveeReward{
			RewardID: asText(reward["rewardId"]), Title: asText(reward["title"]), Cost: asNumber(reward["cost"]),
			Color: asText(reward["color"]), Cooldown: asNumber(reward["cooldown"]),
		}
	}
	return binding
}

func readBinding(configs map[string]any) GoveeBinding {
	return GoveeBinding{
		GoveeRewardBinding: readRewardBinding(configs),
		Device:             asText(configs["device"]), SKU: asText(configs["sku"]), DeviceName: asText(configs["deviceName"]),
	}
}

func readLights(value any) []GoveeLight {
	items, _ := value.([]any)
	seen := map[string]bool{}
	lights := []GoveeLight{}
	for _, item := range items {
		entry := asObject(item)
		light := GoveeLight{Device: strings.TrimSpace(asText(entry["device"])), SKU: strings.TrimSpace(asText(entry["sku"])), Name: strings.TrimSpace(asText(entry["name"]))}
		incomplete := light.Device == "" || light.SKU == ""
		if incomplete || seen[light.Device] {
			continue
		}
		seen[light.Device] = true
		lights = append(lights, light)
	}
	return lights
}

func readGroups(configs map[string]any) []GoveeGroup {
	items, _ := configs["groups"].([]any)
	groups := []GoveeGroup{}
	for _, item := range items {
		entry := asObject(item)
		group := GoveeGroup{GoveeRewardBinding: readRewardBinding(entry), Name: asText(entry["name"]), Lights: readLights(entry["lights"])}
		if group.RewardID != "" && len(group.Lights) > 0 {
			groups = append(groups, group)
		}
	}
	return groups
}

func readBindings(configs map[string]any) []GoveeBinding {
	bindings := []GoveeBinding{}
	items, isList := configs["bindings"].([]any)
	if !isList {
		items = []any{configs}
	}
	for _, item := range items {
		if binding := readBinding(asObject(item)); binding.Device != "" {
			bindings = append(bindings, binding)
		}
	}
	return bindings
}

func ParseGroupLights(raw string) ([]GoveeLight, bool) {
	var value any
	if codec.UnmarshalFromString(raw, &value) != nil {
		return nil, false
	}
	lights := readLights(value)
	return lights, len(lights) >= GoveeGroupMinLights && len(lights) <= GoveeGroupMaxLights
}

type GoveeStore struct {
	svc    *Services
	userID string
}

func (s *Services) GoveeStore(userID string) *GoveeStore { return &GoveeStore{svc: s, userID: userID} }

func (g *GoveeStore) keyStatus(ctx context.Context) (present, unknown bool) {
	reply, err := rpc.Request[goveerpc.KeyStatusReply](ctx, g.svc.RPC, rpc.Call{Subject: g.svc.Config.Subjects.GoveeKey + ".status", Body: goveerpc.KeyStatusRequest{UserID: g.userID}, Timeout: goveeKeyTimeout})
	if err != nil {
		return false, true
	}
	return reply.Present, false
}

func goveeViewOf(blob ModuleBlob) GoveeView {
	return GoveeView{Enabled: blob.Enabled, Bindings: readBindings(blob.Configs), Groups: readGroups(blob.Configs)}
}

func (g *GoveeStore) Read(ctx context.Context) (GoveeView, error) {
	blob, err := g.svc.ReadModuleBlob(ctx, g.userID, catalog.ModGovee)
	if err != nil {
		return GoveeView{}, err
	}
	view := goveeViewOf(blob)
	view.KeyPresent, view.KeyUnknown = g.keyStatus(ctx)
	return view, nil
}

func (g *GoveeStore) stored(ctx context.Context) (GoveeView, error) {
	rows, err := g.svc.ListModulesForEditing(ctx, g.userID)
	return goveeViewOf(ModuleBlobFromRows(rows, catalog.ModGovee)), err
}

func (g *GoveeStore) editConfig(ctx context.Context, edit func(*GoveeView)) error {
	return g.svc.editModule(ctx, g.userID, catalog.ModGovee, func(rows []contract.ModuleView) (ModulePatch, error) {
		view := goveeViewOf(ModuleBlobFromRows(rows, catalog.ModGovee))
		edit(&view)
		return ModulePatch{IsEnabled: view.Enabled, Partial: map[string]any{"bindings": view.Bindings, "groups": view.Groups}}, nil
	})
}

func (g *GoveeStore) mutateKey(ctx context.Context, verb string, body any) (GoveeKeyResult, error) {
	reply, err := rpc.Reply[goveerpc.KeyMutateReply](ctx, g.svc.RPC, rpc.Call{Subject: g.svc.Config.Subjects.GoveeKey + "." + verb, Body: body, Timeout: goveeKeyTimeout})
	if err != nil || reply.Error != "" {
		return GoveeKeyResult{Error: reply.Error}, err
	}
	g.svc.Fabric.Broadcast(ctx, invalidate.ScopeModules, g.userID)
	return GoveeKeyResult{}, nil
}

func (g *GoveeStore) keyWorks(ctx context.Context, key string) string {
	reply, err := rpc.Reply[gossiprpc.GoveeDevicesReply](ctx, g.svc.RPC, rpc.Call{Subject: g.svc.Config.Subjects.Gossip + ".govee.devices", Body: gossiprpc.Request{ChannelID: g.userID, GoveeKey: key, Fresh: true}, Timeout: goveeListTimeout})
	switch {
	case err != nil:
		return Unreachable
	case reply.Devices != nil:
		return "ok"
	case reply.KeyRejected:
		return "rejected"
	}
	return Unreachable
}

func (g *GoveeStore) SetKey(ctx context.Context, key string) (GoveeKeyResult, error) {
	check := g.keyWorks(ctx, key)
	if check == "rejected" {
		return GoveeKeyResult{Code: KeyInvalid}, nil
	}
	set, err := g.mutateKey(ctx, "set", goveerpc.KeySetRequest{UserID: g.userID, Key: key})
	if err != nil || !set.OK() {
		return set, err
	}
	if check == Unreachable {
		return GoveeKeyResult{Code: KeyUnchecked}, nil
	}
	return GoveeKeyResult{}, nil
}

func (g *GoveeStore) ClearKey(ctx context.Context) (GoveeKeyResult, error) {
	return g.mutateKey(ctx, "clear", goveerpc.KeyClearRequest{UserID: g.userID})
}

func (g *GoveeStore) SetEnabled(ctx context.Context, enabled bool) error {
	_, err := g.svc.SetModuleEnabled(ctx, g.userID, catalog.ModGovee, enabled)
	return err
}

func lookupFailure(err error, fallback string) (string, string) {
	message := fallback
	var lookup *lookupError
	code := Unreachable
	if errors.As(err, &lookup) {
		message = lookup.message
		if lookup.keyRejected {
			code = KeyRejected
		}
	} else if err != nil {
		message = err.Error()
	}
	return message, code
}

func cachedList[T any](ctx context.Context, s *Services, key string, fetch func(context.Context) ([]T, *lookupError, error)) ([]T, error) {
	return fabric.ReadKey(ctx, s.Fabric, key, fabric.PolicyGovee, func(ctx context.Context) ([]T, error) {
		list, refusal, err := fetch(ctx)
		if err != nil {
			return nil, err
		}
		if refusal != nil {
			return nil, refusal
		}
		if list == nil {
			list = []T{}
		}
		return list, nil
	})
}

func goveeRefusal(message string, keyRejected bool) *lookupError {
	if keyRejected {
		if message == "" {
			message = "key rejected"
		}
		return &lookupError{message: message, keyRejected: true}
	}
	if message != "" {
		return &lookupError{message: message}
	}
	return nil
}

func (g *GoveeStore) ListDevices(ctx context.Context) GoveeDeviceList {
	devices, err := cachedList(ctx, g.svc, fabric.FamilyGoveeDevices.Key(g.userID), func(ctx context.Context) ([]gossiprpc.GoveeDevice, *lookupError, error) {
		reply, err := rpc.Reply[gossiprpc.GoveeDevicesReply](ctx, g.svc.RPC, rpc.Call{Subject: g.svc.Config.Subjects.Gossip + ".govee.devices", Body: gossiprpc.Request{ChannelID: g.userID}, Timeout: goveeListTimeout})
		return reply.Devices, goveeRefusal(reply.Error, reply.KeyRejected), err
	})
	if err != nil {
		message, code := lookupFailure(err, "device lookup failed")
		return GoveeDeviceList{Devices: []gossiprpc.GoveeDevice{}, Error: message, Code: code}
	}
	if devices == nil {
		devices = []gossiprpc.GoveeDevice{}
	}
	return GoveeDeviceList{Devices: devices}
}

func (g *GoveeStore) ListScenes(ctx context.Context, target GoveeTarget) GoveeScenesResult {
	key := fabric.FamilyGoveeScenes.Key(g.userID) + ":" + target.SKU + "|" + target.Device
	scenes, err := cachedList(ctx, g.svc, key, func(ctx context.Context) ([]gossiprpc.GoveeScene, *lookupError, error) {
		request := gossiprpc.Request{ChannelID: g.userID, Device: target.Device, SKU: target.SKU}
		reply, err := rpc.Reply[gossiprpc.GoveeScenesReply](ctx, g.svc.RPC, rpc.Call{Subject: g.svc.Config.Subjects.Gossip + ".govee.scenes", Body: request, Timeout: goveeListTimeout})
		return reply.Scenes, goveeRefusal(reply.Error, reply.KeyRejected), err
	})
	if err != nil {
		message, code := lookupFailure(err, "scene lookup failed")
		return GoveeScenesResult{Scenes: []gossiprpc.GoveeScene{}, Error: message, Code: code}
	}
	return GoveeScenesResult{Scenes: scenes}
}
