// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"math"
	"strings"

	"ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/dashboard/services"
)

const moduleName = catalog.ModSongqueue

var (
	srPerms = []string{
		string(catalog.PermEveryone), string(catalog.PermSub), string(catalog.PermVIP), string(catalog.PermMod), string(catalog.PermBroadcaster),
	}
	redeemModes = []string{"fulfill", "cancel", "leave"}
)

type SrConfig struct {
	Enabled      bool   `json:"enabled"`
	Perm         string `json:"perm"`
	AllowOffline bool   `json:"allowOffline"`
}

type Reward struct {
	RewardID string  `json:"rewardId"`
	Title    string  `json:"title"`
	Cost     float64 `json:"cost"`
	Color    string  `json:"color"`
	Cooldown float64 `json:"cooldown"`
}

type RedeemConfig struct {
	Enabled      bool    `json:"enabled"`
	RewardID     string  `json:"rewardId"`
	OnRedeem     string  `json:"onRedeem"`
	ReplyMessage string  `json:"replyMessage"`
	Reward       *Reward `json:"reward"`
	AllowOffline bool    `json:"allowOffline"`
}

type Quotas struct {
	Everyone *int `json:"everyone"`
	Sub      *int `json:"sub"`
	VIP      *int `json:"vip"`
	Mod      *int `json:"mod"`
}

type View struct {
	Enabled          bool           `json:"enabled"`
	Revision         int            `json:"revision"`
	Sr               SrConfig       `json:"sr"`
	Redeem           RedeemConfig   `json:"redeem"`
	Quotas           Quotas         `json:"quotas"`
	MaxDepth         *int           `json:"maxDepth"`
	Rules            SongRules      `json:"rules"`
	Blocklist        []SongBlock    `json:"blocklist"`
	BannedViewers    []BannedViewer `json:"bannedViewers"`
	DisabledTriggers string         `json:"disabledTriggers"`
}

type Grant struct {
	Connected      bool
	Scopes         []string
	NeedsReconnect bool
	Unknown        bool
}

type App struct {
	Present  bool   `json:"present"`
	ClientID string `json:"clientId"`
}

func blankSr() SrConfig { return SrConfig{Perm: string(catalog.PermEveryone)} }

func blankRedeem() RedeemConfig { return RedeemConfig{OnRedeem: "fulfill"} }

func blankView() View {
	return View{Sr: blankSr(), Redeem: blankRedeem(), Blocklist: []SongBlock{}, BannedViewers: []BannedViewer{}}
}

func asMap(value any) map[string]any {
	object, _ := value.(map[string]any)
	return object
}

func oneOf(allowed []string, fallback string, value any) string {
	text, _ := value.(string)
	for _, option := range allowed {
		if option == text {
			return text
		}
	}
	return fallback
}

func finite(n float64) bool {
	return !math.IsNaN(n) && !math.IsInf(n, 0)
}

func atLeastOne(n float64) bool {
	return finite(n) && n >= 1
}

func positiveCount(raw any) *int {
	n, ok := countNumber(raw)
	if !ok || !atLeastOne(n) {
		return nil
	}
	whole := int(math.Floor(n))
	return &whole
}

func countNumber(raw any) (float64, bool) {
	switch v := raw.(type) {
	case float64, int, codec.Number:
		return services.JSNumber(v), true
	case string:
		if strings.TrimSpace(v) == "" {
			return 0, false
		}
		return services.JSNumber(v), true
	}
	return 0, false
}

func readSr(raw any) SrConfig {
	object := asMap(raw)
	if object == nil {
		return SrConfig{Enabled: true, Perm: string(catalog.PermEveryone)}
	}
	return SrConfig{Enabled: object["enabled"] != false, Perm: oneOf(srPerms, string(catalog.PermEveryone), object["perm"]), AllowOffline: object["allowOffline"] == true}
}

func readReward(raw any, rewardID string) *Reward {
	object := asMap(raw)
	if object != nil && services.JSString(object["rewardId"]) != "" {
		return &Reward{
			RewardID: services.JSString(object["rewardId"]),
			Title:    services.JSString(object["title"]),
			Cost:     services.JSNumber(object["cost"]),
			Color:    services.JSString(object["color"]),
			Cooldown: services.JSNumber(object["cooldown"]),
		}
	}
	if rewardID != "" {
		return &Reward{RewardID: rewardID}
	}
	return nil
}

func readRedeem(raw any) RedeemConfig {
	object := asMap(raw)
	if object == nil {
		return blankRedeem()
	}
	rewardID := services.JSString(object["rewardId"])
	return RedeemConfig{
		Enabled:      object["enabled"] == true,
		RewardID:     rewardID,
		OnRedeem:     oneOf(redeemModes, "fulfill", object["onRedeem"]),
		ReplyMessage: services.JSString(object["replyMessage"]),
		Reward:       readReward(object["reward"], rewardID),
		AllowOffline: object["allowOffline"] == true,
	}
}

func readQuotas(raw any) Quotas {
	object := asMap(raw)
	return Quotas{Everyone: positiveCount(object["everyone"]), Sub: positiveCount(object["sub"]), VIP: positiveCount(object["vip"]), Mod: positiveCount(object["mod"])}
}

func readView(configs any) View {
	object := asMap(configs)
	return View{
		Sr:               readSr(object["sr"]),
		Redeem:           readRedeem(object["redeem"]),
		Quotas:           readQuotas(object["quotas"]),
		MaxDepth:         positiveCount(object["maxDepth"]),
		Rules:            readRules(object["rules"]),
		Blocklist:        readEntries(object["blocklist"], readBlock),
		BannedViewers:    readEntries(object["bannedViewers"], readBanned),
		DisabledTriggers: services.JSString(object["disabledTriggers"]),
	}
}

func serializeRedeem(redeem RedeemConfig) map[string]any {
	out := map[string]any{
		"enabled":      redeem.Enabled,
		"rewardId":     redeem.RewardID,
		"onRedeem":     redeem.OnRedeem,
		"replyMessage": redeem.ReplyMessage,
		"allowOffline": redeem.AllowOffline,
	}
	if redeem.Reward != nil {
		out["reward"] = redeem.Reward
	}
	return out
}

func serializeSr(sr SrConfig) map[string]any {
	return map[string]any{"enabled": sr.Enabled, "perm": sr.Perm, "allowOffline": sr.AllowOffline}
}

func hasSavedSr(rows []projection.ModuleView) bool {
	row := services.ModuleRow(rows, moduleName)
	return row != nil && asMap(asMap(configsOf(*row))["sr"]) != nil
}

func quotaMap(quotas Quotas) map[string]any {
	return map[string]any{"everyone": quotas.Everyone, "sub": quotas.Sub, "vip": quotas.VIP, "mod": quotas.Mod}
}

func configsOf(row projection.ModuleView) any {
	if len(row.Configs) == 0 {
		return nil
	}
	var configs any
	if err := codec.Unmarshal(row.Configs, &configs); err != nil {
		return nil
	}
	return configs
}

func rowView(rows []projection.ModuleView) View {
	row := services.ModuleRow(rows, moduleName)
	if row == nil {
		return readView(nil)
	}
	view := readView(configsOf(*row))
	view.Enabled = row.IsEnabled
	_, view.Revision = services.ModuleEditState(row)
	return view
}
