// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package kit

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

const (
	compactFractionDigits = 2
	compactMinGrouping    = 2
	groupSize             = 3
	tableLastExponent     = 15
)

var ten = big.NewInt(10)

type compactStep struct {
	shift int
	unit  string
}

type decimalParts struct{ whole, fraction string }

type localeNumbers struct {
	group       string
	decimal     string
	minGrouping int
	hour        string
	minute      string
	compact     [tableLastExponent + 1]compactStep
}

func numbersOf(locale Locale) localeNumbers {
	if numbers, ok := localeTables[locale]; ok {
		return numbers
	}
	return localeTables[DefaultLocale]
}

func groupDigits(digits string, numbers localeNumbers, minGrouping int) string {
	if len(digits) < groupSize+minGrouping {
		return digits
	}
	var out strings.Builder
	lead := len(digits) % groupSize
	if lead > 0 {
		out.WriteString(digits[:lead])
	}
	for i := lead; i < len(digits); i += groupSize {
		if out.Len() > 0 {
			out.WriteString(numbers.group)
		}
		out.WriteString(digits[i : i+groupSize])
	}
	return out.String()
}

func withFraction(parts decimalParts, numbers localeNumbers, minGrouping int) string {
	text := groupDigits(parts.whole, numbers, minGrouping)
	if parts.fraction == "" {
		return text
	}
	return text + numbers.decimal + parts.fraction
}

func parseCount(raw string) (*big.Int, bool) {
	count, ok := new(big.Int).SetString(strings.TrimSpace(raw), 10)
	if !ok || count.Sign() < 0 {
		return nil, false
	}
	return count, true
}

func FormatCount(raw string, locale Locale) string {
	if unsigned, negative := strings.CutPrefix(strings.TrimSpace(raw), "-"); negative {
		return "-" + FormatCount(unsigned, locale)
	}
	count, ok := parseCount(raw)
	if !ok {
		return "0"
	}
	numbers := numbersOf(locale)
	return withFraction(decimalParts{whole: count.String()}, numbers, numbers.minGrouping)
}

func FormatInt(value int64, locale Locale) string {
	return FormatCount(strconv.FormatInt(value, 10), locale)
}

func scaledHundredths(count *big.Int, shift int) *big.Int {
	divisor := new(big.Int).Exp(ten, big.NewInt(int64(shift)), nil)
	scaled := new(big.Int).Mul(count, big.NewInt(100))
	scaled.Mul(scaled, big.NewInt(2))
	scaled.Add(scaled, divisor)
	return scaled.Div(scaled, new(big.Int).Mul(divisor, big.NewInt(2)))
}

func compactExponent(digits int) int { return min(digits-1, tableLastExponent) }

func compactScale(count *big.Int, numbers localeNumbers) (*big.Int, compactStep) {
	exponent := compactExponent(len(count.String()))
	for {
		step := numbers.compact[exponent]
		scaled := scaledHundredths(count, step.shift)
		grown := len(new(big.Int).Div(scaled, big.NewInt(100)).String()) > exponent-step.shift+1
		if !grown || exponent == tableLastExponent {
			return scaled, step
		}
		exponent++
	}
}

func trimFraction(hundredths int64) string {
	text := strconv.FormatInt(hundredths+100, 10)[1:]
	return strings.TrimRight(text, "0")
}

func FormatCompact(raw string, locale Locale) (value, unit string) {
	count, ok := parseCount(raw)
	if !ok {
		return "0", ""
	}
	numbers := numbersOf(locale)
	scaled, step := compactScale(count, numbers)
	whole, fraction := new(big.Int).DivMod(scaled, big.NewInt(100), new(big.Int))
	return withFraction(decimalParts{whole.String(), trimFraction(fraction.Int64())}, numbers, compactMinGrouping), step.unit
}

func roundedTenths(scaled *big.Float) *big.Int {
	scaled.Mul(scaled, big.NewFloat(10))
	scaled.Add(scaled, big.NewFloat(0.5))
	tenths, _ := scaled.Int(nil)
	return tenths
}

func FormatRate(rate float64, locale Locale) string {
	exact := new(big.Float).SetPrec(256).SetFloat64(max(rate, 0))
	tenths := roundedTenths(exact).String()
	if len(tenths) < 2 {
		tenths = strings.Repeat("0", 2-len(tenths)) + tenths
	}
	numbers := numbersOf(locale)
	cut := len(tenths) - 1
	return withFraction(decimalParts{tenths[:cut], tenths[cut:]}, numbers, numbers.minGrouping)
}

const (
	secondsPerHour   = 3600
	secondsPerMinute = 60
	minutesPerHour   = 60
)

func FormatWait(seconds int64, locale Locale, justJoined string) string {
	minutes := max(seconds, 0) / secondsPerMinute
	if minutes < 1 {
		return justJoined
	}
	numbers := numbersOf(locale)
	rest := fmt.Sprintf(numbers.minute, minutes%minutesPerHour)
	if hours := minutes / minutesPerHour; hours > 0 {
		return fmt.Sprintf(numbers.hour, hours) + " " + rest
	}
	return fmt.Sprintf(numbers.minute, minutes)
}

func FormatHours(seconds uint64, locale Locale) string {
	numbers := numbersOf(locale)
	if seconds >= 10*secondsPerHour {
		hours := (seconds*2 + secondsPerHour) / (2 * secondsPerHour)
		return withFraction(decimalParts{whole: strconv.FormatUint(hours, 10)}, numbers, numbers.minGrouping)
	}
	tenths := (seconds*20 + secondsPerHour) / (2 * secondsPerHour)
	whole, fraction := strconv.FormatUint(tenths/10, 10), strconv.FormatUint(tenths%10, 10)
	if fraction == "0" {
		fraction = ""
	}
	return withFraction(decimalParts{whole, fraction}, numbers, numbers.minGrouping)
}
