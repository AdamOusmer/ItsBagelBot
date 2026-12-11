// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import (
	"math"
	"regexp"
	"strconv"

	"ItsBagelBot/pkg/importer"
)

var (
	rangeEndRe = regexp.MustCompile(`^:(\d+)$`)
	fallbackRe = regexp.MustCompile(`^\|([^\n\r\x{2028}\x{2029}]+)$`)
	repeatRe   = regexp.MustCompile(`(?s)^` + importer.ReSpace + `+(\d+)` + importer.ReSpace + `+(.+)$`)
)

var closers = map[byte]byte{'(': ')', '{': '}'}

type tokenView struct {
	tok       string
	head      string
	restRaw   string
	rest      string
	delimited bool
	sink      *fetchSlots
}

type tokenOutcome struct {
	repl   string
	warned bool
}

type tokenRule func(v tokenView) tokenOutcome

type rawToken struct {
	tok       string
	inner     string
	delimited bool
}

var senderRule = restRule(map[string]importer.Concept{"": importer.ConceptUser, ".name": importer.ConceptUser})

var tokenRules = buildTokenRules()

func buildTokenRules() map[string]tokenRule {
	rules := map[string]tokenRule{
		"urlfetch": urlfetchRule,
		"":         headless,
		"user":     restRule(map[string]importer.Concept{"": importer.ConceptUser, ".name": importer.ConceptUser, ".points": importer.ConceptPoints}),
		"sender":   senderRule,
		"source":   senderRule,
		"touser":   restRule(map[string]importer.Concept{"": importer.ConceptTouser}),
		"target": restRule(map[string]importer.Concept{
			"": importer.ConceptTouser, ".user": importer.ConceptTouser, ".name": importer.ConceptTouser,
		}),
		"channel": restRule(map[string]importer.Concept{
			"": importer.ConceptChannel, ".alias": importer.ConceptChannel, ".display_name": importer.ConceptChannel,
			".followers": importer.ConceptFollowers, ".subs": importer.ConceptSubs,
		}),
		"args":       argsParam,
		"getcount":   getCounterParam,
		"count":      tokenView.unmapped,
		"random":     classifyRandom,
		"choose":     chooseParam,
		"pointsname": restRule(map[string]importer.Concept{"": importer.ConceptPointsName}),
		"time":       timeParam,
		"math":       mathParam,
		"repeat":     repeatParam,
	}
	for n := 1; n <= importer.PositionalMax; n++ {
		rules[strconv.Itoa(n)] = positionalRule
	}
	return rules
}

func classifyToken(tok string, sink *fetchSlots) tokenOutcome {
	v, ok := readToken(tok)
	if !ok {
		return tokenOutcome{repl: tok}
	}
	v.sink = sink
	rule, known := tokenRules[v.head]
	if !known {
		return v.unmapped()
	}
	return rule(v)
}

func readToken(tok string) (tokenView, bool) {
	switch {
	case isDelimitedToken(tok):
		return tokenOf(rawToken{tok: tok, inner: tok[2 : len(tok)-1], delimited: true}), true
	case isBareBraceToken(tok):
		return tokenOf(rawToken{tok: tok, inner: tok[1 : len(tok)-1]}), true
	}
	return tokenView{}, false
}

func isDelimitedToken(tok string) bool {
	if len(tok) <= 3 || tok[0] != '$' {
		return false
	}
	closer, known := closers[tok[1]]
	return known && tok[len(tok)-1] == closer
}

func isBareBraceToken(tok string) bool {
	if len(tok) <= 2 || tok[0] != '{' {
		return false
	}
	return tok[len(tok)-1] == '}'
}

func tokenOf(raw rawToken) tokenView {
	head, restRaw := splitHead(importer.TrimJS(raw.inner))
	return tokenView{tok: raw.tok, head: head, restRaw: restRaw, rest: importer.LowerASCII(restRaw), delimited: raw.delimited}
}

func resolved(span string) tokenOutcome {
	return tokenOutcome{repl: span}
}

func (v tokenView) silent() tokenOutcome {
	return tokenOutcome{repl: v.tok}
}

func (v tokenView) unmapped() tokenOutcome {
	return tokenOutcome{repl: v.tok, warned: true}
}

func (v tokenView) mapped(span string, found bool) tokenOutcome {
	if !found {
		return v.unmapped()
	}
	return resolved(span)
}

func fixedSpan(c importer.Concept) string {
	span, _ := importer.Emit(c, nil)
	return span
}

func restRule(table map[string]importer.Concept) tokenRule {
	return func(v tokenView) tokenOutcome {
		concept, known := table[v.rest]
		if !known {
			return v.unmapped()
		}
		return resolved(fixedSpan(concept))
	}
}

func rangeEnd(restRaw string) (int, bool) {
	m := rangeEndRe.FindStringSubmatch(restRaw)
	if m == nil {
		return 0, false
	}
	end, err := strconv.Atoi(m[1])
	if err != nil {
		return math.MaxInt, true
	}
	return end, true
}

func headless(v tokenView) tokenOutcome {
	if end, isRange := rangeEnd(v.restRaw); isRange {
		if end < 2 {
			return v.unmapped()
		}
		return v.mapped(importer.Slice(nil, new(end-1), nil))
	}
	if v.delimited && v.rest != "" {
		return v.unmapped()
	}
	return v.silent()
}

func positionalRule(v tokenView) tokenOutcome {
	n, _ := strconv.Atoi(v.head)
	return v.mapped(positionalSpan(v.restRaw, n))
}

func positionalSpan(restRaw string, n int) (string, bool) {
	if restRaw == "" {
		return importer.Positional(n, nil)
	}
	if restRaw == ":" {
		return colonSpan(n)
	}
	if end, isRange := rangeEnd(restRaw); isRange {
		return importer.Slice(new(n), new(end), nil)
	}
	if m := fallbackRe.FindStringSubmatch(restRaw); m != nil {
		return importer.Positional(n, new(m[1]))
	}
	return "", false
}

func colonSpan(n int) (string, bool) {
	if n == 1 {
		return importer.Emit(importer.ConceptArgs, nil)
	}
	return importer.Slice(new(n), nil, nil)
}

func argsParam(v tokenView) tokenOutcome {
	if v.delimited || v.rest != "" {
		return v.unmapped()
	}
	return resolved(fixedSpan(importer.ConceptArgs))
}

func getCounterParam(v tokenView) tokenOutcome {
	name := firstWord(v.restRaw)
	if name == "" {
		return v.unmapped()
	}
	return v.mapped(importer.Emit(importer.ConceptCounter, new(importer.NormalizeName(name))))
}

func firstWord(s string) string {
	words := importer.FieldsJS(s)
	if len(words) == 0 {
		return ""
	}
	return words[0]
}

func chooseParam(v tokenView) tokenOutcome {
	if v.delimited {
		return v.unmapped()
	}
	span, found := pickSpan(pickSpec(v.restRaw))
	return v.mapped(span, found)
}

func timeParam(v tokenView) tokenOutcome {
	var payload *string
	if place := importer.TrimJS(v.restRaw); place != "" {
		payload = new(place)
	}
	return v.mapped(importer.Emit(importer.ConceptTime, payload))
}

func mathParam(v tokenView) tokenOutcome {
	expr := importer.TrimJS(v.restRaw)
	if expr == "" {
		return v.unmapped()
	}
	return v.mapped(importer.Emit(importer.ConceptMath, new(expr)))
}

func repeatParam(v tokenView) tokenOutcome {
	m := repeatRe.FindStringSubmatch(v.restRaw)
	if m == nil {
		return v.unmapped()
	}
	return v.mapped(importer.Emit(importer.ConceptRepeat, new(m[1]+":"+m[2])))
}

func urlfetchRule(v tokenView) tokenOutcome {
	if v.sink == nil || !v.delimited {
		return v.unmapped()
	}
	req, ok := parseUrlfetchArgs(v.restRaw)
	if !ok {
		return v.unmapped()
	}
	key, acquired := v.sink.acquire(req)
	if !acquired {
		return v.unmapped()
	}
	return v.mapped(importer.Emit(importer.ConceptUrlfetch, new(key)))
}
