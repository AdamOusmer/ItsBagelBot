// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package analyticsview

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"
)

type jsFloat float64
type countNum int64
type currencyCode string

type direction string

const (
	up   direction = "up"
	down direction = "down"
	flat direction = "flat"
)

type change struct {
	text  string
	trend direction
}

func jsRound(value jsFloat) float64 { return math.Floor(float64(value) + 0.5) }

func toFixed(value jsFloat, digits int) string {
	if value < 0 {
		return "-" + toFixed(-value, digits)
	}
	if isHalfTie(value, digits) {
		scaled := math.Floor(float64(value) * math.Pow10(digits))
		return strconv.FormatFloat((scaled+1)/math.Pow10(digits), 'f', digits, 64)
	}
	return strconv.FormatFloat(float64(value), 'f', digits, 64)
}

func isHalfTie(value jsFloat, digits int) bool {
	exact := new(big.Rat).SetFloat64(float64(value))
	if exact == nil {
		return false
	}
	doubled := exact.Mul(exact, new(big.Rat).SetFloat64(2*math.Pow10(digits)))
	return doubled.IsInt() && doubled.Num().Bit(0) == 1
}

func fmtCount(n countNum) string {
	digits := strconv.FormatInt(int64(n), 10)
	sign := ""
	if n < 0 {
		sign, digits = "-", digits[1:]
	}
	var out strings.Builder
	for i, r := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			out.WriteByte(',')
		}
		out.WriteRune(r)
	}
	return sign + out.String()
}

func fmtFloat(n jsFloat) string {
	if math.IsNaN(float64(n)) {
		return "NaN"
	}
	return fmtCount(countNum(jsRound(n)))
}

func decimal(n jsFloat) string { return toFixed(n, 1) }

func signed(n countNum) string {
	if n > 0 {
		return "+" + fmtCount(n)
	}
	return fmtCount(n)
}

func dateLabel(day dayKey) string {
	parsed, err := time.Parse(dayLayout, string(day))
	if err != nil {
		return "Invalid Date"
	}
	return parsed.Format("Jan 2, 2006")
}

func ratio(part, whole countNum) (float64, bool) {
	if whole == 0 {
		return 0, false
	}
	return float64(part) / float64(whole) * 100, true
}

func pctText(value jsFloat) string {
	if value == 0 {
		return "0%"
	}
	tenth := jsRound(value*10) / 10
	if tenth < 10 {
		return toFixed(jsFloat(tenth), 1) + "%"
	}
	rounded := jsRound(value)
	if value < 100 && rounded >= 100 {
		text := toFixed(value, 1)
		if text == "100.0" {
			text = "99.9"
		}
		return text + "%"
	}
	return strconv.FormatInt(int64(rounded), 10) + "%"
}

func pct(part, whole countNum) string {
	value, ok := ratio(part, whole)
	if !ok {
		return "-"
	}
	return pctText(jsFloat(value))
}

func trendOf(n jsFloat) direction {
	switch {
	case n > 0:
		return up
	case n < 0:
		return down
	}
	return flat
}

func plus(n jsFloat) string {
	if n > 0 {
		return "+"
	}
	return ""
}

func relativeChange(current, previous countNum) *change {
	if previous == 0 {
		return nil
	}
	n := jsFloat(jsRound(jsFloat(float64(current-previous) / float64(previous) * 100)))
	return &change{text: plus(n) + strconv.FormatInt(int64(n), 10) + "%", trend: trendOf(n)}
}

func pointsChange(current, previous *float64) *change {
	if current == nil || previous == nil {
		return nil
	}
	n := jsFloat(jsRound(jsFloat((*current-*previous)*10)) / 10)
	return &change{text: plus(n) + toFixed(n, 1) + " pts", trend: trendOf(n)}
}

func money(cents countNum, currency currencyCode) string {
	fractionDigits := 2
	if currency == "JPY" || currency == "KRW" {
		fractionDigits = 0
	}
	amount := float64(cents) / 100
	text := toFixed(jsFloat(math.Abs(amount)), fractionDigits)
	whole, fraction, hasFraction := strings.Cut(text, ".")
	wholeInt, _ := strconv.ParseInt(whole, 10, 64)
	text = fmtCount(countNum(wholeInt))
	if hasFraction {
		text += "." + fraction
	}
	sign := ""
	if amount < 0 {
		sign = "-"
	}
	return sign + currencySymbol(currency) + text
}

var currencySymbols = map[currencyCode]string{
	"USD": "$", "EUR": "€", "GBP": "£", "JPY": "¥", "CAD": "CA$", "AUD": "A$",
	"NZD": "NZ$", "MXN": "MX$", "BRL": "R$", "INR": "₹", "KRW": "₩", "CNY": "CN¥", "HKD": "HK$",
}

func currencySymbol(currency currencyCode) string {
	if symbol, known := currencySymbols[currency]; known {
		return symbol
	}
	return string(currency) + " "
}
