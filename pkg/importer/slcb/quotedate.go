// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package slcb

import (
	"fmt"
	"regexp"
	"strconv"
	"time"

	"ItsBagelBot/pkg/importer"
)

type dateUTC struct {
	y, mo, d, h, mi, s int
}

func (t dateUTC) rfc3339() string {
	return fmt.Sprintf("%d-%02d-%02dT%02d:%02d:%02dZ", t.y, t.mo, t.d, t.h, t.mi, t.s)
}

type dateBuilder func(m []string) (dateUTC, bool)

type dateLayout struct {
	re    *regexp.Regexp
	build dateBuilder
}

var rfc3339Re = regexp.MustCompile(`^([0-9]{4})-([0-9]{2})-([0-9]{2})[Tt]([0-9]{2}):([0-9]{2}):([0-9]{2})(\.[0-9]+)?(?:[Zz]|([+-][0-9]{2}):([0-9]{2}))$`)

var dateLayouts = []dateLayout{
	{regexp.MustCompile(`^([0-9]{4})-([0-9]{2})-([0-9]{2}) ([0-9]{2}):([0-9]{2}):([0-9]{2})$`), buildYMDHMS},
	{regexp.MustCompile(`^([0-9]{4})-([0-9]{2})-([0-9]{2})T([0-9]{2}):([0-9]{2}):([0-9]{2})$`), buildYMDHMS},
	{regexp.MustCompile(`^([0-9]{2})/([0-9]{2})/([0-9]{4}) ([0-9]{2}):([0-9]{2})$`), buildMDYHM},
	{regexp.MustCompile(`^([0-9]{1,2})/([0-9]{1,2})/([0-9]{4}) ([0-9]{1,2}):([0-9]{2}) (AM|PM)$`), buildMDYHM12},
	{regexp.MustCompile(`^([0-9]{2})/([0-9]{2})/([0-9]{4})$`), buildMDY},
}

func parseQuoteDate(raw string) (string, bool) {
	raw = importer.TrimJS(raw)
	if t, ok := parseRFC3339(raw); ok {
		return t.rfc3339(), true
	}
	for _, layout := range dateLayouts {
		m := layout.re.FindStringSubmatch(raw)
		if m == nil {
			continue
		}
		if t, ok := layout.build(m); ok {
			return t.rfc3339(), true
		}
	}
	return "", false
}

func num(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func mkDate(t dateUTC) (dateUTC, bool) {
	validDay := importer.ValidCalendarDay(importer.CalendarDay{Y: t.y, Mo: t.mo, D: t.d})
	validTime := t.h <= 23 && t.mi <= 59 && t.s <= 59
	return t, validDay && validTime
}

func buildYMDHMS(m []string) (dateUTC, bool) {
	return mkDate(dateUTC{num(m[1]), num(m[2]), num(m[3]), num(m[4]), num(m[5]), num(m[6])})
}

func buildMDYHM(m []string) (dateUTC, bool) {
	return mkDate(dateUTC{y: num(m[3]), mo: num(m[1]), d: num(m[2]), h: num(m[4]), mi: num(m[5])})
}

func buildMDY(m []string) (dateUTC, bool) {
	return mkDate(dateUTC{y: num(m[3]), mo: num(m[1]), d: num(m[2])})
}

func buildMDYHM12(m []string) (dateUTC, bool) {
	h := num(m[4])
	if h < 1 || h > 12 {
		return dateUTC{}, false
	}
	if m[6] == "PM" && h != 12 {
		h += 12
	}
	if m[6] == "AM" && h == 12 {
		h = 0
	}
	return mkDate(dateUTC{y: num(m[3]), mo: num(m[1]), d: num(m[2]), h: h, mi: num(m[5])})
}

func parseRFC3339(s string) (dateUTC, bool) {
	m := rfc3339Re.FindStringSubmatch(s)
	if m == nil {
		return dateUTC{}, false
	}
	base, ok := buildYMDHMS(m)
	if !ok || m[8] == "" {
		return base, ok
	}
	sign := 1
	if m[8][0] == '-' {
		sign = -1
	}
	offsetMinutes := sign * (num(m[8][1:])*60 + num(m[9]))
	year := base.y
	if year <= 99 {
		year += 1900
	}
	shifted := time.Date(year, time.Month(base.mo), base.d, base.h, base.mi, base.s, 0, time.UTC).Add(-time.Duration(offsetMinutes) * time.Minute)
	return dateUTC{shifted.Year(), int(shifted.Month()), shifted.Day(), shifted.Hour(), shifted.Minute(), shifted.Second()}, true
}
