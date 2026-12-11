// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer

import (
	"regexp"
	"strings"
)

const (
	FetchNameMax       = 32
	maxFetchSlugSuffix = 5
)

type FetchSlugSource string

const (
	FetchSlugSE       FetchSlugSource = "se"
	FetchSlugMoobot   FetchSlugSource = "moobot"
	FetchSlugNightbot FetchSlugSource = "nightbot"
	FetchSlugFossabot FetchSlugSource = "fossabot"
	FetchSlugWizebot  FetchSlugSource = "wizebot"
	FetchSlugSlcb     FetchSlugSource = "slcb"
)

var (
	slugRunRe        = regexp.MustCompile(`[^a-z0-9_]+`)
	slugTrimmedChars = "_"
)

func SlugifyName(s string) string {
	folded := slugRunRe.ReplaceAllString(LowerJS(TrimJS(s)), "_")
	trimmed := strings.Trim(folded, slugTrimmedChars)
	return strings.Trim(firstN(trimmed, FetchNameMax), slugTrimmedChars)
}

func firstN(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func FetchDefSlug(source FetchSlugSource, commandName string) string {
	budget := FetchNameMax - len(source) - 1 - maxFetchSlugSuffix
	return string(source) + "_" + SlugifyName(firstN(SlugifyName(commandName), budget))
}
