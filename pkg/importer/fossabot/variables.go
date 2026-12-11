// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package fossabot

import (
	"fmt"
	"math"
	"regexp"
	"strconv"

	"ItsBagelBot/pkg/importer"
	"ItsBagelBot/pkg/importer/nightbot"
)

const (
	maxReferenceDepth  = 3
	maxExpandedUnits   = 64 << 10
	maxTranslationWork = 1 << 20
	maxTokenVisits     = 8192
	maxImportWork      = 64 << 20
)

type workBudget struct {
	remaining int
}

func newWorkBudget() *workBudget {
	return &workBudget{remaining: maxImportWork}
}

func (b *workBudget) consume(units int) error {
	if units > b.remaining {
		return limitError("the import translation work limit")
	}
	b.remaining -= units
	return nil
}

func limitError(limit string) error {
	return exportError(fmt.Sprintf("importer/fossabot: response expansion exceeds %s; simplify command references and try again", limit))
}

type responseBudget struct {
	shared          *workBudget
	remainingWork   int
	remainingVisits int
}

func newResponseBudget(shared *workBudget) *responseBudget {
	return &responseBudget{shared: shared, remainingWork: maxTranslationWork, remainingVisits: maxTokenVisits}
}

func (b *responseBudget) consume(units int) error {
	if units > b.remainingWork {
		return limitError("the per-response translation work limit")
	}
	if err := b.shared.consume(units); err != nil {
		return err
	}
	b.remainingWork -= units
	return nil
}

func (b *responseBudget) Scan(text string) error {
	units := importer.UTF16Len(text)
	if units > maxExpandedUnits {
		return limitError("the 64 Ki-character intermediate response limit")
	}
	return b.consume(units)
}

func (b *responseBudget) Visit() error {
	if b.remainingVisits == 0 {
		return limitError("the per-response token visit limit")
	}
	b.remainingVisits--
	return nil
}

func (b *responseBudget) Append(currentLength int, fragment string) error {
	units := importer.UTF16Len(fragment)
	if units > maxExpandedUnits-currentLength {
		return limitError("the 64 Ki-character intermediate response limit")
	}
	return b.consume(units)
}

type translationResult struct {
	text  string
	warns []string
}

type translationContext struct {
	sink       importer.FetchSlotSink
	lookup     func(name string) (string, bool)
	workBudget *workBudget
}

type handler func(nightbot.Token) (nightbot.TokenResult, bool)

var simpleTokens = map[string]string{
	"user":       nightbot.MustEmit(importer.ConceptUser),
	"sender":     nightbot.MustEmit(importer.ConceptUser),
	"touser":     nightbot.MustEmit(importer.ConceptTouser),
	"channel":    nightbot.MustEmit(importer.ConceptChannel),
	"uptime":     nightbot.MustEmit(importer.ConceptUptime),
	"title":      nightbot.MustEmit(importer.ConceptTitle),
	"query":      nightbot.MustEmit(importer.ConceptArgs),
	"game":       nightbot.MustEmit(importer.ConceptGame),
	"followage":  nightbot.MustEmit(importer.ConceptFollowage),
	"accountage": nightbot.MustEmit(importer.ConceptAccountage),
	"time":       nightbot.MustEmit(importer.ConceptTime),
}

var subfieldTokens = map[string]string{
	"user.id":         nightbot.MustEmit(importer.ConceptUserID),
	"user.login":      nightbot.MustEmit(importer.ConceptUserLogin),
	"chatters.random": nightbot.MustEmit(importer.ConceptRandomViewer),
	"chatters.count":  nightbot.MustEmit(importer.ConceptChatters),
	"user.followers":  nightbot.MustEmit(importer.ConceptFollowers),
}

const lineText = `[^\n\r\x{2028}\x{2029}]`

var (
	countGet  = regexp.MustCompile(`^\.get` + importer.ReSpace + `+(` + lineText + `+)$`)
	randint   = regexp.MustCompile(`^` + importer.ReSpace + `+(-?\d+)` + importer.ReSpace + `+(-?\d+)` + importer.ReSpace + `*$`)
	repeat    = regexp.MustCompile(`(?s)^` + importer.ReSpace + `+(\d+)` + importer.ReSpace + `+(.+)$`)
	indexHead = regexp.MustCompile(`^(index|fromindex)(\d+)$`)
)

func spanAt(token nightbot.Token, concept importer.Concept, payload string) (nightbot.TokenResult, bool) {
	span, ok := importer.Emit(concept, &payload)
	return nightbot.SpanResult(token, span, ok), true
}

func countGetToken(token nightbot.Token) (nightbot.TokenResult, bool) {
	m := countGet.FindStringSubmatch(token.Rest)
	if m == nil {
		return nightbot.TokenResult{}, false
	}
	return spanAt(token, importer.ConceptCounter, importer.NormalizeName(importer.TrimJS(m[1])))
}

func randintToken(token nightbot.Token) (nightbot.TokenResult, bool) {
	m := randint.FindStringSubmatch(token.Rest)
	if m == nil {
		return nightbot.TokenResult{}, false
	}
	a, _ := strconv.ParseFloat(m[1], 64)
	b, _ := strconv.ParseFloat(m[2], 64)
	return spanAt(token, importer.ConceptRandom, importer.JSNumber(min(a, b))+"-"+importer.JSNumber(max(a, b)))
}

func mathToken(token nightbot.Token) (nightbot.TokenResult, bool) {
	expr := importer.TrimJS(token.Rest)
	if expr == "" {
		return nightbot.TokenResult{}, false
	}
	return spanAt(token, importer.ConceptMath, expr)
}

func countdownToken(token nightbot.Token) (nightbot.TokenResult, bool) {
	raw := importer.TrimJS(token.Rest)
	if raw == "" {
		return nightbot.TokenResult{}, false
	}
	span, ok := nightbot.CountdownSpan(importer.ConceptCountdown, raw)
	return nightbot.SpanResult(token, span, ok), true
}

func repeatToken(token nightbot.Token) (nightbot.TokenResult, bool) {
	m := repeat.FindStringSubmatch(token.Rest)
	if m == nil {
		return nightbot.TokenResult{}, false
	}
	return spanAt(token, importer.ConceptRepeat, m[1]+":"+m[2])
}

func wholeNumber(digits string) int {
	n, err := strconv.Atoi(digits)
	if err != nil {
		return math.MaxInt32
	}
	return n
}

func indexToken(token nightbot.Token) (nightbot.TokenResult, bool) {
	m := indexHead.FindStringSubmatch(token.Head)
	if m == nil {
		return nightbot.TokenResult{}, false
	}
	n := wholeNumber(m[2])
	var fallback *string
	if text := importer.TrimJS(token.Rest); text != "" {
		fallback = &text
	}
	var span string
	var ok bool
	if m[1] == "index" {
		span, ok = importer.Positional(n, fallback)
	} else {
		span, ok = importer.Slice(&n, nil, fallback)
	}
	return nightbot.SpanResult(token, span, ok), true
}

var headHandlers = map[string]handler{
	"count":     countGetToken,
	"randint":   randintToken,
	"math":      mathToken,
	"countdown": countdownToken,
	"repeat":    repeatToken,
}

func classify(token nightbot.Token, ctx translationContext) nightbot.TokenResult {
	if token.Head == "" {
		return nightbot.TokenResult{Repl: token.Raw, Warned: token.Rest != ""}
	}
	if mapped, ok := subfieldOrPositional(token); ok {
		return nightbot.TokenResult{Repl: mapped}
	}
	if simple, ok := simpleTokens[token.Head]; ok {
		if token.Rest == "" {
			return nightbot.TokenResult{Repl: simple}
		}
		return nightbot.Literal(token)
	}
	if handled, ok := headToken(token); ok {
		return handled
	}
	if token.Head == "customapi" {
		return nightbot.FetchToken(token, ctx.sink)
	}
	return nightbot.Literal(token)
}

func subfieldOrPositional(token nightbot.Token) (string, bool) {
	if mapped, ok := subfieldTokens[token.Head+token.Rest]; ok {
		return mapped, true
	}
	return nightbot.PositionalToken(token)
}

func headToken(token nightbot.Token) (nightbot.TokenResult, bool) {
	if h, ok := headHandlers[token.Head]; ok {
		if res, handled := h(token); handled {
			return res, true
		}
	}
	return indexToken(token)
}

type referenceExpansion struct {
	ctx    translationContext
	warns  *nightbot.Warnings
	budget *responseBudget
}

func (e *referenceExpansion) expand(text string, depth int) (string, error) {
	if err := e.budget.Scan(text); err != nil {
		return "", err
	}
	out := nightbot.NewTranslationOutput(e.budget)
	pos := 0
	for _, token := range nightbot.ScanTokens(text) {
		if err := e.budget.Visit(); err != nil {
			return "", err
		}
		if err := out.Append(text[pos:token.Start]); err != nil {
			return "", err
		}
		expanded, err := e.expandOne(token, depth)
		if err != nil {
			return "", err
		}
		if err := out.Append(expanded); err != nil {
			return "", err
		}
		pos = token.End
	}
	if err := out.Append(text[pos:]); err != nil {
		return "", err
	}
	return out.Text(), nil
}

func (e *referenceExpansion) expandOne(token nightbot.Token, depth int) (string, error) {
	if token.Head != "references" {
		return token.Raw, nil
	}
	target, ok := e.referenceTarget(token, depth)
	if !ok {
		e.warns.Note(token.Raw)
		return token.Raw, nil
	}
	return e.expand(target, depth+1)
}

func (e *referenceExpansion) referenceTarget(token nightbot.Token, depth int) (string, bool) {
	name := importer.TrimJS(token.Rest)
	if depth >= maxReferenceDepth || !e.canLookup(name) {
		return "", false
	}
	return e.ctx.lookup(name)
}

func (e *referenceExpansion) canLookup(name string) bool {
	return name != "" && e.ctx.lookup != nil
}

func translateVariables(inText string, ctx translationContext) (translationResult, error) {
	if ctx.workBudget == nil {
		ctx.workBudget = newWorkBudget()
	}
	warns := nightbot.NewWarnings()
	budget := newResponseBudget(ctx.workBudget)
	expanded, err := (&referenceExpansion{ctx: ctx, warns: warns, budget: budget}).expand(inText, 0)
	if err != nil {
		return translationResult{}, err
	}
	res, err := nightbot.RunPasses(expanded, func(token nightbot.Token) nightbot.TokenResult { return classify(token, ctx) }, warns, budget)
	if err != nil {
		return translationResult{}, err
	}
	return translationResult{text: res.Text, warns: warns.Tokens}, nil
}
