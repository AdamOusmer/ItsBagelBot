// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package nightbot

import "ItsBagelBot/pkg/importer"

type Token struct {
	Raw   string
	Head  string
	Rest  string
	Start int
	End   int
}

func ScanTokens(text string) []Token {
	scan := tokenScan{text: text, lastTokenStart: -1}
	var out []Token
	for i := 0; i < len(text); i++ {
		if token, ok := scan.read(i); ok {
			out = append(out, token)
		}
	}
	return out
}

type tokenScan struct {
	text           string
	opens          []int
	lastTokenStart int
}

func (s *tokenScan) read(at int) (Token, bool) {
	switch s.text[at] {
	case '(':
		s.open(at)
	case ')':
		return s.close(at)
	}
	return Token{}, false
}

func (s *tokenScan) open(at int) {
	s.opens = append(s.opens, at)
	if at > 0 && s.text[at-1] == '$' {
		s.lastTokenStart = at - 1
	}
}

func (s *tokenScan) close(at int) (Token, bool) {
	if len(s.opens) == 0 {
		return Token{}, false
	}
	open := s.opens[len(s.opens)-1]
	s.opens = s.opens[:len(s.opens)-1]
	start := open - 1
	if !s.startsToken(start) {
		return Token{}, false
	}
	end := at + 1
	head, rest := splitBody(importer.TrimJS(s.text[open+1 : at]))
	return Token{Raw: s.text[start:end], Head: head, Rest: rest, Start: start, End: end}, true
}

func (s *tokenScan) startsToken(start int) bool {
	if start < 0 || s.lastTokenStart > start {
		return false
	}
	return s.text[start] == '$'
}

func isNameByte(c byte) bool {
	switch {
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '_':
		return true
	}
	return false
}

func splitBody(body string) (string, string) {
	n := 0
	for n < len(body) && isNameByte(body[n]) {
		n++
	}
	return importer.LowerASCII(body[:n]), body[n:]
}
