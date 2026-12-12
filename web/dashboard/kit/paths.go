// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package kit

import (
	"net/url"
	"slices"
	"strings"

	"ItsBagelBot/internal/domain/consent"
)

const TermsVersion = consent.TermsVersion

const ViaParam = "via"

const (
	TwitchLoginPath      = "/auth/login"
	DesktopAuthorizePath = "/oauth/desktop/authorize"
)

var viaValues = []string{
	"chatgpt", "gemini", "claude", "perplexity", "copilot", "google", "bing", "duckduckgo", "yahoo",
	"twitch", "youtube", "reddit", "x", "discord", "github", "docs", "other", "direct", "none",
}

func IsVia(value string) bool {
	return slices.Contains(viaValues, value)
}

func hasForbiddenReturnRune(value string) bool {
	return strings.ContainsFunc(value, func(r rune) bool { return r == '\\' || r <= 0x20 || r == 0x7f })
}

func leavesSite(value string) bool {
	return !strings.HasPrefix(value, "/") || strings.HasPrefix(value, "//") || hasForbiddenReturnRune(value)
}

func isAbsoluteURL(parsed *url.URL) bool {
	return parsed.Host != "" || parsed.Scheme != "" || strings.HasPrefix(parsed.Path, "//")
}

func SafeReturnPath(value string) string {
	if leavesSite(value) {
		return ""
	}
	parsed, err := url.Parse(value)
	if err != nil || isAbsoluteURL(parsed) {
		return ""
	}
	out := parsed.EscapedPath()
	if parsed.RawQuery != "" {
		out += "?" + parsed.RawQuery
	}
	if parsed.Fragment != "" {
		out += "#" + parsed.EscapedFragment()
	}
	return out
}

func TwitchLoginHref(next string, reauth bool) string {
	query := url.Values{}
	if path := SafeReturnPath(next); path != "" {
		query.Set("next", path)
	}
	if reauth {
		query.Set("reauth", "1")
	}
	return (&url.URL{Path: TwitchLoginPath, RawQuery: query.Encode()}).String()
}

func ScopeGap(required, granted []string) []string {
	var missing []string
	for _, scope := range required {
		if !slices.Contains(granted, scope) {
			missing = append(missing, scope)
		}
	}
	return missing
}

func NeedsTerms(version string, onboarded bool) bool {
	return version == "" && !onboarded
}
