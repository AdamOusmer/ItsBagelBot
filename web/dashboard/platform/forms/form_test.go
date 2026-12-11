// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package forms_test

import (
	"math"
	"testing"

	"ItsBagelBot/web/dashboard/platform/forms"
)

func TestJSNumberAndSeconds(t *testing.T) {
	cases := []struct {
		raw     string
		want    float64
		wantOK  bool
		seconds float64
	}{
		{"", 0, true, 0},
		{"   ", 0, true, 0},
		{"0x10", 16, true, 16},
		{"0b101", 5, true, 5},
		{"0o10", 8, true, 8},
		{"1_000", 0, false, 0},
		{"-5.2", -5.2, true, 0},
		{"12.9", 12.9, true, 12},
		{"Infinity", math.Inf(1), true, 0},
		{"abc", 0, false, 0},
	}
	for _, c := range cases {
		t.Run(c.raw, func(t *testing.T) {
			got, ok := forms.JSNumber(c.raw)
			if ok != c.wantOK {
				t.Fatalf("JSNumber(%q) ok = %v, want %v", c.raw, ok, c.wantOK)
			}
			if ok && got != c.want {
				t.Fatalf("JSNumber(%q) = %v, want %v", c.raw, got, c.want)
			}
			form := forms.Form{"s": c.raw}
			if sec := form.Seconds("s"); sec != c.seconds {
				t.Fatalf("Seconds(%q) = %v, want %v", c.raw, sec, c.seconds)
			}
		})
	}
}
