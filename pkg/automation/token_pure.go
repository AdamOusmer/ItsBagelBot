// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"context"
	"net/url"
	"strings"
	"time"

	"ItsBagelBot/internal/domain/i18n"
	"ItsBagelBot/pkg/tmpl"
)

const (
	dateLayout      = "2006-01-02"
	choiceTokenName = "choice"
)

type Pure struct {
	Now    func() time.Time
	IntN   func(n int) int
	Locale string
}

var pureUtils = map[string]func(Pure, string) string{
	"math":        func(_ Pure, payload string) string { return evalTokenMath(payload) },
	"queryescape": func(_ Pure, payload string) string { return url.QueryEscape(payload) },
	"pathescape":  func(_ Pure, payload string) string { return url.PathEscape(payload) },
	"repeat":      func(_ Pure, payload string) string { return repeatPhrase(payload) },
	"countdown":   Pure.countdownUtil,
	"countup":     Pure.countupUtil,
}

func PureUtilNames() []string {
	names := make([]string, 0, len(pureUtils))
	for name := range pureUtils {
		names = append(names, name)
	}
	return names
}

func (p Pure) countdownUtil(payload string) string { return p.countdown(payload) }
func (p Pure) countupUtil(payload string) string   { return p.countup(payload) }

func (Pure) Owns(v Var) bool {
	name := v.Name
	if name == "random" || name == choiceTokenName {
		return true
	}
	_, ok := pureUtils[name]
	return ok
}

func (p Pure) Plan(context.Context, []Var) (Values, error) { return p, nil }

func (p Pure) Get(tok Var) (string, bool) {
	util, ok := pureUtils[tok.Name]
	if !ok {
		return p.dynamic(tok)
	}
	if !tok.HasPayload {
		return "", false
	}
	return util(p, tok.Payload), true
}

func (p Pure) dynamic(tok Var) (string, bool) {
	if p.IntN == nil {
		return tmpl.Dynamic(tok)
	}
	return tmpl.DynamicWith(tok, p.IntN)
}

func (p Pure) now() time.Time {
	if p.Now == nil {
		return time.Now()
	}
	return p.Now()
}

func (p Pure) countdown(payload string) string {
	at, ok := parseInstant(payload)
	if !ok {
		return ""
	}
	return p.humanize(at.Sub(p.now()))
}

func (p Pure) countup(payload string) string {
	at, ok := parseInstant(payload)
	if !ok {
		return ""
	}
	return p.humanize(p.now().Sub(at))
}

func (p Pure) humanize(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	return i18n.HumanizeDuration(p.Locale, d)
}

func parseInstant(payload string) (time.Time, bool) {
	text := strings.TrimSpace(payload)
	if at, err := time.Parse(time.RFC3339, text); err == nil {
		return at, true
	}
	at, err := time.ParseInLocation(dateLayout, text, time.UTC)
	return at, err == nil
}
