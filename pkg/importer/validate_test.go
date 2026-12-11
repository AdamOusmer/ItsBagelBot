// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer_test

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"
)

type mappingCase struct {
	In struct {
		Name       string `json:"name"`
		Response   string `json:"response"`
		RespIndex  int    `json:"resp_index"`
		Perm       string `json:"perm"`
		Cooldown   int    `json:"cooldown"`
		PermSource string `json:"perm_source"`
	} `json:"in"`
	Out struct {
		NormalizedName string                `json:"normalized_name"`
		Lines          []string              `json:"lines"`
		Diags          []importer.Diagnostic `json:"diags"`
		Perm           catalog.Perm          `json:"perm"`
		PermRecognized bool                  `json:"perm_recognized"`
		Cooldown       int                   `json:"cooldown"`
	} `json:"out"`
}

func TestGoldenReplay(t *testing.T) {
	raw, err := os.ReadFile("testdata/mapping-golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []mappingCase
	if err := codec.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 25 {
		t.Fatalf("golden has %d cases, want 25", len(cases))
	}
	for i, c := range cases {
		lines, diags := importer.CanonicalizeResponse(c.In.Response, c.In.RespIndex)
		perm, recognized := importer.MapPermission(c.In.Perm)
		got := mappingCase{}
		got.Out.NormalizedName = importer.NormalizeName(c.In.Name)
		got.Out.Lines, got.Out.Diags = lines, diags
		got.Out.Perm, got.Out.PermRecognized = perm, recognized
		got.Out.Cooldown = int(importer.ClampCooldown(float64(c.In.Cooldown)))
		if !reflect.DeepEqual(got.Out, c.Out) {
			t.Errorf("case %d: got %+v, want %+v", i, got.Out, c.Out)
		}
	}
}

func TestNormalizeName(t *testing.T) {
	cases := []struct{ in, want string }{
		{"!Social", "social"},
		{"  !lurk  ", "lurk"},
		{"LURK", "lurk"},
		{"!!double", "!double"},
		{"sozial media", "sozial media"},
		{"", ""},
		{"   ", ""},
		{"!", ""},
	}
	for _, c := range cases {
		if got := importer.NormalizeName(c.in); got != c.want {
			t.Errorf("NormalizeName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestClampCooldown(t *testing.T) {
	cases := []struct{ in, want float64 }{{-5, 0}, {0, 0}, {0.5, 0.5}, {30, 30}, {86400, 86400}, {100000, 86400}}
	for _, c := range cases {
		if got := importer.ClampCooldown(c.in); got != c.want {
			t.Errorf("ClampCooldown(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestStatsOf(t *testing.T) {
	m := &importer.Manifest{
		Commands: []importer.ManifestCommand{{Name: "a", Responses: []string{"x"}}, {Name: "b", Responses: []string{"y"}}},
		Timers:   []importer.ManifestTimer{{Message: "m", IntervalSeconds: 60}},
		Quotes:   []importer.ManifestQuote{{Text: "q1"}, {Text: "q2"}, {Text: "q3"}},
		Automod:  &importer.AutomodTerms{},
	}
	want := importer.Stats{Commands: 2, Timers: 1, Triggers: 0, Quotes: 3}
	if got := importer.StatsOf(m); got != want {
		t.Errorf("StatsOf = %+v, want %+v", got, want)
	}
	emptiness := []struct {
		stats importer.Stats
		want  bool
	}{{importer.StatsOf(m), false}, {importer.Stats{}, true}}
	for _, c := range emptiness {
		if got := importer.IsEmptyStats(c.stats); got != c.want {
			t.Errorf("IsEmptyStats(%+v) = %v, want %v", c.stats, got, c.want)
		}
	}
}

func TestFindCollisions(t *testing.T) {
	m := &importer.Manifest{Commands: []importer.ManifestCommand{
		{Name: "!lurk", Responses: []string{"x"}},
		{Name: "fresh", Aliases: []string{"!alt", "second"}, Responses: []string{"x"}},
		{Name: "alias hit", Aliases: []string{"!taken"}, Responses: []string{"x"}},
		{Name: "clean", Responses: []string{"x"}},
	}}
	withFetches := &importer.Manifest{
		Commands: []importer.ManifestCommand{{Name: "weather", Responses: []string{"{urlfetch:moobot_weather}"}}},
		Fetches: []importer.ManifestFetch{
			{Name: "moobot_weather", Source: importer.SourceMoobot},
			{Name: "se_fresh", URL: "https://x.example", Source: importer.SourceStreamElements},
		},
	}
	cases := []struct {
		name     string
		existing []string
		m        *importer.Manifest
		want     []importer.CollisionRef
	}{
		{"names and aliases collide case-insensitively", []string{"LURK", "!Second", "taken", "deaths"}, m, []importer.CollisionRef{
			{Kind: "command", Name: "lurk"},
			{Kind: "command", Name: "fresh"},
			{Kind: "command", Name: "alias hit"},
		}},
		{"empty manifest", []string{"x"}, &importer.Manifest{}, []importer.CollisionRef{}},
		{"no existing names", []string{}, m, []importer.CollisionRef{}},
		{"fetch slugs collide as fetch", []string{"MOOBOT_WEATHER", "chat"}, withFetches, []importer.CollisionRef{{Kind: "fetch", Name: "moobot_weather"}}},
	}
	for _, c := range cases {
		if got := importer.FindCollisions(c.existing, c.m); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestCanonicalizeResponse(t *testing.T) {
	cases := []struct {
		name  string
		input string
		lines []string
		codes []string
	}{
		{"single line passes through trimmed", "  hello world  ", []string{"hello world"}, nil},
		{"crlf folded", "one\r\ntwo\rthree\nfour", []string{"one", "two", "three", "four"}, nil},
		{"blank lines dropped silently", "\n\na\n\n\nb\n\n", []string{"a", "b"}, nil},
		{"empty input yields no lines and no diags", "", []string{}, nil},
		{"long line truncated", strings.Repeat("x", 600), []string{strings.Repeat("x", 500)}, []string{"command_response_truncated"}},
		{"truncation on a UTF-8 boundary", strings.Repeat("é", 251), []string{strings.Repeat("é", 250)}, []string{"command_response_truncated"}},
		{"six lines capped", "1\n2\n3\n4\n5\n6", []string{"1", "2", "3", "4", "5"}, []string{"command_response_line_dropped"}},
	}
	for _, c := range cases {
		lines, diags := importer.CanonicalizeResponse(c.input, 3)
		var codes []string
		for _, d := range diags {
			codes = append(codes, d.Code)
			if d.ItemIndex != 3 {
				t.Errorf("%s: item index %d, want 3", c.name, d.ItemIndex)
			}
		}
		if !reflect.DeepEqual(lines, c.lines) || !reflect.DeepEqual(codes, c.codes) {
			t.Errorf("%s: got lines %q codes %v, want %q %v", c.name, lines, codes, c.lines, c.codes)
		}
	}
}

func codesAndSeverities(diags []importer.Diagnostic) []string {
	out := make([]string, len(diags))
	for i, d := range diags {
		out[i] = fmt.Sprintf("%s/%s/%d", d.Code, d.Severity, d.ItemIndex)
	}
	return out
}

func manyCommands(n int) []importer.ManifestCommand {
	out := make([]importer.ManifestCommand, n)
	for i := range out {
		out[i] = importer.ManifestCommand{Name: fmt.Sprintf("c%d", i), Responses: []string{"x"}}
	}
	return out
}

func TestValidateManifest(t *testing.T) {
	cases := []struct {
		name string
		m    importer.Manifest
		want []string
	}{
		{"empty manifest carries the empty warn", importer.Manifest{}, []string{"manifest_empty/warn/-1"}},
		{"invalid command name, response, permission", importer.Manifest{
			Commands: []importer.ManifestCommand{{Name: "has space", Permission: "superuser"}},
		}, []string{
			"command_name_invalid/error/0",
			"command_response_invalid/error/0",
			"command_permission_unmapped/error/0",
		}},
		{"oversized cooldown warns", importer.Manifest{
			Commands: []importer.ManifestCommand{{Name: "ok", Responses: []string{"hi"}, CooldownSeconds: 900000}},
		}, []string{"command_cooldown_clamped/warn/0"}},
		{"sub-floor timer interval warns; blank message errors", importer.Manifest{Timers: []importer.ManifestTimer{
			{Message: "", IntervalSeconds: 5},
			{Message: "fine", IntervalSeconds: 10},
		}}, []string{
			"timer_message_empty/error/0",
			"timer_interval_clamped/warn/0",
			"timer_interval_clamped/warn/1",
		}},
		{"timer gate fields must be non-negative", importer.Manifest{Timers: []importer.ManifestTimer{
			{Message: "ok", IntervalSeconds: 600, MinChatLines: 5, ChatWindowMinutes: 5},
			{Message: "neg", IntervalSeconds: 600, MinChatLines: -1},
		}}, []string{"timer_gate_invalid/error/1"}},
		{"trigger needs both halves", importer.Manifest{
			Triggers: []importer.ManifestTrigger{{Phrase: "", Response: ""}},
		}, []string{"trigger_invalid/error/0"}},
		{"quote length cap and RFC 3339 dates", importer.Manifest{Quotes: []importer.ManifestQuote{
			{Text: strings.Repeat("x", 451)},
			{Text: "fine", CreatedAt: "not-a-date"},
			{Text: "fine", CreatedAt: "2026-01-31T12:00:00Z"},
		}}, []string{"quote_text_invalid/error/0", "quote_date_invalid/error/1"}},
		{"cap overflow flags exactly the overflow indexes", importer.Manifest{Commands: manyCommands(2002)}, []string{
			"command_too_many/error/2000",
			"command_too_many/error/2001",
		}},
	}
	for _, c := range cases {
		got := codesAndSeverities(importer.ValidateManifest(&c.m))
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestValidateManifestMessages(t *testing.T) {
	cases := []struct {
		name string
		m    importer.Manifest
		want string
	}{
		{"command name", importer.Manifest{Commands: []importer.ManifestCommand{{Name: "has space"}}}, `command name "has space": command name must be 1-64 printable ASCII characters without spaces`},
		{"per-user cooldown", importer.Manifest{Commands: []importer.ManifestCommand{{Name: "ok", Responses: []string{"hi"}, CooldownSeconds: 5, UserCooldownSeconds: 900000}}}, "per-user cooldown 900000s clamped to 86400s at commit"},
	}
	for _, c := range cases {
		diags := importer.ValidateManifest(&c.m)
		if len(diags) == 0 || diags[0].Message != c.want {
			t.Errorf("%s: got %+v, want first message %q", c.name, diags, c.want)
		}
	}
}

func TestFailedItems(t *testing.T) {
	failed := importer.NewFailedItems([]importer.Diagnostic{
		{Severity: importer.SeverityError, ItemIndex: 3, Code: "command_response_invalid"},
		{Severity: importer.SeverityWarn, ItemIndex: 1, Code: "timer_interval_clamped"},
		{Severity: importer.SeverityError, ItemIndex: -1, Code: "automod_terms_too_many"},
		{Severity: importer.SeverityError, ItemIndex: 2, Code: "quote_text_invalid"},
	})
	cases := []struct {
		collection string
		idx        int
		want       bool
	}{{"commands", 3, true}, {"commands", 1, false}, {"timers", 1, false}, {"quotes", 2, true}}
	for _, c := range cases {
		if got := failed.Has(c.collection, c.idx); got != c.want {
			t.Errorf("Has(%q, %d) = %v, want %v", c.collection, c.idx, got, c.want)
		}
	}
}

func TestFetchDefSlug(t *testing.T) {
	cases := []struct {
		source importer.FetchSlugSource
		name   string
		want   string
	}{
		{"se", "weather", "se_weather"},
		{"moobot", "my-cool cmd!", "moobot_my_cool_cmd"},
		{"nightbot", "  Weather  ", "nightbot_weather"},
	}
	for _, c := range cases {
		if got := importer.FetchDefSlug(c.source, c.name); got != c.want {
			t.Errorf("FetchDefSlug(%q, %q) = %q, want %q", c.source, c.name, got, c.want)
		}
	}
}

func TestFetchDefSlugLeavesRoomForSuffix(t *testing.T) {
	slug := importer.FetchDefSlug("nightbot", strings.Repeat("a", 64))
	if len(slug) > 32-5 {
		t.Errorf("slug %q longer than %d", slug, 32-5)
	}
	if name := slug + "_2000"; len(name) > importer.FetchNameMax {
		t.Errorf("%q is longer than %d", name, importer.FetchNameMax)
	}
	if strings.HasSuffix(importer.FetchDefSlug("se", strings.Repeat("b", 23)+"-tail"), "_") {
		t.Error("slug ends on an underscore")
	}
}
