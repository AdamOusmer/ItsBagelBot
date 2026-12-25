// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package tmpl

import "strings"

type innerSpan struct{ start, end int }

func Unnest(texts []string, render func(inner []Token) []string) []string {
	for {
		next, changed := unnestOnce(texts, render)
		if !changed {
			return texts
		}
		texts = next
	}
}

func unnestOnce(texts []string, render func(inner []Token) []string) ([]string, bool) {
	toks := innerTokens(texts)
	if len(toks) == 0 {
		return texts, false
	}
	vals := render(toks)
	changed := false
	for i, tok := range toks {
		vals[i] = innerValue(vals[i]).payload(tok)
		changed = changed || vals[i] != tok.Raw
	}
	out := make([]string, len(texts))
	for i, s := range texts {
		spans := template(s).innerSpans()
		out[i] = splice(s, spans, vals)
		vals = vals[len(spans):]
	}
	return out, changed
}

func innerTokens(texts []string) []Token {
	var toks []Token
	for _, s := range texts {
		for _, sp := range template(s).innerSpans() {
			toks = append(toks, Token{Kind: KindVar, Raw: s[sp.start:sp.end]}.parsed())
		}
	}
	return toks
}

func splice(s string, spans []innerSpan, vals []string) string {
	var b strings.Builder
	b.Grow(len(s))
	from := 0
	for i, sp := range spans {
		b.WriteString(s[from:sp.start])
		b.WriteString(vals[i])
		from = sp.end
	}
	b.WriteString(s[from:])
	return b.String()
}

var payloadCleaner = strings.NewReplacer("{", LiteralBrace, "}", "", "|", "")

type innerValue string

func (v innerValue) payload(tok Token) string {
	val := string(v)
	switch {
	case val == tok.Raw:
		return val
	case v.writtenIn(tok):
		return payloadCleaner.Replace(val)
	case strings.IndexAny(val, "}|") == 0:
		val = strings.TrimLeft(val, "}| /")
	}
	return innerValue(payloadCleaner.Replace(val)).unslashOptions()
}

func (v innerValue) writtenIn(tok Token) bool {
	if tok.isCondSpan() {
		return true
	}
	return tok.HasFallback && string(v) == tok.Fallback
}

func (v innerValue) unslashOptions() string {
	val := string(v)
	for from := 0; ; {
		comma := strings.IndexByte(val[from:], ',')
		if comma < 0 {
			return val
		}
		from += comma + 1
		rest := strings.TrimLeft(val[from:], " /")
		if strings.Contains(val[from:len(val)-len(rest)], "/") {
			val = val[:from] + rest
		}
	}
}

var braceDepth = map[byte]int{'{': 1, '}': -1}

func LeadingTokenInJSON(s string) string {
	body, opened := strings.CutPrefix(s, "{")
	if !opened || strings.IndexAny(body, "{}\" \t\r\n\f") == 0 {
		return ""
	}
	depth := 0
	for i := range len(s) {
		depth += braceDepth[s[i]]
		if depth == 0 {
			return s[:i+1]
		}
	}
	return ""
}

type template string

func (s template) innerSpans() []innerSpan {
	var out []innerSpan
	for i := s.nextOpen(0); i >= 0; {
		spans, next := s.outerSpans(i)
		out = append(out, spans...)
		i = s.nextOpen(next)
	}
	return out
}

func (s template) nextOpen(from int) int {
	at := strings.IndexByte(string(s[from:]), '{')
	if at < 0 {
		return at
	}
	return from + at
}

func (s template) outerSpans(open int) ([]innerSpan, int) {
	if !nestable(string(s[open+1:])) {
		return nil, open + 1
	}
	var spans []innerSpan
	for j := open + 1; ; {
		k := strings.IndexAny(string(s[j:]), "{}")
		if k < 0 {
			return nil, open + 1
		}
		j += k
		if s[j] == '}' {
			return spans, j + 1
		}
		end, ok := s.innerEnd(j)
		if !ok {
			return nil, open + 1
		}
		spans = append(spans, innerSpan{start: j, end: end})
		j = end
	}
}

func (s template) innerEnd(open int) (int, bool) {
	k := strings.IndexAny(string(s[open+1:]), "{}")
	if k < 0 || s[open+1+k] != '}' {
		return 0, false
	}
	return open + k + 2, true
}

func nestable(body string) bool {
	colon := strings.IndexAny(body, ":{}|")
	if colon <= 0 || body[colon] != ':' {
		return false
	}
	return strings.ToLower(body[:colon]) != condName
}
