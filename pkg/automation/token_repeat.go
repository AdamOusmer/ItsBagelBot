// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"strconv"
	"strings"
)

const (
	maxRepeatCount = 20
	maxRepeatBytes = 480
)

func repeatPhrase(payload string) string {
	countText, phrase, ok := strings.Cut(payload, ":")
	if !ok || phrase == "" {
		return ""
	}
	n, ok := repeatCount(countText)
	if !ok || n*len(phrase)+n-1 > maxRepeatBytes {
		return ""
	}
	parts := make([]string, n)
	for i := range parts {
		parts[i] = phrase
	}
	return strings.Join(parts, " ")
}

func repeatCount(text string) (int, bool) {
	if text == "" || strings.TrimLeft(text, "0123456789") != "" {
		return 0, false
	}
	n, err := strconv.Atoi(text)
	if err != nil || outsideRepeatRange(n) {
		return 0, false
	}
	return n, true
}

func outsideRepeatRange(n int) bool {
	return n < 1 || n > maxRepeatCount
}
