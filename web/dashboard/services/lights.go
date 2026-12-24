// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"errors"
	"strings"
	"time"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
)

const (
	LightGroupMin     = 2
	LightGroupMax     = 32
	LightGroupNameMax = 60

	lightsKeyTimeout  = 3 * time.Second
	lightsListTimeout = 9 * time.Second
	lightPrompt       = "Type a colour: a name like blue, or a hex code like #00ccff"

	KeyRejected = "key_rejected"
	Unreachable = "unreachable"
)

var LightColorNames = []string{"red", "orange", "yellow", "green", "lime", "teal", "cyan", "blue", "navy", "purple", "violet", "indigo", "pink", "magenta", "white", "warm", "gold"}

type Light struct {
	Device string `json:"device"`
	SKU    string `json:"sku"`
	Name   string `json:"name"`
}

type LightReward struct {
	RewardID string `json:"rewardId"`
	Title    string `json:"title"`
	Cost     int    `json:"cost"`
	Color    string `json:"color"`
	Cooldown int    `json:"cooldown"`
}

type LightRewardBinding struct {
	OnRedeem     string       `json:"onRedeem"`
	RewardID     string       `json:"rewardId"`
	Reward       *LightReward `json:"reward"`
	AllowOffline bool         `json:"allowOffline"`
	AllowOff     bool         `json:"allowOff"`
	ReplyMessage string       `json:"replyMessage"`
}

type LightBinding struct {
	LightRewardBinding
	Device     string `json:"device"`
	SKU        string `json:"sku"`
	DeviceName string `json:"deviceName"`
}

type LightGroup struct {
	LightRewardBinding
	Name   string  `json:"name"`
	Lights []Light `json:"lights"`
}

type LightConnection struct {
	KeyPresent     bool
	KeyUnknown     bool
	NeedsReconnect bool
}

type LightView struct {
	LightConnection
	Enabled  bool
	Bindings []LightBinding
	Groups   []LightGroup
}

type LightGroupInput struct {
	RewardID string
	Name     string
	Lights   []Light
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

type LightDeviceList struct {
	Devices []gossiprpc.LightDevice `json:"devices"`
	Error   string                  `json:"error,omitempty"`
	Code    string                  `json:"code,omitempty"`
}

type LightScenesResult struct {
	Scenes []gossiprpc.LightScene `json:"scenes"`
	Error  string                 `json:"error,omitempty"`
	Code   string                 `json:"code,omitempty"`
}

type LightTarget struct{ Device, SKU string }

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

func readRewardBinding(configs map[string]any) LightRewardBinding {
	binding := LightRewardBinding{
		OnRedeem:     coerceOnRedeem(configs["onRedeem"]),
		RewardID:     asText(configs["rewardId"]),
		AllowOffline: configs["allowOffline"] == true,
		AllowOff:     configs["allowOff"] == true,
		ReplyMessage: asText(configs["replyMessage"]),
	}
	if reward := asObject(configs["reward"]); reward != nil {
		binding.Reward = &LightReward{
			RewardID: asText(reward["rewardId"]), Title: asText(reward["title"]), Cost: asNumber(reward["cost"]),
			Color: asText(reward["color"]), Cooldown: asNumber(reward["cooldown"]),
		}
	}
	return binding
}

func readBinding(configs map[string]any) LightBinding {
	return LightBinding{
		LightRewardBinding: readRewardBinding(configs),
		Device:             asText(configs["device"]), SKU: asText(configs["sku"]), DeviceName: asText(configs["deviceName"]),
	}
}

func readLights(value any) []Light {
	items, _ := value.([]any)
	seen := map[string]bool{}
	lights := []Light{}
	for _, item := range items {
		entry := asObject(item)
		light := Light{Device: strings.TrimSpace(asText(entry["device"])), SKU: strings.TrimSpace(asText(entry["sku"])), Name: strings.TrimSpace(asText(entry["name"]))}
		incomplete := light.Device == "" || light.SKU == ""
		if incomplete || seen[light.Device] {
			continue
		}
		seen[light.Device] = true
		lights = append(lights, light)
	}
	return lights
}

func readGroups(configs map[string]any) []LightGroup {
	items, _ := configs["groups"].([]any)
	groups := []LightGroup{}
	for _, item := range items {
		entry := asObject(item)
		group := LightGroup{LightRewardBinding: readRewardBinding(entry), Name: asText(entry["name"]), Lights: readLights(entry["lights"])}
		if group.RewardID != "" && len(group.Lights) > 0 {
			groups = append(groups, group)
		}
	}
	return groups
}

func readBindings(configs map[string]any) []LightBinding {
	bindings := []LightBinding{}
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

func ParseGroupLights(raw string) ([]Light, bool) {
	var value any
	if codec.UnmarshalFromString(raw, &value) != nil {
		return nil, false
	}
	lights := readLights(value)
	return lights, len(lights) >= LightGroupMin && len(lights) <= LightGroupMax
}

type LightStore struct {
	svc    *Services
	brand  string
	userID string
}

func (s *Services) LightStore(brand, userID string) *LightStore {
	return &LightStore{svc: s, brand: brand, userID: userID}
}

func (g *LightStore) Connection(ctx context.Context) LightConnection {
	if g.brand == catalog.ModHue {
		return g.svc.hueConnection(ctx, g.userID)
	}
	return g.svc.goveeConnection(ctx, g.userID)
}

func (g *LightStore) Read(ctx context.Context) (LightView, error) {
	blob, err := g.svc.ReadModuleBlob(ctx, g.userID, g.brand)
	if err != nil {
		return LightView{}, err
	}
	return LightView{LightConnection: g.Connection(ctx), Enabled: blob.Enabled, Bindings: readBindings(blob.Configs), Groups: readGroups(blob.Configs)}, nil
}

func (g *LightStore) writeConfig(ctx context.Context, view LightView) error {
	_, err := g.svc.PatchModule(ctx, ModulePatch{
		UserID:    g.userID,
		Name:      g.brand,
		IsEnabled: view.Enabled,
		Partial:   map[string]any{"bindings": view.Bindings, "groups": view.Groups},
	})
	return err
}

func (g *LightStore) SetEnabled(ctx context.Context, enabled bool) error {
	_, err := g.svc.SetModuleEnabled(ctx, g.userID, g.brand, enabled)
	return err
}

func (g *LightStore) lookup(endpoint string, req gossiprpc.Request) rpc.Call {
	req.ChannelID = g.userID
	return rpc.Call{Subject: g.svc.Config.Subjects.Gossip + "." + g.brand + "." + endpoint, Body: req, Timeout: lightsListTimeout}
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
	return fabric.ReadKey(ctx, s.Fabric, key, fabric.PolicyLights, func(ctx context.Context) ([]T, error) {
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

func lightRefusal(message string, keyRejected bool) *lookupError {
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

func (g *LightStore) ListDevices(ctx context.Context) LightDeviceList {
	devices, err := cachedList(ctx, g.svc, g.brand+"-devices:"+g.userID, func(ctx context.Context) ([]gossiprpc.LightDevice, *lookupError, error) {
		reply, err := rpc.Reply[gossiprpc.LightDevicesReply](ctx, g.svc.RPC, g.lookup("devices", gossiprpc.Request{}))
		return reply.Devices, lightRefusal(reply.Error, reply.KeyRejected), err
	})
	if err != nil {
		message, code := lookupFailure(err, "device lookup failed")
		return LightDeviceList{Devices: []gossiprpc.LightDevice{}, Error: message, Code: code}
	}
	if devices == nil {
		devices = []gossiprpc.LightDevice{}
	}
	return LightDeviceList{Devices: devices}
}

func (g *LightStore) ListScenes(ctx context.Context, target LightTarget) LightScenesResult {
	key := g.brand + "-scenes:" + g.userID + ":" + target.SKU + "|" + target.Device
	scenes, err := cachedList(ctx, g.svc, key, func(ctx context.Context) ([]gossiprpc.LightScene, *lookupError, error) {
		reply, err := rpc.Reply[gossiprpc.LightScenesReply](ctx, g.svc.RPC, g.lookup("scenes", gossiprpc.Request{Device: target.Device, SKU: target.SKU}))
		return reply.Scenes, lightRefusal(reply.Error, reply.KeyRejected), err
	})
	if err != nil {
		message, code := lookupFailure(err, "scene lookup failed")
		return LightScenesResult{Scenes: []gossiprpc.LightScene{}, Error: message, Code: code}
	}
	return LightScenesResult{Scenes: scenes}
}
