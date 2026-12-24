// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package kit

import (
	"math"
	"strings"
	"unicode/utf16"
)

func UTF16Prefix(value string, limit int) string {
	units := utf16.Encode([]rune(value))
	if len(units) <= limit {
		return value
	}
	return string(utf16.Decode(units[:limit]))
}

const MaxSafeInteger = 1<<53 - 1

func IsSafeWhole(number float64) bool {
	return number == math.Trunc(number) && math.Abs(number) <= MaxSafeInteger
}

const counterNameUnits = 64

func CounterName(trimmed string) string {
	return UTF16Prefix(strings.ToLower(strings.TrimPrefix(trimmed, "!")), counterNameUnits)
}
