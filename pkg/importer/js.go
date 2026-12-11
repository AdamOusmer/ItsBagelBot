// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer

import (
	"bytes"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const jsSpaceChars = `\t\n\v\f\r \x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`

const (
	ReSpace    = `[` + jsSpaceChars + `]`
	ReNonSpace = `[^` + jsSpaceChars + `]`
)

func isJSSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return r >= 0x2000 && r <= 0x200a
}

func TrimJS(s string) string {
	return strings.TrimFunc(s, isJSSpace)
}

func TrimStartJS(s string) string {
	return strings.TrimLeftFunc(s, isJSSpace)
}

func FieldsJS(s string) []string {
	return strings.FieldsFunc(s, isJSSpace)
}

var dottedI = strings.NewReplacer("İ", "i̇")

func LowerJS(s string) string {
	return strings.ToLower(dottedI.Replace(s))
}

func LowerASCII(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}

func Quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		writeQuoted(&b, r)
	}
	b.WriteByte('"')
	return b.String()
}

var quoteEscapes = map[rune]string{
	'"':  `\"`,
	'\\': `\\`,
	'\b': `\b`,
	'\f': `\f`,
	'\n': `\n`,
	'\r': `\r`,
	'\t': `\t`,
}

func writeQuoted(b *strings.Builder, r rune) {
	if esc, ok := quoteEscapes[r]; ok {
		b.WriteString(esc)
		return
	}
	if r < 0x20 {
		fmt.Fprintf(b, `\u%04x`, r)
		return
	}
	b.WriteRune(r)
}

func JSNumber(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	case f == 0:
		return "0"
	}
	if abs := math.Abs(f); abs >= 1e-6 && abs < 1e21 {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	mantissa, exponent, _ := strings.Cut(strconv.FormatFloat(f, 'e', -1, 64), "e")
	return mantissa + "e" + exponent[:1] + strings.TrimLeft(exponent[1:], "0")
}

func UTF16Len(s string) int {
	n := 0
	for _, r := range s {
		n++
		if r >= 0x10000 {
			n++
		}
	}
	return n
}

func DecodeLossy(b []byte) string {
	b = bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf})
	var out strings.Builder
	out.Grow(len(b))
	for i := 0; i < len(b); {
		r, size := utf8.DecodeRune(b[i:])
		if r == utf8.RuneError && size == 1 {
			out.WriteRune(utf8.RuneError)
			i += invalidRunLen(b[i:])
			continue
		}
		out.WriteRune(r)
		i += size
	}
	return out.String()
}

type continuation struct {
	need   int
	lo, hi byte
}

type leadRange struct {
	from, to byte
	next     continuation
}

var leadRanges = []leadRange{
	{0xc2, 0xdf, continuation{1, 0x80, 0xbf}},
	{0xe0, 0xe0, continuation{2, 0xa0, 0xbf}},
	{0xe1, 0xec, continuation{2, 0x80, 0xbf}},
	{0xed, 0xed, continuation{2, 0x80, 0x9f}},
	{0xee, 0xef, continuation{2, 0x80, 0xbf}},
	{0xf0, 0xf0, continuation{3, 0x90, 0xbf}},
	{0xf1, 0xf3, continuation{3, 0x80, 0xbf}},
	{0xf4, 0xf4, continuation{3, 0x80, 0x8f}},
}

func leadContinuation(lead byte) continuation {
	for _, r := range leadRanges {
		if lead >= r.from && lead <= r.to {
			return r.next
		}
	}
	return continuation{}
}

func invalidRunLen(b []byte) int {
	c := leadContinuation(b[0])
	n := 1
	for k := 0; k < c.need && n < len(b); k++ {
		if b[n] < c.lo || b[n] > c.hi {
			break
		}
		c.lo, c.hi = 0x80, 0xbf
		n++
	}
	return n
}

type dateText string

type zoneName string

var (
	dateOnlyRe    = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})$`)
	timeOnlyRe    = regexp.MustCompile(`^\d{1,2}:\d{2}(:\d{2})?` + ReSpace + `*([aA][mM]|[pP][mM])?` + ReSpace + `*[a-zA-Z0-9:+-]*$`)
	zoneOffsetRe  = regexp.MustCompile(`^([+-])(\d{2}):?(\d{2})$`)
	monthNameRe   = regexp.MustCompile(`^([A-Za-z]{3})` + ReSpace + `+(\d{1,2}),?` + ReSpace + `+(\d{4})(?:` + ReSpace + `+(\d{1,2}):(\d{2})(?::(\d{2}))?` + ReSpace + `*([AaPp][Mm])?)?` + ReSpace + `+(` + ReNonSpace + `+)$`)
	numericDateRe = regexp.MustCompile(`^(\d{1,2})/(\d{1,2})/(\d{4})(?:` + ReSpace + `+(\d{1,2}):(\d{2})(?::(\d{2}))?` + ReSpace + `*([AaPp][Mm])?)?` + ReSpace + `+(` + ReNonSpace + `+)$`)
)

var monthNumber = map[string]int{
	"jan": 1, "feb": 2, "mar": 3, "apr": 4, "may": 5, "jun": 6,
	"jul": 7, "aug": 8, "sep": 9, "oct": 10, "nov": 11, "dec": 12,
}

var zoneOffsetsMin = map[string]int{
	"utc": 0, "gmt": 0, "z": 0,
	"est": -5 * 60, "edt": -4 * 60,
	"cst": -6 * 60, "cdt": -5 * 60,
	"mst": -7 * 60, "mdt": -6 * 60,
	"pst": -8 * 60, "pdt": -7 * 60,
}

func zoneOffsetMinutes(zone zoneName) (int, bool) {
	if named, ok := zoneOffsetsMin[LowerJS(string(zone))]; ok {
		return named, true
	}
	m := zoneOffsetRe.FindStringSubmatch(string(zone))
	if m == nil {
		return 0, false
	}
	sign := 1
	if m[1] == "-" {
		sign = -1
	}
	return sign * (atoi(m[2])*60 + atoi(m[3])), true
}

type clockFields struct {
	h, mi, s, ampm string
}

func hourFromClock(clock clockFields) int {
	hour := atoi(clock.h)
	if clock.ampm == "" {
		return hour
	}
	isPM := LowerJS(clock.ampm) == "pm"
	if hour == 12 {
		if isPM {
			return 12
		}
		return 0
	}
	if isPM {
		return hour + 12
	}
	return hour
}

func dateTimeToInstant(day CalendarDay, clock clockFields, zone zoneName) (string, bool) {
	if !ValidCalendarDay(day) {
		return "", false
	}
	hour := hourFromClock(clock)
	minute, second := atoi(clock.mi), atoi(clock.s)
	if !validClock(clockTime{H: hour, Mi: minute, S: second}) {
		return "", false
	}
	offsetMin, ok := zoneOffsetMinutes(zone)
	if !ok {
		return "", false
	}
	year := day.Y
	if year >= 0 && year <= 99 {
		year += 1900
	}
	utc := time.Date(year, time.Month(day.Mo), day.D, hour, minute, second, 0, time.UTC)
	return isoString(utc.Add(-time.Duration(offsetMin) * time.Minute)), true
}

func isoString(t time.Time) string {
	if t.Year() > 9999 {
		return fmt.Sprintf("+%06d", t.Year()) + t.Format("-01-02T15:04:05.000Z")
	}
	return t.Format("2006-01-02T15:04:05.000Z")
}

type dateForm func(trimmed dateText) (instant string, matched bool)

func rfc3339Form(trimmed dateText) (string, bool) {
	if isRFC3339(string(trimmed)) {
		return string(trimmed), true
	}
	return "", false
}

func dateOnlyForm(trimmed dateText) (string, bool) {
	m := dateOnlyRe.FindStringSubmatch(string(trimmed))
	if m == nil {
		return "", false
	}
	if ValidCalendarDay(CalendarDay{Y: atoi(m[1]), Mo: atoi(m[2]), D: atoi(m[3])}) {
		return string(trimmed), true
	}
	return "", true
}

func timeOnlyForm(trimmed dateText) (string, bool) {
	return "", timeOnlyRe.MatchString(string(trimmed))
}

func monthNameForm(trimmed dateText) (string, bool) {
	m := monthNameRe.FindStringSubmatch(string(trimmed))
	if m == nil {
		return "", false
	}
	mo, known := monthNumber[LowerJS(m[1])]
	if !known {
		return "", true
	}
	day := CalendarDay{Y: atoi(m[3]), Mo: mo, D: atoi(m[2])}
	instant, _ := dateTimeToInstant(day, clockFields{m[4], m[5], m[6], m[7]}, zoneName(m[8]))
	return instant, true
}

func numericForm(trimmed dateText) (string, bool) {
	m := numericDateRe.FindStringSubmatch(string(trimmed))
	if m == nil {
		return "", false
	}
	day := CalendarDay{Y: atoi(m[3]), Mo: atoi(m[1]), D: atoi(m[2])}
	instant, _ := dateTimeToInstant(day, clockFields{m[4], m[5], m[6], m[7]}, zoneName(m[8]))
	return instant, true
}

var dateForms = []dateForm{rfc3339Form, dateOnlyForm, timeOnlyForm, monthNameForm, numericForm}

func NormalizeInstant(payload string) (string, bool) {
	trimmed := dateText(TrimJS(payload))
	for _, form := range dateForms {
		if instant, matched := form(trimmed); matched {
			return instant, instant != ""
		}
	}
	return "", false
}
