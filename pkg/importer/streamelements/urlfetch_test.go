// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"ItsBagelBot/pkg/importer"
)

var fetchNameShape = regexp.MustCompile(`^[a-z0-9_]+$`)

func urlfetchParse(t *testing.T, reply, extra string) importer.ParseResult {
	t.Helper()
	return parseDoc(t, fmt.Sprintf(
		`{"commands":[{"command":"weather","reply":%s,"accessLevel":100%s}],"timers":[]}`, toJSON(t, reply), extra))
}

func seFetch(name, url string, jsonPath ...string) importer.ManifestFetch {
	return importer.ManifestFetch{Name: name, URL: url, JSONPath: jsonPath, Source: importer.SourceStreamElements}
}

func TestUrlfetchMapping(t *testing.T) {
	cases := []struct {
		name     string
		reply    string
		response string
		fetches  []importer.ManifestFetch
	}{
		{
			name:     "inline URL extracted into a synthesized definition",
			reply:    "Temp: $(urlfetch https://api.example.com/v1)",
			response: "Temp: {urlfetch:se_weather}",
			fetches:  []importer.ManifestFetch{seFetch("se_weather", "https://api.example.com/v1")},
		},
		{
			name:     "json path second argument becomes segments",
			reply:    "$(urlfetch https://api.example.com data.current.temp_f)",
			response: "{urlfetch:se_weather}",
			fetches:  []importer.ManifestFetch{seFetch("se_weather", "https://api.example.com", "data", "current", "temp_f")},
		},
		{
			name:     "distinct slots get index suffixes from 2 on",
			reply:    "$(urlfetch https://a.example/x) and $(urlfetch https://b.example/y) and $(urlfetch https://c.example/z)",
			response: "{urlfetch:se_weather} and {urlfetch:se_weather_2} and {urlfetch:se_weather_3}",
			fetches: []importer.ManifestFetch{
				seFetch("se_weather", "https://a.example/x"),
				seFetch("se_weather_2", "https://b.example/y"),
				seFetch("se_weather_3", "https://c.example/z"),
			},
		},
		{
			name:     "identical argument sets within one command share one definition",
			reply:    "$(urlfetch https://q.example/r) said $(urlfetch https://q.example/r)",
			response: "{urlfetch:se_weather} said {urlfetch:se_weather}",
			fetches:  []importer.ManifestFetch{seFetch("se_weather", "https://q.example/r")},
		},
		{
			name:     "braced form maps identically",
			reply:    "${urlfetch https://b.example/z}",
			response: "{urlfetch:se_weather}",
			fetches:  []importer.ManifestFetch{seFetch("se_weather", "https://b.example/z")},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := urlfetchParse(t, tc.reply, "")
			runChecks(t, []check{
				{"response", res.Manifest.Commands[0].Responses[0], tc.response},
				{"fetches", res.Manifest.Fetches, tc.fetches},
			})
		})
	}
}

func TestUrlfetchDefinitionNamesAreAccepted(t *testing.T) {
	res := urlfetchParse(t, "$(urlfetch https://a.example/1) $(urlfetch https://a.example/2 data.temp)", `,"command":"my cool-cmd"`)
	if len(res.Manifest.Fetches) != 2 {
		t.Fatalf("fetches = %#v", res.Manifest.Fetches)
	}
	for _, f := range res.Manifest.Fetches {
		if len(f.Name) > importer.FetchNameMax || !fetchNameShape.MatchString(f.Name) {
			t.Errorf("name %q is not a valid fetch definition name", f.Name)
		}
	}
}

func TestUrlfetchUnusableURLsStayLiteral(t *testing.T) {
	res := urlfetchParse(t, "x $(urlfetch ftp://nope) y $(urlfetch) z", "")
	warns := diagsWithCode(res.Diagnostics, importer.CodeVariableUnmapped)
	if len(warns) != 2 {
		t.Fatalf("warns = %#v", warns)
	}
	runChecks(t, []check{
		{"no fetches", res.Manifest.Fetches == nil, true},
		{"response", res.Manifest.Commands[0].Responses[0], "x $(urlfetch ftp://nope) y $(urlfetch) z"},
		{"item indexes", []int{warns[0].ItemIndex, warns[1].ItemIndex}, []int{0, 0}},
		{"first message", strings.Contains(warns[0].Message, "$(urlfetch ftp://nope)"), true},
		{"second message", strings.Contains(warns[1].Message, "$(urlfetch)"), true},
	})
}

func TestUrlfetchTimersAndTriggersCarryNoSink(t *testing.T) {
	res := parseDoc(t, `{"commands":[{"command":"w","reply":"$(urlfetch https://ok.example/x)","keywords":["wtag"],"accessLevel":100}],`+
		`"timers":[{"name":"t","online":{"enabled":true,"interval":5},"message":"$(urlfetch https://ok.example/x)"}]}`)
	runChecks(t, []check{
		{"command response", res.Manifest.Commands[0].Responses[0], "{urlfetch:se_w}"},
		{"fetches", res.Manifest.Fetches, []importer.ManifestFetch{seFetch("se_w", "https://ok.example/x")}},
		{"trigger literal", strings.Contains(res.Manifest.Triggers[0].Response, "$(urlfetch https://ok.example/x)"), true},
		{"trigger warning", hasDiag(res.Diagnostics, codeTriggerVariableUnmapped, "urlfetch"), true},
		{"timer literal", strings.Contains(res.Manifest.Timers[0].Message, "$(urlfetch https://ok.example/x)"), true},
		{"timer warning", hasDiag(res.Diagnostics, "timer_variable_unmapped", "urlfetch"), true},
	})
}

func TestUrlfetchNameCollisionKeepsFirstDefinition(t *testing.T) {
	res := parseDoc(t, commandsDoc(t,
		map[string]any{"command": "clash", "reply": "$(urlfetch https://first.example/a)", "accessLevel": 100},
		map[string]any{"command": "!Clash", "reply": "$(urlfetch https://second.example/b)", "accessLevel": 100},
	))
	runChecks(t, []check{
		{"fetches", res.Manifest.Fetches, []importer.ManifestFetch{seFetch("se_clash", "https://first.example/a")}},
		{"second stays literal", strings.Contains(res.Manifest.Commands[1].Responses[0], "$(urlfetch"), true},
		{"collision warning", len(diagsWithCode(res.Diagnostics, "fetch_def_collision")), 1},
	})
}

func TestReimportIsIdempotent(t *testing.T) {
	raw := `{"commands":[{"command":"weather","reply":"$(urlfetch https://a.example/x) $(urlfetch https://b.example/y)","accessLevel":100}],"timers":[]}`
	first, second := parseDoc(t, raw), parseDoc(t, raw)
	if toJSON(t, first) != toJSON(t, second) {
		t.Fatalf("parses differ:\n%s\n%s", toJSON(t, first), toJSON(t, second))
	}
}

func TestUrlfetchSynthesisStopsAtCap(t *testing.T) {
	commands := make([]map[string]any, importer.MaxCommands+1)
	for i := range commands {
		commands[i] = map[string]any{"command": fmt.Sprintf("c%d", i), "reply": "$(urlfetch https://x.example/f)", "accessLevel": 100}
	}
	res := parseDoc(t, commandsDoc(t, commands...))
	last := res.Manifest.Commands[importer.MaxCommands]
	var lastWarns int
	for _, d := range diagsWithCode(res.Diagnostics, importer.CodeVariableUnmapped) {
		if d.ItemIndex == importer.MaxCommands {
			lastWarns++
		}
	}
	runChecks(t, []check{
		{"fetch count", len(res.Manifest.Fetches), importer.MaxCommands},
		{"excess stays literal", strings.Contains(last.Responses[0], "$(urlfetch"), true},
		{"excess warns once", lastWarns, 1},
	})
}
