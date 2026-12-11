// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package nightbot

import (
	"strings"

	"ItsBagelBot/pkg/importer"
)

type FetchArgs struct {
	URL  string
	JSON bool
}

func ParseFetchArgs(body string) (FetchArgs, bool) {
	words := importer.FieldsJS(body)
	isJSON := len(words) > 0 && importer.LowerJS(words[0]) == "json"
	if isJSON {
		words = words[1:]
	}
	if len(words) != 1 || !usableURL(words[0]) {
		return FetchArgs{}, false
	}
	return FetchArgs{URL: words[0], JSON: isJSON}, true
}

func usableURL(url string) bool {
	scheme := importer.LowerASCII(url)
	if !strings.HasPrefix(scheme, "http://") && !strings.HasPrefix(scheme, "https://") {
		return false
	}
	return !strings.ContainsAny(url, "${}") && len(url) <= importer.MaxFetchURLBytes
}
