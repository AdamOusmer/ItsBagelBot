// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package nightbot

import (
	"regexp"
	"strconv"
	"strings"

	"ItsBagelBot/pkg/importer"
)

const maxPasses = 3

type TranslationResult struct {
	Text      string
	Warns     []string
	JSONFetch bool
}

type TokenResult struct {
	Repl      string
	Warned    bool
	JSONFetch bool
}

func MustEmit(concept importer.Concept) string {
	span, _ := importer.Emit(concept, nil)
	return span
}

var simpleTokens = map[string]string{
	"user":        MustEmit(importer.ConceptUser),
	"touser":      MustEmit(importer.ConceptTouser),
	"channel":     MustEmit(importer.ConceptChannel),
	"query":       MustEmit(importer.ConceptArgs),
	"querystring": MustEmit(importer.ConceptQuerystring),
	"count":       MustEmit(importer.ConceptCount),
}

var fetchHeads = map[string]bool{"urlfetch": true, "customapi": true}

var positionalHead = regexp.MustCompile(`^([1-9]|[12][0-9]|30)$`)

func PositionalToken(token Token) (string, bool) {
	if token.Rest != "" || !positionalHead.MatchString(token.Head) {
		return "", false
	}
	n, _ := strconv.Atoi(token.Head)
	return importer.Positional(n, nil)
}

func Literal(token Token) TokenResult {
	return TokenResult{Repl: token.Raw, Warned: true}
}

func SpanResult(token Token, span string, ok bool) TokenResult {
	if !ok {
		return Literal(token)
	}
	return TokenResult{Repl: span}
}

func timeToken(token Token) (TokenResult, bool) {
	payload := importer.TrimJS(token.Rest)
	if token.Head != "time" || payload == "" {
		return TokenResult{}, false
	}
	span, ok := importer.Emit(importer.ConceptTime, &payload)
	return SpanResult(token, span, ok), true
}

func CountdownSpan(concept importer.Concept, raw string) (string, bool) {
	normalized, ok := importer.NormalizeInstant(raw)
	if !ok {
		return "", false
	}
	return importer.Emit(concept, &normalized)
}

var countdownConcepts = map[string]importer.Concept{
	"countdown": importer.ConceptCountdown,
	"countup":   importer.ConceptCountup,
}

func countdownToken(token Token) (TokenResult, bool) {
	concept, ok := countdownConcepts[token.Head]
	if !ok {
		return TokenResult{}, false
	}
	raw := importer.TrimJS(token.Rest)
	if raw == "" {
		return Literal(token), true
	}
	span, ok := CountdownSpan(concept, raw)
	return SpanResult(token, span, ok), true
}

var specialHandlers = []func(Token) (TokenResult, bool){timeToken, countdownToken, twitchToken}

func specialToken(token Token) (TokenResult, bool) {
	for _, handler := range specialHandlers {
		if res, ok := handler(token); ok {
			return res, true
		}
	}
	return TokenResult{}, false
}

func classify(token Token, sink importer.FetchSlotSink) TokenResult {
	if token.Head == "" {
		return TokenResult{Repl: token.Raw, Warned: token.Rest != ""}
	}
	if simple, ok := simpleTokens[token.Head]; ok {
		if token.Rest == "" {
			return TokenResult{Repl: simple}
		}
		return Literal(token)
	}
	if word, ok := PositionalToken(token); ok {
		return TokenResult{Repl: word}
	}
	if fetchHeads[token.Head] {
		return FetchToken(token, sink)
	}
	if special, ok := specialToken(token); ok {
		return special
	}
	return Literal(token)
}

func FetchToken(token Token, sink importer.FetchSlotSink) TokenResult {
	if sink == nil {
		return Literal(token)
	}
	args, ok := ParseFetchArgs(token.Rest)
	if !ok {
		return Literal(token)
	}
	key, ok := sink.Acquire(args.URL)
	if !ok {
		return Literal(token)
	}
	span, ok := importer.Emit(importer.ConceptUrlfetch, &key)
	if !ok {
		return Literal(token)
	}
	return TokenResult{Repl: span, JSONFetch: args.JSON}
}

type Warnings struct {
	seen   map[string]struct{}
	Tokens []string
}

func NewWarnings() *Warnings {
	return &Warnings{seen: map[string]struct{}{}}
}

func (w *Warnings) Note(raw string) {
	if _, ok := w.seen[raw]; ok {
		return
	}
	w.seen[raw] = struct{}{}
	w.Tokens = append(w.Tokens, raw)
}

type Classify func(Token) TokenResult

type TranslationBudget interface {
	Scan(text string) error
	Visit() error
	Append(currentLength int, fragment string) error
}

type unlimited struct{}

func (unlimited) Scan(string) error        { return nil }
func (unlimited) Visit() error             { return nil }
func (unlimited) Append(int, string) error { return nil }

func orUnlimited(budget TranslationBudget) TranslationBudget {
	if budget == nil {
		return unlimited{}
	}
	return budget
}

type TranslationOutput struct {
	budget    TranslationBudget
	fragments []string
	length    int
}

func NewTranslationOutput(budget TranslationBudget) *TranslationOutput {
	return &TranslationOutput{budget: orUnlimited(budget)}
}

func (o *TranslationOutput) Append(fragment string) error {
	if err := o.budget.Append(o.length, fragment); err != nil {
		return err
	}
	if fragment == "" {
		return nil
	}
	o.fragments = append(o.fragments, fragment)
	o.length += importer.UTF16Len(fragment)
	return nil
}

func (o *TranslationOutput) Text() string {
	return strings.Join(o.fragments, "")
}

type passRun struct {
	text      string
	classify  Classify
	warns     *Warnings
	budget    TranslationBudget
	out       *TranslationOutput
	pos       int
	changed   bool
	jsonFetch bool
}

func (r *passRun) visit(token Token) error {
	if err := r.budget.Visit(); err != nil {
		return err
	}
	res := r.classify(token)
	if err := r.out.Append(r.text[r.pos:token.Start]); err != nil {
		return err
	}
	if err := r.out.Append(res.Repl); err != nil {
		return err
	}
	r.jsonFetch = r.jsonFetch || res.JSONFetch
	r.changed = r.changed || res.Repl != token.Raw
	r.pos = token.End
	if res.Warned {
		r.warns.Note(token.Raw)
	}
	return nil
}

func translatePass(text string, classify Classify, warns *Warnings, budget TranslationBudget) (*passRun, error) {
	budget = orUnlimited(budget)
	if err := budget.Scan(text); err != nil {
		return nil, err
	}
	run := &passRun{text: text, classify: classify, warns: warns, budget: budget, out: NewTranslationOutput(budget)}
	for _, token := range ScanTokens(text) {
		if err := run.visit(token); err != nil {
			return nil, err
		}
	}
	if err := run.out.Append(text[run.pos:]); err != nil {
		return nil, err
	}
	return run, nil
}

type PassesResult struct {
	Text      string
	JSONFetch bool
}

func RunPasses(inText string, classify Classify, warns *Warnings, budget TranslationBudget) (PassesResult, error) {
	res := PassesResult{Text: inText}
	for range maxPasses {
		run, err := translatePass(res.Text, classify, warns, budget)
		if err != nil {
			return PassesResult{}, err
		}
		res.Text = run.out.Text()
		res.JSONFetch = res.JSONFetch || run.jsonFetch
		if !run.changed {
			break
		}
	}
	return res, nil
}

func translateVariables(inText string, sink importer.FetchSlotSink) TranslationResult {
	warns := NewWarnings()
	res, _ := RunPasses(inText, func(token Token) TokenResult { return classify(token, sink) }, warns, nil)
	return TranslationResult{Text: res.Text, Warns: warns.Tokens, JSONFetch: res.JSONFetch}
}
