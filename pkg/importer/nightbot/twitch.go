// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package nightbot

import (
	"regexp"
	"slices"
	"strings"

	"ItsBagelBot/pkg/importer"
)

type twitchField struct {
	concept      importer.Concept
	otherChannel bool
}

var twitchFields = map[string]twitchField{
	"title":           {importer.ConceptTitle, true},
	"game":            {importer.ConceptGame, true},
	"uptimelength":    {importer.ConceptUptime, true},
	"viewers":         {importer.ConceptChannelViewers, false},
	"followers":       {importer.ConceptFollowers, false},
	"subscribercount": {importer.ConceptSubs, false},
}

var (
	twitchCall     = regexp.MustCompile(`^` + importer.ReSpace + `+("[^"]*"|` + importer.ReNonSpace + `+)` + importer.ReSpace + `+"([^"]*)"` + importer.ReSpace + `*$`)
	twitchFieldRef = regexp.MustCompile(regexp.QuoteMeta("{{") + `(\w+)` + regexp.QuoteMeta("}}"))
)

func unquote(s string) string {
	if !strings.HasPrefix(s, `"`) || !strings.HasSuffix(s, `"`) {
		return s
	}
	if len(s) < 2 {
		return ""
	}
	return s[1 : len(s)-1]
}

type fieldRefs struct {
	ownChannel  bool
	channelArg  string
	minted      []string
	anyUnmapped bool
}

func (r *fieldRefs) replace(raw, field string) string {
	rule, ok := twitchFields[importer.LowerASCII(field)]
	if !ok || !r.allows(rule) {
		r.anyUnmapped = true
		return raw
	}
	var payload *string
	if !r.ownChannel {
		payload = &r.channelArg
	}
	span, ok := importer.Emit(rule.concept, payload)
	if !ok {
		r.anyUnmapped = true
		return raw
	}
	r.minted = append(r.minted, span)
	return span
}

func (r *fieldRefs) allows(rule twitchField) bool {
	return r.ownChannel || rule.otherChannel
}

func (r *fieldRefs) substitute(format string) string {
	var out strings.Builder
	last := 0
	for _, m := range twitchFieldRef.FindAllStringSubmatchIndex(format, -1) {
		out.WriteString(format[last:m[0]])
		out.WriteString(r.replace(format[m[0]:m[1]], format[m[2]:m[3]]))
		last = m[1]
	}
	out.WriteString(format[last:])
	return out.String()
}

func spansSurvive(text string, minted []string) bool {
	var found []string
	for _, tok := range importer.MappedSpans(text) {
		found = append(found, tok.Raw)
	}
	for _, span := range minted {
		at := slices.Index(found, span)
		if at == -1 {
			return false
		}
		found = slices.Delete(found, at, at+1)
	}
	return true
}

func twitchToken(token Token) (TokenResult, bool) {
	if token.Head != "twitch" {
		return TokenResult{}, false
	}
	m := twitchCall.FindStringSubmatch(token.Rest)
	if m == nil {
		return Literal(token), true
	}
	channelArg := unquote(m[1])
	refs := &fieldRefs{ownChannel: channelArg == MustEmit(importer.ConceptChannel), channelArg: channelArg}
	repl := refs.substitute(m[2])
	if refs.anyUnmapped {
		return TokenResult{Repl: repl, Warned: true}, true
	}
	if !spansSurvive(repl, refs.minted) {
		return Literal(token), true
	}
	return TokenResult{Repl: repl}, true
}
