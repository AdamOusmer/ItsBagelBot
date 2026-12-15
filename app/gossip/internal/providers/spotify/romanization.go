// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/anyascii/go"
)

func romanEquivalent(a, b matchPhrase) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	if isLatinWord(a[0]) {
		a, b = b, a
	}
	if isLatinWord(a[0]) || !isLatinWord(b[0]) {
		return false
	}
	source, target := a.compact(), b.compact()
	if len(target) < 6 || !isLatinWord(target) {
		return false
	}
	return romanReading(source, target)
}

func isLatinWord(s string) bool {
	for _, r := range s {
		if !unicode.Is(unicode.Latin, r) {
			return false
		}
	}
	return s != ""
}

func romanReading(source, target string) bool {
	first, _ := utf8.DecodeRuneInString(source)
	if unicode.Is(unicode.Cyrillic, first) {
		if !onlyScript(source, unicode.Cyrillic) {
			return false
		}
		return strings.ToLower(anyascii.Transliterate(source)) == strings.ReplaceAll(target, "x", "ks")
	}
	if !onlyScript(source, unicode.Katakana, unicode.Hiragana) {
		return false
	}
	reading := strings.ToLower(anyascii.Transliterate(source))
	return reading == target || kanaVowel(reading, target)
}

func onlyScript(text string, scripts ...*unicode.RangeTable) bool {
	for _, r := range text {
		if !unicode.In(r, scripts...) {
			return false
		}
	}
	return true
}

func kanaVowel(reading, target string) bool {
	if len(reading) != len(target)+1 {
		return false
	}
	for i := 1; i < len(target); i++ {
		if reading[i] != 'u' || strings.ContainsAny(target[i-1:i+1], "aeiou") {
			continue
		}
		if reading[:i] == target[:i] && reading[i+1:] == target[i:] {
			return true
		}
	}
	return false
}

func (c catalogTrack) romanizedTitle(fields searchFields, artist artistMatch) matchScore {
	if !artist.exact() || !romanEquivalent(fields.song, c.title.base) {
		return matchScore{}
	}
	return matchScore{quality: fuzzyMatch, title: titleResult{matched: true, edits: 1}, fields: fields, artist: artist}
}
