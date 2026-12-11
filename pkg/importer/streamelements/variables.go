// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import (
	"regexp"
	"strings"
)

const maxPasses = 3

var ifTokenRe = regexp.MustCompile(`(?i)^\$[({]if\b`)

func unmappedClause(tok string) string {
	if ifTokenRe.MatchString(tok) {
		return "whose branch cannot be translated automatically; rewrite it using {if:cond:then:else} (see the variables guide)"
	}
	return "which has no equivalent; left as literal text"
}

func translateVariables(in string, sink *fetchSlots) (string, []string) {
	seen := map[string]bool{}
	var order []string
	s := in
	for pass := 0; pass < maxPasses; pass++ {
		next, changed := translatePass(scanText(s), sink, func(tok string) {
			if !seen[tok] {
				seen[tok] = true
				order = append(order, tok)
			}
		})
		if !changed {
			break
		}
		s = next
	}
	return s, order
}

func translatePass(s scanText, sink *fetchSlots, warned func(tok string)) (string, bool) {
	var b strings.Builder
	pos := 0
	changed := false
	for {
		found, ok := s.findNext(textPos(pos))
		if !ok {
			break
		}
		b.WriteString(string(s[pos:found.start]))
		tok := string(s[found.start:found.end])
		out := classifyToken(tok, sink)
		b.WriteString(out.repl)
		if out.warned {
			warned(tok)
		}
		changed = changed || out.repl != tok
		pos = found.end
	}
	b.WriteString(string(s[pos:]))
	return b.String(), changed
}
