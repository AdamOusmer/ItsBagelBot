// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package kit

import (
	"slices"
	"sort"
	"strconv"
	"strings"

	"ItsBagelBot/internal/domain/i18n"
)

type Locale string

const (
	DefaultLocale Locale = "en"
	LocaleCookie         = "locale"
)

var Locales = func() []Locale {
	codes := i18n.List()
	locales := make([]Locale, len(codes))
	for i, code := range codes {
		locales[i] = Locale(code)
	}
	return locales
}()

func IsLocale(value string) bool {
	return slices.Contains(Locales, Locale(value))
}

func DetectLocale(cookie, acceptLanguage string) Locale {
	if IsLocale(cookie) {
		return Locale(cookie)
	}
	if match, ok := matchAcceptLanguage(acceptLanguage); ok {
		return match
	}
	return DefaultLocale
}

type weighted struct {
	tag   string
	q     float64
	index int
}

func weigh(part string, index int) weighted {
	fields := strings.Split(part, ";")
	entry := weighted{tag: strings.ReplaceAll(strings.ToLower(strings.TrimSpace(fields[0])), "_", "-"), q: 1, index: index}
	for _, param := range fields[1:] {
		if value, ok := strings.CutPrefix(strings.TrimSpace(param), "q="); ok {
			entry.q, _ = strconv.ParseFloat(value, 64)
		}
	}
	return entry
}

func acceptedLanguages(header string) []string {
	var entries []weighted
	for index, part := range strings.Split(header, ",") {
		if entry := weigh(part, index); entry.tag != "" && entry.q > 0 {
			entries = append(entries, entry)
		}
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].q > entries[j].q })
	tags := make([]string, len(entries))
	for i, entry := range entries {
		tags[i] = entry.tag
	}
	return tags
}

func matchAcceptLanguage(header string) (Locale, bool) {
	for _, tag := range acceptedLanguages(header) {
		base, _, _ := strings.Cut(tag, "-")
		if found, ok := localeFor(tag, base); ok {
			return found, true
		}
	}
	return "", false
}

func localeFor(tag, base string) (Locale, bool) {
	if IsLocale(tag) {
		return Locale(tag), true
	}
	if IsLocale(base) {
		return Locale(base), true
	}
	index := slices.IndexFunc(Locales, func(l Locale) bool { return strings.HasPrefix(string(l), base+"-") })
	if index < 0 {
		return "", false
	}
	return Locales[index], true
}
