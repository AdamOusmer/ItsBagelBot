// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer

import (
	"strings"

	"ItsBagelBot/pkg/tmpl"
)

type spanRef struct {
	name    string
	payload *string
}

func (r spanRef) body() string {
	if r.payload == nil {
		return r.name
	}
	return r.name + ":" + *r.payload
}

func (r spanRef) matches(tok tmpl.Token) bool {
	if tok.Name != r.name || tok.HasPayload != (r.payload != nil) {
		return false
	}
	return r.payload == nil || tok.Payload == *r.payload
}

func singleVar(span string) (tmpl.Token, bool) {
	toks := tmpl.Lex(span)
	if len(toks) != 1 || toks[0].Kind != tmpl.KindVar {
		return tmpl.Token{}, false
	}
	return toks[0], true
}

func intactSpan(name string, payload *string) (string, bool) {
	ref := spanRef{name, payload}
	span := "{" + ref.body() + "}"
	tok, ok := singleVar(span)
	if !ok || !isPlainSpan(tok, ref) {
		return "", false
	}
	return span, true
}

func isPlainSpan(tok tmpl.Token, ref spanRef) bool {
	return ref.matches(tok) && !tok.HasFallback
}

func intactSpanWithFallback(name string, payload *string, fallback string) (string, bool) {
	if strings.ContainsAny(fallback, "|}") {
		return "", false
	}
	ref := spanRef{name, payload}
	span := "{" + ref.body() + "|" + fallback + "}"
	tok, ok := singleVar(span)
	if !ok || !ref.matches(tok) {
		return "", false
	}
	if !tok.HasFallback || tok.Fallback != fallback {
		return "", false
	}
	return span, true
}
