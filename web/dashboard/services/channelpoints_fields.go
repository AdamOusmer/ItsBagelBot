// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/dashboard/kit"
)

const (
	RewardTitleMax    = 45
	RewardCostMin     = 1
	RewardCostMax     = 10_000_000
	RewardCooldownMax = 604_800
	RewardReplyMax    = 200

	counterNameMax = 64
)

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func NormalizeCounterName(value string) string {
	return kit.UTF16Prefix(strings.ToLower(strings.TrimPrefix(importer.TrimJS(value), "!")), counterNameMax)
}

func IsHexColor(value string) bool { return hexColor.MatchString(value) }

func IsValidRewardTitle(title string) bool {
	length := importer.UTF16Len(title)
	return length > 0 && length <= RewardTitleMax
}

func isFinite(n float64) bool { return !math.IsNaN(n) && !math.IsInf(n, 0) }

type jsFloat = float64

func within(n, lowest, highest jsFloat) bool { return n >= lowest && n <= highest }

func IsValidRewardCost(cost float64) bool {
	return isFinite(cost) && within(cost, RewardCostMin, RewardCostMax)
}

func WholeBetween(n, lowest, highest jsFloat) bool {
	if !isFinite(n) || n != math.Trunc(n) {
		return false
	}
	return within(n, lowest, highest)
}

func stringNumber(value string) float64 {
	trimmed := importer.TrimJS(value)
	if trimmed == "" {
		return 0
	}
	n, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return math.NaN()
	}
	return n
}

func numberFloat(number codec.Number) float64 {
	n, err := number.Float64()
	if err != nil {
		return math.NaN()
	}
	return n
}

func boolFloat(on bool) float64 {
	if on {
		return 1
	}
	return 0
}

func JSNumber(value any) float64 {
	switch typed := value.(type) {
	case nil:
		return 0
	case float64:
		return typed
	case int:
		return float64(typed)
	case codec.Number:
		return numberFloat(typed)
	case bool:
		return boolFloat(typed)
	case string:
		return stringNumber(typed)
	}
	return math.NaN()
}

func ClampInt(value any, lowest, highest, fallback int) int {
	n := math.Trunc(JSNumber(value))
	if !isFinite(n) {
		return fallback
	}
	return int(min(float64(highest), max(float64(lowest), n)))
}

func wholeInt(n float64) int {
	if !isFinite(n) {
		return 0
	}
	return int(math.Trunc(n))
}

func numberText(n float64) string {
	if math.IsNaN(n) {
		return "NaN"
	}
	return strconv.FormatFloat(n, 'f', -1, 64)
}

func JSString(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case float64:
		return numberText(typed)
	case int, codec.Number:
		return numberText(JSNumber(typed))
	case bool:
		return strconv.FormatBool(typed)
	case []any:
		parts := make([]string, len(typed))
		for i, item := range typed {
			parts[i] = JSString(item)
		}
		return strings.Join(parts, ",")
	}
	return "[object Object]"
}
