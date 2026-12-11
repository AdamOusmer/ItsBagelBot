// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package kit_test

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"

	"ItsBagelBot/web/dashboard/kit"
)

type numberCase struct {
	Locale string `json:"locale"`
	Kind   string `json:"kind"`
	Input  string `json:"input"`
	Value  string `json:"value"`
	Unit   string `json:"unit"`
	Want   string `json:"want"`
}

type numberOutput struct{ got, value, unit string }

func formatted(t *testing.T, c numberCase) numberOutput {
	t.Helper()
	locale := kit.Locale(c.Locale)
	switch c.Kind {
	case "rate":
		rate, err := strconv.ParseFloat(c.Input, 64)
		if err != nil {
			t.Fatal(err)
		}
		return numberOutput{got: kit.FormatRate(rate, locale)}
	case "hours":
		seconds, err := strconv.ParseUint(c.Input, 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		return numberOutput{got: kit.FormatHours(seconds, locale)}
	}
	value, unit := kit.FormatCompact(c.Input, locale)
	return numberOutput{got: kit.FormatCount(c.Input, locale), value: value, unit: unit}
}

func TestNumberFormattingMatchesIntl(t *testing.T) {
	raw, err := os.ReadFile("testdata/numfmt.golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []numberCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.Locale+"/"+c.Kind+"/"+c.Input, func(t *testing.T) {
			got, want := formatted(t, c), numberOutput{c.Want, c.Value, c.Unit}
			if got != want {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
}
