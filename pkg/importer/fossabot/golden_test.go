// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package fossabot

import (
	"os"
	"reflect"
	"testing"

	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"
)

type goldenDoc struct {
	Manifest    any `json:"manifest"`
	Diagnostics any `json:"diagnostics"`
}

type briefDiagnostic struct {
	Severity  importer.Severity `json:"severity"`
	ItemIndex int               `json:"item_index"`
	Code      string            `json:"code"`
}

func normalized(t *testing.T, v any) any {
	t.Helper()
	var out any
	if err := codec.Unmarshal(bytesOf(t, v), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func readGolden(t *testing.T) goldenDoc {
	t.Helper()
	raw, err := os.ReadFile("../testdata/fossabot-golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden goldenDoc
	if err := codec.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	return golden
}

func parseFixture(t *testing.T) importer.ParseResult {
	t.Helper()
	fixture, err := os.ReadFile("../testdata/fossabot-fixture.json")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := Parse(fixture)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func briefsOf(diags []importer.Diagnostic) []briefDiagnostic {
	var briefs []briefDiagnostic
	for _, d := range diags {
		briefs = append(briefs, briefDiagnostic{d.Severity, d.ItemIndex, d.Code})
	}
	return briefs
}

func TestFixtureGolden(t *testing.T) {
	golden := readGolden(t)
	parsed := parseFixture(t)

	t.Run("manifest matches the committed bytes", func(t *testing.T) {
		if got := normalized(t, parsed.Manifest); !reflect.DeepEqual(got, golden.Manifest) {
			t.Errorf("manifest mismatch\n got: %s\nwant: %s", bytesOf(t, got), bytesOf(t, golden.Manifest))
		}
	})

	t.Run("diagnostic sequence matches the committed bytes", func(t *testing.T) {
		if got := normalized(t, briefsOf(parsed.Diagnostics)); !reflect.DeepEqual(got, golden.Diagnostics) {
			t.Errorf("diagnostics mismatch\n got: %s\nwant: %s", bytesOf(t, got), bytesOf(t, golden.Diagnostics))
		}
	})

	t.Run("the golden manifest is itself valid for commit", func(t *testing.T) {
		if got := errorCodes(importer.ValidateManifest(&parsed.Manifest)); len(got) != 0 {
			t.Errorf("validation errors = %v", got)
		}
	})
}
