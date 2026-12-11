// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package fossabot

import (
	"ItsBagelBot/pkg/importer"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestReferenceLimits(t *testing.T) {
	cases := []struct {
		name string
		rows []doc
		want string
	}{
		{
			"amplified reference output is refused before canonicalization can truncate it",
			[]doc{fbRow(doc{"name": "a", "response": strings.Repeat("$(references b)", 100)}), fbRow(doc{"name": "b", "response": strings.Repeat("x", 1024)})},
			"64 Ki-character intermediate response limit",
		},
		{
			"the import work budget is shared across otherwise bounded commands",
			sharedBudgetRows(),
			"import translation work limit",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(bytesOf(t, feed(tc.rows...)))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want %q", err, tc.want)
			}
		})
	}
}

func sharedBudgetRows() []doc {
	rows := make([]doc, 0, 1001)
	for i := range 1000 {
		rows = append(rows, fbRow(doc{"name": fmt.Sprintf("a%04d", i), "response": "$(references target)"}))
	}
	return append(rows, fbRow(doc{"name": "target", "response": strings.Repeat(" ", 60000)}))
}

func TestTranslationBudgets(t *testing.T) {
	probe := strings.Repeat("$(references branch)", 100)
	cases := []struct {
		name string
		rows []doc
		want string
	}{
		{"a large raw response is refused", []doc{fbRow(doc{"name": "probe", "response": strings.Repeat("x", 65537)})}, "intermediate response limit"},
		{
			"a large reference target is refused",
			[]doc{fbRow(doc{"name": "probe", "response": "$(references x)"}), fbRow(doc{"name": "x", "response": strings.Repeat("x", 65537)})},
			"intermediate response limit",
		},
		{
			"empty-output reference fanout cannot bypass the token visit budget",
			[]doc{
				fbRow(doc{"name": "probe", "response": probe}),
				fbRow(doc{"name": "branch", "response": strings.Repeat("$(references empty)", 100)}),
				fbRow(doc{"name": "empty", "response": ""}),
			},
			"token visit limit",
		},
		{
			"repeated scanning of references that collapse to empty has bounded work",
			[]doc{
				fbRow(doc{"name": "probe", "response": probe}),
				fbRow(doc{"name": "branch", "response": "$(references " + strings.Repeat(" ", 60000) + "empty)"}),
				fbRow(doc{"name": "empty", "response": ""}),
			},
			"per-response translation work limit",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(bytesOf(t, feed(tc.rows...)))
			var want exportError
			if !errors.As(err, &want) || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want exportError containing %q", err, tc.want)
			}
		})
	}
}

func TestOrdinaryMaximumCollection(t *testing.T) {
	response := strings.Repeat("x", 480) + " $(user)"
	rows := make([]doc, 0, 2000)
	for i := range 2000 {
		rows = append(rows, fbRow(doc{"name": fmt.Sprintf("c%d", i), "response": response}))
	}
	res := mustParse(t, feed(rows...))
	want := strings.Repeat("x", 480) + " {user}"
	if len(res.Manifest.Commands) != 2000 || len(res.Diagnostics) != 0 {
		t.Fatalf("commands=%d diagnostics=%d", len(res.Manifest.Commands), len(res.Diagnostics))
	}
	for _, c := range res.Manifest.Commands {
		if c.Responses[0] != want {
			t.Fatalf("response of %q = %q", c.Name, c.Responses[0])
		}
	}
}

func TestReferences(t *testing.T) {
	cases := []struct {
		name      string
		rows      []doc
		names     []string
		responses [][]string
		codes     []string
	}{
		{
			"a reference is replaced by the referenced response and then translated",
			[]doc{fbRow(doc{"name": "playlist", "response": "$(references music)"}), fbRow(doc{"name": "music", "response": "Spotify for $(user)"})},
			[]string{"music", "playlist"},
			[][]string{{"Spotify for {user}"}, {"Spotify for {user}"}},
			nil,
		},
		{
			"an alias resolves a reference too, case-insensitively",
			[]doc{fbRow(doc{"name": "sensitivity", "response": "$(references SENS)"}), fbRow(doc{"name": "settings", "aliases": []string{"sens"}, "response": "DPI 1200"})},
			[]string{"sensitivity", "settings"},
			[][]string{{"DPI 1200"}, {"DPI 1200"}},
			nil,
		},
		{
			"a reference to something not in the feed stays literal and warns",
			[]doc{fbRow(doc{"response": "$(references nowhere)"})},
			[]string{"hello"},
			[][]string{{"$(references nowhere)"}},
			[]string{unmapped},
		},
		{
			"a reference cycle terminates instead of hanging",
			[]doc{fbRow(doc{"name": "ping", "response": "p $(references pong)"}), fbRow(doc{"name": "pong", "response": "q $(references ping)"})},
			[]string{"ping", "pong"},
			nil,
			[]string{unmapped, unmapped},
		},
		{
			"a three-level chain preserves repeated aliases and caller-specific fetch definitions",
			chainRows(),
			[]string{"a", "b", "c", "d"},
			[][]string{{"{urlfetch:fossabot_a} {user} {urlfetch:fossabot_a} {user}"}},
			[]string{"fetch_def_created", "fetch_def_created", "fetch_def_created", "fetch_def_created"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := mustParse(t, feed(tc.rows...))
			if got := namesOf(res); !slices.Equal(got, tc.names) {
				t.Errorf("names = %v, want %v", got, tc.names)
			}
			got := responsesOf(res)
			if tc.responses != nil && !reflect.DeepEqual(got[:len(tc.responses)], tc.responses) {
				t.Errorf("responses = %q, want %q", got, tc.responses)
			}
			wantCodes(t, res.Diagnostics, tc.codes)
		})
	}
}

func chainRows() []doc {
	return []doc{
		fbRow(doc{"name": "a", "response": "$(references ALIAS) $(references alias)"}),
		fbRow(doc{"name": "b", "aliases": []string{"alias"}, "response": "$(references c)"}),
		fbRow(doc{"name": "c", "response": "$(references d)"}),
		fbRow(doc{"name": "d", "response": "$(customapi https://example.com) $(user)"}),
	}
}

func TestChainFetchDefinitions(t *testing.T) {
	res := mustParse(t, feed(chainRows()...))
	var names []string
	for _, f := range res.Manifest.Fetches {
		names = append(names, f.Name)
	}
	if !slices.Equal(names, []string{"fossabot_a", "fossabot_b", "fossabot_c", "fossabot_d"}) {
		t.Errorf("fetch names = %v", names)
	}
}

func TestURLFetchSynthesis(t *testing.T) {
	cases := []struct {
		name      string
		command   string
		response  string
		fetches   []importer.ManifestFetch
		responses []string
		codes     []string
	}{
		{
			"customapi with a URL becomes a definition with a legal slug",
			"weather",
			"now: $(customapi https://api.example.com/w)",
			[]importer.ManifestFetch{{Name: "fossabot_weather", URL: "https://api.example.com/w", Source: importer.SourceFossabot}},
			[]string{"now: {urlfetch:fossabot_weather}"},
			[]string{"fetch_def_created"},
		},
		{
			"two URLs in one command take slot suffixes, the same URL shares one",
			"x",
			"$(customapi https://a.example/1) $(customapi https://a.example/2) $(customapi https://a.example/1)",
			[]importer.ManifestFetch{
				{Name: "fossabot_x", URL: "https://a.example/1", Source: importer.SourceFossabot},
				{Name: "fossabot_x_2", URL: "https://a.example/2", Source: importer.SourceFossabot},
			},
			[]string{"{urlfetch:fossabot_x} {urlfetch:fossabot_x_2} {urlfetch:fossabot_x}"},
			[]string{"fetch_def_created", "fetch_def_created"},
		},
		{
			"a bare customapi carries no URL, so it stays literal and warns",
			"hello",
			"Current song: $(customapi)",
			nil,
			[]string{"Current song: $(customapi)"},
			[]string{unmapped},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := mustParse(t, feed(fbRow(doc{"name": tc.command, "response": tc.response})))
			if !reflect.DeepEqual(res.Manifest.Fetches, tc.fetches) {
				t.Errorf("fetches = %+v, want %+v", res.Manifest.Fetches, tc.fetches)
			}
			if got := res.Manifest.Commands[0].Responses; !slices.Equal(got, tc.responses) {
				t.Errorf("responses = %q, want %q", got, tc.responses)
			}
			if got := errorCodes(importer.ValidateManifest(&res.Manifest)); len(got) != 0 {
				t.Errorf("validation errors = %v", got)
			}
			wantCodes(t, res.Diagnostics, tc.codes)
		})
	}
}
