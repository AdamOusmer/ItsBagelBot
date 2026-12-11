// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engagement

import (
	"strconv"

	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/dashboard/kit"
)

func SafeInt(raw string) (int64, bool) {
	text := importer.TrimJS(raw)
	if text == "" {
		return 0, true
	}
	number, err := strconv.ParseFloat(text, 64)
	if err != nil || !kit.IsSafeWhole(number) {
		return 0, false
	}
	return int64(number), true
}
