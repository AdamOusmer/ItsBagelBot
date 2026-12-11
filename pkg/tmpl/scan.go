// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package tmpl

import "strings"

func HasBrace(s string) bool {
	return strings.IndexByte(s, '{') >= 0
}

func HasPlain(s string, names ...string) bool {
	for _, name := range names {
		if strings.Contains(s, "{"+name+"}") {
			return true
		}
	}
	return false
}

func Heads(s string) []string {
	var out []string
	for i := 0; i < len(s); i++ {
		if s[i] != '{' {
			continue
		}
		rest := s[i+1:]
		n := strings.IndexAny(rest, "{}:|")
		if n < 0 {
			n = len(rest)
		}
		if n > 0 {
			out = append(out, rest[:n])
		}
		i += n
	}
	return out
}

func MapPlain(s string, nameRune func(rune) bool, repl func(name string) (string, bool)) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '{' {
			b.WriteByte(s[i])
			continue
		}
		end := strings.IndexByte(s[i:], '}')
		if end < 0 {
			b.WriteString(s[i:])
			break
		}
		name := s[i+1 : i+end]
		if val, ok := plainValue(name, nameRune, repl); ok {
			b.WriteString(val)
			i += end
			continue
		}
		b.WriteByte('{')
	}
	return b.String()
}

func plainValue(name string, nameRune func(rune) bool, repl func(name string) (string, bool)) (string, bool) {
	if name == "" || strings.IndexFunc(name, func(r rune) bool { return !nameRune(r) }) >= 0 {
		return "", false
	}
	return repl(name)
}
