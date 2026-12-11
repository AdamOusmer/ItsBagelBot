// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import (
	"strconv"
	"strings"

	"ItsBagelBot/pkg/importer"
)

const maxSafeInt = 1<<53 - 1

type randomRow func(v tokenView) (string, bool)

var (
	randomRows   = []randomRow{bareRandom, dotRandomRange, dotRandomNumber, prefixedRandomPick, plainRandomRange}
	pickPrefixes = []string{".pick", " pick"}
)

type pickScan struct {
	raw   []string
	cur   strings.Builder
	quote rune
}

func classifyRandom(v tokenView) tokenOutcome {
	for _, row := range randomRows {
		if span, found := row(v); found {
			return resolved(span)
		}
	}
	if v.delimited {
		return v.unmapped()
	}
	return v.silent()
}

func bareRandom(v tokenView) (string, bool) {
	if v.restRaw != "" {
		return "", false
	}
	return importer.Emit(importer.ConceptRandom, nil)
}

func dotRandomRange(v tokenView) (string, bool) {
	if !strings.HasPrefix(v.rest, ".") {
		return "", false
	}
	return rangeSpan(rangeSpec(v.restRaw[1:]))
}

func dotRandomNumber(v tokenView) (string, bool) {
	if !strings.HasPrefix(v.rest, ".number") {
		return "", false
	}
	args := importer.FieldsJS(v.restRaw[len(".number"):])
	if len(args) != 1 {
		return "", false
	}
	return rangeSpan(rangeSpec(args[0]))
}

func prefixedRandomPick(v tokenView) (string, bool) {
	for _, prefix := range pickPrefixes {
		if strings.HasPrefix(v.rest, prefix) {
			return pickSpan(pickSpec(v.restRaw[len(prefix):]))
		}
	}
	return "", false
}

func plainRandomRange(v tokenView) (string, bool) {
	if v.delimited || strings.HasPrefix(v.rest, ".") {
		return "", false
	}
	return rangeSpan(rangeSpec(v.restRaw))
}

type rangeSpec string

type pickSpec string

func rangeSpan(s rangeSpec) (string, bool) {
	x, y, ok := parseRange(s)
	if !ok {
		return "", false
	}
	return importer.Emit(importer.ConceptRandom, new(strconv.FormatInt(x, 10)+"-"+strconv.FormatInt(y, 10)))
}

func pickSpan(spec pickSpec) (string, bool) {
	items, ok := pickItems(spec)
	if !ok {
		return "", false
	}
	return importer.Emit(importer.ConceptChoice, new(strings.Join(items, ",")))
}

func parseRange(spec rangeSpec) (int64, int64, bool) {
	s := importer.TrimJS(string(spec))
	for i := len(s) - 2; i > 0; i-- {
		if s[i] != '-' {
			continue
		}
		x, okX := parseSafeInt(importer.TrimJS(s[:i]))
		if !okX {
			continue
		}
		if y, okY := parseSafeInt(importer.TrimJS(s[i+1:])); okY {
			return x, y, true
		}
	}
	return 0, 0, false
}

func parseSafeInt(s string) (int64, bool) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, false
	}
	return n, n >= -maxSafeInt && n <= maxSafeInt
}

func pickItems(spec pickSpec) ([]string, bool) {
	raw, ok := splitPickList(spec)
	if !ok {
		return nil, false
	}
	return sanitizePickItems(raw)
}

func splitPickList(spec pickSpec) ([]string, bool) {
	scan := &pickScan{}
	for _, c := range importer.TrimJS(string(spec)) {
		scan.accept(c)
	}
	if scan.quote != 0 {
		return nil, false
	}
	scan.flush()
	return scan.raw, true
}

func (p *pickScan) accept(c rune) {
	switch {
	case p.quote != 0:
		p.absorbQuoted(c)
	case isQuoteMark(c):
		p.quote = c
	case isPickSeparator(c):
		p.flush()
	default:
		p.cur.WriteRune(c)
	}
}

func (p *pickScan) absorbQuoted(c rune) {
	if c == p.quote {
		p.quote = 0
		return
	}
	p.cur.WriteRune(c)
}

func (p *pickScan) flush() {
	if t := importer.TrimJS(p.cur.String()); t != "" {
		p.raw = append(p.raw, t)
	}
	p.cur.Reset()
}

func isPickSeparator(c rune) bool {
	switch c {
	case ' ', '\t', ',':
		return true
	}
	return false
}

func isQuoteMark(c rune) bool {
	switch c {
	case '\'', '"', '`':
		return true
	}
	return false
}

func sanitizePickItems(raw []string) ([]string, bool) {
	var items []string
	for _, r := range raw {
		t := unwrapQuotes(importer.TrimJS(r))
		if t == "" {
			continue
		}
		if strings.Contains(t, ",") {
			return nil, false
		}
		items = append(items, t)
	}
	return items, len(items) > 0
}

func unwrapQuotes(t string) string {
	if len(t) < 2 || !isQuoteMark(rune(t[0])) {
		return t
	}
	if t[len(t)-1] != t[0] {
		return t
	}
	return importer.TrimJS(t[1 : len(t)-1])
}
