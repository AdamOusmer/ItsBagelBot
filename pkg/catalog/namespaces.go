// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

import (
	"strings"

	"ItsBagelBot/pkg/tmpl"
)

const condOpen = "{if:"

func (ns replyNamespace) renameCondHead(raw string, ref tmpl.Token) string {
	head := condOpen + ns.prefix + ref.Name
	if len(raw) <= len(condOpen) || !strings.EqualFold(raw[:len(condOpen)], condOpen) {
		return raw
	}
	end := strings.IndexAny(raw[len(condOpen):], ":=|}")
	if end == 0 {
		return raw
	}
	if end < 0 {
		end = len(raw) - len(condOpen)
	}
	return head + raw[len(condOpen)+end:]
}

type replyNamespace struct {
	prefix string
	fields map[string]bool
}

func NamespaceReplyTemplate(moduleID string, tokens []ReplyToken, template string) string {
	ns := newReplyNamespace(moduleID, tokens)
	var out strings.Builder
	for _, tok := range tmpl.Lex(template) {
		out.WriteString(ns.token(tok))
	}
	return out.String()
}

func newReplyNamespace(moduleID string, tokens []ReplyToken) replyNamespace {
	ns := replyNamespace{prefix: moduleID + ":", fields: make(map[string]bool, len(tokens))}
	for _, t := range tokens {
		ns.fields[strings.TrimPrefix(t.Name, ns.prefix)] = true
	}
	return ns
}

func (ns replyNamespace) legacyField(tok tmpl.Token) bool {
	return !tok.HasPayload && ns.fields[tok.Name]
}

func (ns replyNamespace) token(tok tmpl.Token) string {
	if tok.Kind == tmpl.KindLiteral {
		return tok.Text
	}
	if ns.legacyField(tok) {
		return "{" + ns.prefix + tok.Name + fallbackSuffix(tok) + "}"
	}
	cond, ok := tok.Cond()
	if !ok || !ns.legacyField(cond.Ref) {
		return tok.Raw
	}
	return ns.conditional(tok, cond.Ref)
}

func fallbackSuffix(tok tmpl.Token) string {
	if !tok.HasFallback {
		return ""
	}
	return "|" + tok.Fallback
}

func (ns replyNamespace) conditional(tok tmpl.Token, ref tmpl.Token) string {
	singleBranch := len(strings.Split(tok.Payload, ":")) == 2
	if singleBranch && tok.HasInnerBrace() {
		return tok.Raw
	}
	migrated := ns.renameCondHead(tok.Raw, ref)
	if !singleBranch {
		return migrated
	}
	return appendEmptyElse(migrated, tok)
}

func appendEmptyElse(template string, tok tmpl.Token) string {
	before := len(template) - 1
	if tok.HasFallback {
		before = strings.LastIndex(template, "|")
	}
	return template[:before] + ":" + template[before:]
}

func prefixToken(moduleID string, t ReplyToken) ReplyToken {
	if !strings.HasPrefix(t.Name, moduleID+":") {
		t.Name = moduleID + ":" + t.Name
	}
	return t
}

func prefixTokens(moduleID string, tokens []ReplyToken) []ReplyToken {
	if tokens == nil {
		return nil
	}
	out := make([]ReplyToken, len(tokens))
	for i, t := range tokens {
		out[i] = prefixToken(moduleID, t)
	}
	return out
}

func namespacedModuleDef(def ModuleDef) ModuleDef {
	replies := make([]Reply, len(def.Replies))
	for i, reply := range def.Replies {
		reply.DefaultMessage = NamespaceReplyTemplate(def.ID, reply.Tokens, reply.DefaultMessage)
		reply.Tokens = prefixTokens(def.ID, reply.Tokens)
		replies[i] = reply
	}
	def.Replies = replies
	return def
}
