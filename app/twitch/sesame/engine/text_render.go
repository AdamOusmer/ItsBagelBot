// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"strings"

	autocore "ItsBagelBot/pkg/automation"
	"ItsBagelBot/pkg/tmpl"
)

type textRender struct {
	lex     func(text string) []tmpl.Token
	chainOf func(toks []tmpl.Token) autocore.Chain
	onErr   func(error)

	literalBraces bool
}

type literalBraceValues struct{ autocore.Values }

func (v literalBraceValues) Get(tok autocore.Var) (string, bool) {
	val, ok := v.Values.Get(tok)
	return tmpl.ValueEscaper.Replace(val), ok
}

func (r textRender) expand(ctx context.Context, text string) string {
	flat, toks := r.tokens(ctx, text)
	if !hasVarToken(toks) {
		return flat
	}
	return r.render(ctx, toks)
}

func (r textRender) tokens(ctx context.Context, text string) (string, []tmpl.Token) {
	flat := r.unnest(ctx, []string{text})[0]
	return flat, r.lex(flat)
}

func (r textRender) unnest(ctx context.Context, texts []string) []string {
	return tmpl.Unnest(texts, func(inner []tmpl.Token) []string { return r.renderEach(ctx, inner) })
}

func (r textRender) renderEach(ctx context.Context, toks []tmpl.Token) []string {
	chain := r.chainOf(tmpl.WithCondRefs(toks))
	values := chain.Plan(ctx, toks, r.onErr)
	out := make([]string, len(toks))
	for i := range toks {
		out[i] = string(chain.Render(nil, toks[i:i+1], values))
	}
	return out
}

func (r textRender) expandFields(ctx context.Context, fields []string) []string {
	var toks []tmpl.Token
	ends := make([]int, len(fields))
	for i, flat := range r.unnest(ctx, fields) {
		toks = append(toks, r.lex(flat)...)
		ends[i] = len(toks)
	}
	rendered := r.renderEach(ctx, toks)
	out := make([]string, len(fields))
	from := 0
	for i, end := range ends {
		out[i] = strings.Join(rendered[from:end], "")
		from = end
	}
	return out
}

func (r textRender) render(ctx context.Context, toks []tmpl.Token) string {
	chain := r.chainOf(tmpl.WithCondRefs(toks))
	values := chain.Plan(ctx, toks, r.onErr)
	if r.literalBraces {
		values = literalBraceValues{values}
	}
	buf := chain.Render(GetBuf(), toks, values)
	out := string(buf)
	PutBuf(buf)
	return out
}

func hasVarToken(toks []tmpl.Token) bool {
	for _, tok := range toks {
		if tok.Kind == tmpl.KindVar {
			return true
		}
	}
	return false
}
