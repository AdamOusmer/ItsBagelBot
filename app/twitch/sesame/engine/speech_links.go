// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import "strings"

func stripLinks(text string) string {
	var b strings.Builder
	kept := 0
	for i := 0; i < len(text); {
		start, end := nextToken(text, i)
		if start == end {
			break
		}
		if speechToken(text[start:end]).isLink() {
			b.WriteString(text[kept:start])
			kept = end
		}
		i = end
	}
	if kept == 0 {
		return text
	}
	b.WriteString(text[kept:])
	return strings.Join(strings.Fields(b.String()), " ")
}

type speechToken string

func (tok speechToken) isLink() bool {
	host := tok.host()
	if len(host) < 4 || len(host) > 253 {
		return false
	}
	if strings.IndexByte(host, '.') < 1 {
		return false
	}
	for label := range strings.SplitSeq(host, ".") {
		if !validHostLabel(speechToken(label)) {
			return false
		}
	}
	suffix := strings.TrimRight(host, "-_")
	return asciiLetter(suffix[len(suffix)-1])
}

func asciiLetter(b byte) bool {
	b |= 0x20
	return b >= 'a' && b <= 'z'
}

func validHostLabel(label speechToken) bool {
	if len(label) == 0 {
		return false
	}
	for i := 0; i < len(label); i++ {
		c := label[i]
		if c == '-' || c == '_' {
			continue
		}
		if c >= '0' && c <= '9' {
			continue
		}
		if !asciiLetter(c) {
			return false
		}
	}
	return true
}

func nextToken(text string, i int) (start, end int) {
	for i < len(text) && isSpaceByte(text[i]) {
		i++
	}
	start = i
	for i < len(text) && !isSpaceByte(text[i]) {
		i++
	}
	return start, i
}

func isSpaceByte(b byte) bool {
	switch b {
	case ' ', '\t', '\n', '\r', '\v', '\f':
		return true
	}
	return false
}

func (tok speechToken) host() string {
	token := string(tok)
	for _, prefix := range []string{"https://", "http://"} {
		if len(token) >= len(prefix) && strings.EqualFold(token[:len(prefix)], prefix) {
			token = token[len(prefix):]
			break
		}
	}
	if len(token) >= 4 && strings.EqualFold(token[:4], "www.") {
		token = token[4:]
	}
	return speechToken(token).authority()
}

func (tok speechToken) authority() string {
	host := strings.TrimRight(string(tok), ".,!?;:\"')]>")
	if k := strings.IndexAny(host, "/?#"); k >= 0 {
		host = host[:k]
	}
	if k := strings.LastIndexByte(host, '@'); k >= 0 {
		host = host[k+1:]
	}
	if k := strings.LastIndexByte(host, ':'); k >= 0 && speechToken(host[k+1:]).isPort() {
		host = host[:k]
	}
	return host
}

func (s speechToken) isPort() bool {
	if len(s) == 0 || len(s) > 5 {
		return false
	}
	return strings.Trim(string(s), "0123456789") == ""
}
