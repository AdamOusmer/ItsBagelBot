// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import (
	"strings"

	"ItsBagelBot/pkg/importer"
)

const identAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_"

var legacyHeads = map[string]bool{
	"user": true, "sender": true, "source": true, "touser": true, "target": true, "channel": true,
	"getcount": true, "count": true, "choose": true, "random": true, "args": true,
}

type scanText string

type textPos int

type tokenSpan struct {
	start int
	end   int
}

type scanDepth struct {
	paren     int
	brace     int
	openParen bool
}

type tokenWindow struct {
	text  scanText
	from  textPos
	until textPos
}

func (s scanText) findNext(from textPos) (tokenSpan, bool) {
	i := from
	for int(i) < len(s) {
		if s.opensDelimited(i) {
			if span, ok := s.plainDelimited(i); ok {
				return span, true
			}
			i += 2
			continue
		}
		if end := s.legacyBraceEnd(i); end != -1 {
			return tokenSpan{int(i), int(end)}, true
		}
		i++
	}
	return tokenSpan{}, false
}

func (s scanText) plainDelimited(i textPos) (tokenSpan, bool) {
	end := s.matchDelimited(i)
	if end == -1 {
		return tokenSpan{}, false
	}
	if hasNestedExplicit(tokenWindow{text: s, from: i + 2, until: end - 1}) {
		return tokenSpan{}, false
	}
	return tokenSpan{int(i), int(end)}, true
}

func (s scanText) opensDelimited(i textPos) bool {
	if s[i] != '$' || int(i)+1 >= len(s) {
		return false
	}
	return s[i+1] == '(' || s[i+1] == '{'
}

func (s scanText) legacyBraceEnd(i textPos) textPos {
	if s[i] != '{' {
		return -1
	}
	end := s.matchBrace(i)
	if end != -1 && legacyCandidate(string(s[i+1:end-1])) {
		return end
	}
	return -1
}

func hasNestedExplicit(w tokenWindow) bool {
	for j := w.from; j < w.until-1; j++ {
		if w.text.opensDelimited(j) {
			return true
		}
	}
	return false
}

func (s scanText) matchDelimited(start textPos) textPos {
	depth := scanDepth{openParen: s[start+1] == '('}
	for j := start; int(j) < len(s); j++ {
		if s.opensDelimited(j) {
			depth.open(s, j+1)
			j++
			continue
		}
		depth.step(s, j)
		if depth.reachedOwnClose(s, j) {
			return j + 1
		}
	}
	return -1
}

func (d *scanDepth) open(s scanText, at textPos) {
	if s[at] == '(' {
		d.paren++
		return
	}
	d.brace++
}

func (d *scanDepth) step(s scanText, at textPos) {
	switch s[at] {
	case '(':
		d.paren++
	case '{':
		d.brace++
	case ')':
		d.paren--
	case '}':
		d.brace--
	}
}

func (d *scanDepth) reachedOwnClose(s scanText, at textPos) bool {
	if d.openParen {
		return s[at] == ')' && d.paren == 0 && d.brace <= 0
	}
	return s[at] == '}' && d.brace == 0 && d.paren <= 0
}

func (s scanText) matchBrace(start textPos) textPos {
	depth := 0
	for j := start; int(j) < len(s); j++ {
		depth += s.braceStep(j)
		if depth == 0 {
			return j + 1
		}
	}
	return -1
}

func (s scanText) braceStep(at textPos) int {
	switch s[at] {
	case '{':
		return 1
	case '}':
		return -1
	}
	return 0
}

func legacyCandidate(inner string) bool {
	head, _ := splitHead(importer.TrimJS(inner))
	return legacyHeads[head]
}

func splitHead(body string) (string, string) {
	i := 0
	for i < len(body) && strings.IndexByte(identAlphabet, body[i]) >= 0 {
		i++
	}
	return importer.LowerASCII(body[:i]), body[i:]
}
