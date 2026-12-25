// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"strings"
	"unicode/utf8"
)

// A leading slash in a substituted value would run a chat moderation verb.
func SanitizeVar(s string) string {
	return TrimLeadingSlashSpace(stripControls(s))
}

func CleanValue(tok Var, val string) string {
	if tok.Name == choiceTokenName {
		return val
	}
	return SanitizeVar(val)
}

func stripControls(s string) string {
	i := strings.IndexFunc(s, isControl)
	if i < 0 {
		return s
	}
	out := make([]byte, 0, len(s))
	out = append(out, s[:i]...)
	for _, r := range s[i:] {
		if !isControl(r) {
			out = utf8.AppendRune(out, r)
		}
	}
	return string(out)
}

func isControl(r rune) bool { return r < ' ' || r == '\x7f' }

func TrimLeadingSlashSpace(s string) string {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '/') {
		i++
	}
	return s[i:]
}
