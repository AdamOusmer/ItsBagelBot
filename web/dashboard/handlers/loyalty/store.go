// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package loyalty

import (
	"errors"
	"math"
	"strings"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/console/kit"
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

func rate(v any) float64 { return finiteOrZero(numberOf(v)) }

func loyaltyFromBlob(blob services.ModuleBlob) loyaltyView {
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
	return loyaltyView{Enabled: enabled, Config: config, DisabledTriggers: services.JSString(raw[catalog.DisabledTriggersKey])}
}

var savedFields = map[string]func(any) any{
	"pointsName":         pointsName,
	"watchSubBonus":      func(raw any) any { return raw == true },
	"subPoints":          clampRate,
	"resubPoints":        clampRate,
	"giftSubPoints":      clampRate,
	"cheerPointsPer100":  clampRate,
	"watchPointsPerTick": clampRate,
	"modSetPoints":       permValue,
	"modAdjustPoints":    permValue,
	"viewerTransfers":    permValue,
	"streamerPoints":     permValue,
	"watchTier1Percent":  tierPercent,
	"watchTier2Percent":  tierPercent,
	"watchTier3Percent":  tierPercent,
}

func pointsName(raw any) any {
	return kit.UTF16Prefix(strings.TrimSpace(services.JSString(raw)), maxPointsName)
}

func clampRate(raw any) any {
	n := math.Trunc(finiteOrZero(numberOf(raw)))
	return math.Min(maxRate, math.Max(-1, n))
}

func permValue(raw any) any {
	if math.Trunc(finiteOrZero(numberOf(raw))) < 0 {
		return -1.0
	}
	return 0.0
}

func tierPercent(raw any) any {
	n := math.Trunc(finiteOrZero(numberOf(raw)))
	if n == 0 {
		return 0.0
	}
	return math.Min(maxTierRate, math.Max(minTierRate, n))
}

func changedSince(before map[string]any, partial map[string]any, stored codec.RawMessage) bool {
	current := map[string]any{}
	_ = codec.Unmarshal(stored, &current)
	for key := range partial {
		read := savedFields[key]
		opened, sent := before[key]
		if sent && read(opened) != read(current[key]) {
			return true
		}
	}
	return false
}

func parseConfig(raw string) (map[string]any, bool, error) {
	var decoded any
	if codec.UnmarshalFromString(raw, &decoded) != nil {
		return nil, false, nil
	}
	if decoded == nil {
		return nil, false, errors.New("loyalty config is null")
	}
	posted, _ := decoded.(map[string]any)
	partial := map[string]any{}
	for key, value := range posted {
		if read, known := savedFields[key]; known {
			partial[key] = read(value)
		}
	}
	return partial, true, nil
}
