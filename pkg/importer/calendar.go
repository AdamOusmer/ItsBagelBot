// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer

import (
	"regexp"
	"strconv"
)

var rfc3339Re = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})[Tt](\d{2}):(\d{2}):(\d{2})(\.\d+)?(?:[Zz]|[+-]\d{2}:\d{2})$`)

func isRFC3339(s string) bool {
	m := rfc3339Re.FindStringSubmatch(s)
	if m == nil {
		return false
	}
	day := CalendarDay{Y: atoi(m[1]), Mo: atoi(m[2]), D: atoi(m[3])}
	clock := clockTime{H: atoi(m[4]), Mi: atoi(m[5]), S: atoi(m[6])}
	return ValidCalendarDay(day) && validClock(clock)
}

func atoi(digits string) int {
	n, _ := strconv.Atoi(digits)
	return n
}

type CalendarDay struct {
	Y, Mo, D int
}

type clockTime struct {
	H, Mi, S int
}

func ValidCalendarDay(day CalendarDay) bool {
	if day.D < 1 {
		return false
	}
	days, ok := monthLength(day.Y, day.Mo)
	return ok && day.D <= days
}

func monthLength(y, mo int) (int, bool) {
	if mo < 1 || mo > 12 {
		return 0, false
	}
	february := 28
	if isLeapYear(y) {
		february = 29
	}
	daysInMonth := [12]int{31, february, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	return daysInMonth[mo-1], true
}

func isLeapYear(y int) bool {
	if y%400 == 0 {
		return true
	}
	return y%4 == 0 && y%100 != 0
}

func validClock(time clockTime) bool {
	return time.H <= 23 && time.Mi <= 59 && time.S <= 60
}
