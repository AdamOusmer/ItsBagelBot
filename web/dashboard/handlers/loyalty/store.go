// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package loyalty

import (
	"context"
	"errors"
	"math"
	"strings"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/services"
)

const (
	maxRate       = 1_000_000
	minTierRate   = 100
	maxTierRate   = 1000
	maxPointsName = 32
)

type loyaltyConfig struct {
	PointsName         string  `json:"pointsName"`
	SubPoints          float64 `json:"subPoints"`
	ResubPoints        float64 `json:"resubPoints"`
	GiftSubPoints      float64 `json:"giftSubPoints"`
	CheerPointsPer100  float64 `json:"cheerPointsPer100"`
	WatchPointsPerTick float64 `json:"watchPointsPerTick"`
	ModSetPoints       float64 `json:"modSetPoints"`
	ModAdjustPoints    float64 `json:"modAdjustPoints"`
	ViewerTransfers    float64 `json:"viewerTransfers"`
	StreamerPoints     float64 `json:"streamerPoints"`
	WatchSubBonus      bool    `json:"watchSubBonus"`
	WatchTier1Percent  float64 `json:"watchTier1Percent"`
	WatchTier2Percent  float64 `json:"watchTier2Percent"`
	WatchTier3Percent  float64 `json:"watchTier3Percent"`
}

type loyaltyView struct {
	Enabled          bool
	Config           loyaltyConfig
	DisabledTriggers string
}

func loyaltyAllowedTriggers() catalog.TriggerSet {
	def, _ := catalog.Module(catalog.ModLoyalty)
	return def.AllowedTriggers()
}

func rate(v any) float64 { return finiteOrZero(numberOf(v)) }

func readLoyalty(ctx context.Context, svc *services.Services, userID string) (loyaltyView, error) {
	blob, err := svc.ReadModuleBlob(ctx, userID, catalog.ModLoyalty)
	if err != nil {
		return loyaltyView{}, err
	}
	raw, enabled := blob.Configs, blob.Enabled
	config := loyaltyConfig{
		PointsName: services.JSString(raw["pointsName"]), WatchSubBonus: raw["watchSubBonus"] == true,
		SubPoints: rate(raw["subPoints"]), ResubPoints: rate(raw["resubPoints"]), GiftSubPoints: rate(raw["giftSubPoints"]),
		CheerPointsPer100: rate(raw["cheerPointsPer100"]), WatchPointsPerTick: rate(raw["watchPointsPerTick"]),
		ModSetPoints: rate(raw["modSetPoints"]), ModAdjustPoints: rate(raw["modAdjustPoints"]),
		ViewerTransfers: rate(raw["viewerTransfers"]), StreamerPoints: rate(raw["streamerPoints"]),
		WatchTier1Percent: rate(raw["watchTier1Percent"]), WatchTier2Percent: rate(raw["watchTier2Percent"]),
		WatchTier3Percent: rate(raw["watchTier3Percent"]),
	}
	return loyaltyView{Enabled: enabled, Config: config, DisabledTriggers: services.JSString(raw[catalog.DisabledTriggersKey])}, nil
}

func (c loyaltyConfig) partial() map[string]any {
	return map[string]any{
		"pointsName":         c.PointsName,
		"watchSubBonus":      c.WatchSubBonus,
		"subPoints":          c.SubPoints,
		"resubPoints":        c.ResubPoints,
		"giftSubPoints":      c.GiftSubPoints,
		"cheerPointsPer100":  c.CheerPointsPer100,
		"watchPointsPerTick": c.WatchPointsPerTick,
		"modSetPoints":       c.ModSetPoints,
		"modAdjustPoints":    c.ModAdjustPoints,
		"viewerTransfers":    c.ViewerTransfers,
		"streamerPoints":     c.StreamerPoints,
		"watchTier1Percent":  c.WatchTier1Percent,
		"watchTier2Percent":  c.WatchTier2Percent,
		"watchTier3Percent":  c.WatchTier3Percent,
	}
}

func writeLoyaltyConfig(ctx context.Context, svc *services.Services, userID string, config loyaltyConfig) (conflict bool, err error) {
	rows, err := svc.ListModulesForEditing(ctx, userID)
	if err != nil {
		return false, err
	}
	row := commands.ModuleRow(rows, catalog.ModLoyalty)
	_, revision := services.ModuleEditState(row)
	patch := services.ModulePatch{UserID: userID, Name: catalog.ModLoyalty, IsEnabled: row != nil && row.IsEnabled, Partial: config.partial(), ExpectedRev: &revision}
	result, err := svc.PatchModule(ctx, patch)
	return result.Conflict, err
}

func writeLoyaltyTriggers(ctx context.Context, svc *services.Services, userID, raw string) (string, error) {
	normalized := catalog.ToggleTriggersInList(raw, nil, true, loyaltyAllowedTriggers())
	err := svc.PatchModuleConfig(ctx, userID, catalog.ModLoyalty, map[string]any{catalog.DisabledTriggersKey: normalized})
	return normalized, err
}

func clampRate(raw any) float64 {
	n := math.Trunc(finiteOrZero(numberOf(raw)))
	if n < 0 {
		return -1
	}
	return math.Min(maxRate, n)
}

func permValue(raw any) float64 {
	if math.Trunc(finiteOrZero(numberOf(raw))) < 0 {
		return -1
	}
	return 0
}

func tierPercent(raw any) float64 {
	n := math.Trunc(finiteOrZero(numberOf(raw)))
	if n == 0 {
		return 0
	}
	return math.Min(maxTierRate, math.Max(minTierRate, n))
}

func parseConfig(raw string) (loyaltyConfig, bool, error) {
	var decoded any
	if codec.UnmarshalFromString(raw, &decoded) != nil {
		return loyaltyConfig{}, false, nil
	}
	if decoded == nil {
		return loyaltyConfig{}, false, errors.New("loyalty config is null")
	}
	obj, _ := decoded.(map[string]any)
	return loyaltyConfig{
		PointsName:         kit.UTF16Prefix(strings.TrimSpace(services.JSString(obj["pointsName"])), maxPointsName),
		SubPoints:          clampRate(obj["subPoints"]),
		ResubPoints:        clampRate(obj["resubPoints"]),
		GiftSubPoints:      clampRate(obj["giftSubPoints"]),
		CheerPointsPer100:  clampRate(obj["cheerPointsPer100"]),
		WatchPointsPerTick: clampRate(obj["watchPointsPerTick"]),
		ModSetPoints:       permValue(obj["modSetPoints"]),
		ModAdjustPoints:    permValue(obj["modAdjustPoints"]),
		ViewerTransfers:    permValue(obj["viewerTransfers"]),
		StreamerPoints:     permValue(obj["streamerPoints"]),
		WatchSubBonus:      obj["watchSubBonus"] == true,
		WatchTier1Percent:  tierPercent(obj["watchTier1Percent"]),
		WatchTier2Percent:  tierPercent(obj["watchTier2Percent"]),
		WatchTier3Percent:  tierPercent(obj["watchTier3Percent"]),
	}, true, nil
}
