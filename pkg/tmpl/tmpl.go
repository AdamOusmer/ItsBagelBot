// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package tmpl

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Kind uint8

const (
	KindLiteral Kind = iota
	KindVar
)

type Token struct {
	Kind Kind

	Text string

	Name        string
	Payload     string
	HasPayload  bool
	Fallback    string
	HasFallback bool
	Raw         string
}

func (t Token) Key() string {
	if !t.HasPayload {
		return t.Name
	}
	return t.Name + ":" + t.Payload
}

func (t Token) Resolve(val string, ok bool) string {
	switch {
	case !ok:
		return t.Raw
	case val == "":
		return t.Fallback
	default:
		return val
	}
}

func (t Token) AppendValue(dst []byte, val string, known bool) []byte {
	first, _ := utf8.DecodeRuneInString(val)
	if t.opensWord(first) && onBareSlash(dst) {
		dst = dst[:len(dst)-1]
	}
	return append(dst, t.Resolve(val, known)...)
}

func (t Token) opensWord(first rune) bool {
	return t.Name != dynamicChoice && unicode.IsLetter(first)
}

func onBareSlash(dst []byte) bool {
	line := dst[bytes.LastIndexByte(dst, '\n')+1:]
	return string(line) == "/"
}

// HasInnerBrace identifies spans cut short by another opening brace. The lexer
// closes at the first '}', so template migrations must preserve that inner
// literal rather than insert new conditional delimiters beside its closing brace.
func (t Token) HasInnerBrace() bool {
	return len(t.Raw) > 1 && strings.Contains(t.Raw[1:], "{")
}

// TokenKey recognizes one surface's {namespace:field} spelling while retaining
// unqualified legacy fields and the keys of other namespaces. Payload data in
// dynamic tokens remains untouched because their namespace does not match.
func TokenKey(tok Token, namespace string) string {
	if namespace == "" || !tok.HasPayload {
		return tok.Key()
	}
	if tok.Name == namespace {
		return strings.ToLower(strings.TrimSpace(tok.Payload))
	}
	return tok.Key()
}

// LiteralBrace stands in for '{' inside substituted values until the final
// render, so a later Lex pass cannot read viewer text as a token.
const LiteralBrace = ""

var (
	ValueEscaper   = strings.NewReplacer("{", LiteralBrace)
	ValueUnescaper = strings.NewReplacer(LiteralBrace, "{")
)

func Lex(s string) []Token {
	var out []Token
	from := 0
	for i := 0; i < len(s); {
		if s[i] != '{' {
			i++
			continue
		}
		end := closeBrace(s, i+1)
		if end < 0 {
			break
		}
		out = appendLiteral(out, Token{Kind: KindLiteral, Text: s[from:i]})
		out = append(out, Token{Kind: KindVar, Raw: s[i : end+1]}.parsed())
		i = end + 1
		from = i
	}
	return appendLiteral(out, Token{Kind: KindLiteral, Text: s[from:]})
}

func appendLiteral(out []Token, literal Token) []Token {
	if literal.Text == "" {
		return out
	}
	return append(out, literal)
}

func Append(dst []byte, s string, repl func(tok Token) (val string, ok bool)) []byte {
	s = Unnest([]string{s}, func(inner []Token) []string {
		out := make([]string, len(inner))
		for i, tok := range inner {
			out[i] = string(appendSpan(nil, tok.Raw, repl))
		}
		return out
	})[0]
	for i := 0; i < len(s); {
		if s[i] != '{' {
			dst = append(dst, s[i])
			i++
			continue
		}
		end := closeBrace(s, i+1)
		if end < 0 {
			return append(dst, s[i:]...)
		}
		dst = appendSpan(dst, s[i:end+1], repl)
		i = end + 1
	}
	return dst
}

func Expand(s string, repl func(tok Token) (val string, ok bool)) string {
	if s == "" {
		return ""
	}
	return string(Append(make([]byte, 0, len(s)+32), s, repl))
}

func closeBrace(s string, from int) int {
	for j := from; j < len(s); j++ {
		if s[j] == '}' {
			return j
		}
	}
	return -1
}

func appendSpan(dst []byte, raw string, repl func(tok Token) (val string, ok bool)) []byte {
	tok := Token{Kind: KindVar, Raw: raw}.parsed()
	cond, isCond := tok.Cond()
	if !isCond {
		val, known := repl(tok)
		return tok.AppendValue(dst, val, known)
	}
	val, known := repl(cond.Ref)
	return append(dst, tok.CondText(cond, val, known)...)
}

func (t Token) parsed() Token {
	body := t.Raw[1 : len(t.Raw)-1]
	if i := strings.LastIndexByte(body, '|'); i >= 0 {
		t.Fallback, t.HasFallback = body[i+1:], true
		body = body[:i]
	}
	name, payload, found := strings.Cut(body, ":")
	t.Name, t.Payload, t.HasPayload = strings.ToLower(name), payload, found
	return t
}
