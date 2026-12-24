// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"
)

type goldenCase struct {
	File     string                `json:"file"`
	Manifest codec.RawMessage      `json:"manifest"`
	Diags    []importer.Diagnostic `json:"diags"`
}

func normalized(t *testing.T, raw string) any {
	t.Helper()
	var v any
	if err := codec.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return v
}

func nonNilDiags(d []importer.Diagnostic) []importer.Diagnostic {
	if d == nil {
		return []importer.Diagnostic{}
	}
	return d
}

func TestGoldenReplay(t *testing.T) {
	var golden []goldenCase
	if err := codec.Unmarshal(readTestdata(t, "se-golden.json"), &golden); err != nil {
		t.Fatalf("golden: %v", err)
	}
	for _, want := range golden {
		t.Run(want.File, func(t *testing.T) {
			res := parseDoc(t, string(readTestdata(t, "se-envelope-"+want.File+".json")))
			gotManifest := normalized(t, toJSON(t, res.Manifest))
			if !reflect.DeepEqual(gotManifest, normalized(t, string(want.Manifest))) {
				t.Fatalf("manifest mismatch\n got: %s\nwant: %s", toJSON(t, gotManifest), want.Manifest)
			}
			if !reflect.DeepEqual(nonNilDiags(res.Diagnostics), nonNilDiags(want.Diags)) {
				t.Fatalf("diagnostics mismatch\n got: %s\nwant: %s", toJSON(t, res.Diagnostics), toJSON(t, want.Diags))
			}
		})
	}
}

func TestNonEnvelopesFail(t *testing.T) {
	for _, raw := range []string{`"string"`, `[1,2,3]`, `<xml/>`} {
		t.Run(raw, func(t *testing.T) {
			_, err := Parse([]byte(raw))
			if err == nil || !strings.Contains(err.Error(), "not a commands/timers envelope") {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestIfBranchWarning(t *testing.T) {
	cases := []struct {
		name         string
		reply        string
		wantResponse string
		wantMessage  string
	}{
		{
			name:         "if names the replacement",
			reply:        "$(if a==b then else)",
			wantResponse: "$(if a==b then else)",
			wantMessage:  "response uses $(if a==b then else), whose branch cannot be translated automatically; rewrite it using {if:cond:then:else} (see the variables guide)",
		},
		{
			name:        "other tokens keep the generic message",
			reply:       "$(weather)",
			wantMessage: "response uses $(weather), which has no equivalent; left as literal text",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := parseDoc(t, commandsDoc(t, map[string]any{"command": "a", "reply": tc.reply, "accessLevel": 0}))
			warns := diagsWithCode(res.Diagnostics, importer.CodeVariableUnmapped)
			if len(warns) != 1 || warns[0].Message != tc.wantMessage {
				t.Fatalf("warns = %#v", warns)
			}
			if tc.wantResponse != "" && !reflect.DeepEqual(res.Manifest.Commands[0].Responses, []string{tc.wantResponse}) {
				t.Fatalf("responses = %#v", res.Manifest.Commands[0].Responses)
			}
		})
	}
}

func TestAccessLevelMapping(t *testing.T) {
	type outcome struct {
		perm       catalog.Perm
		recognized bool
	}
	cases := []struct {
		level int
		want  outcome
	}{
		{100, outcome{catalog.PermEveryone, true}},
		{250, outcome{catalog.PermSub, true}},
		{300, outcome{catalog.PermEveryone, false}},
		{400, outcome{catalog.PermVIP, true}},
		{500, outcome{catalog.PermMod, true}},
		{1000, outcome{catalog.PermLeadMod, true}},
		{1500, outcome{catalog.PermBroadcaster, true}},
		{777, outcome{catalog.PermEveryone, false}},
		{0, outcome{catalog.PermEveryone, false}},
		{-5, outcome{catalog.PermEveryone, false}},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprint(tc.level), func(t *testing.T) {
			res := parseDoc(t, commandsDoc(t, map[string]any{"command": "x", "reply": "y", "accessLevel": tc.level}))
			got := outcome{
				perm:       res.Manifest.Commands[0].Permission,
				recognized: len(diagsWithCode(res.Diagnostics, importer.CodePermissionUnmapped)) == 0,
			}
			if got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestKeywordsBecomeTriggersOnlyForEveryoneCommands(t *testing.T) {
	modWarning := importer.WarnDiag(-1, "trigger_access_skipped",
		`command "shout" requires accessLevel 500 (Moderator); its keywords were skipped because trigger words answer everyone`)
	trigger := importer.ManifestTrigger{Phrase: "hype", Response: "/announce hi"}
	cases := []struct {
		name         string
		level        int
		keywords     []any
		wantPerm     catalog.Perm
		wantTriggers []importer.ManifestTrigger
		wantDiags    []importer.Diagnostic
	}{
		{"everyone keeps its keyword", 100, []any{"hype"}, catalog.PermEveryone, []importer.ManifestTrigger{trigger}, nil},
		{"moderator keywords share one warning", 500, []any{"hype", "wave"}, catalog.PermMod, nil, []importer.Diagnostic{modWarning}},
		{"moderator without keywords is silent", 500, []any{}, catalog.PermMod, nil, nil},
		{"moderator with a blank keyword is silent", 500, []any{" "}, catalog.PermMod, nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := parseDoc(t, commandsDoc(t, map[string]any{
				"command": "shout", "reply": "/announce hi", "accessLevel": tc.level, "keywords": tc.keywords,
			}))
			runChecks(t, []check{
				{"command permission", res.Manifest.Commands[0].Permission, tc.wantPerm},
				{"triggers", res.Manifest.Triggers, tc.wantTriggers},
				{"diagnostics", res.Diagnostics, tc.wantDiags},
			})
		})
	}
}

func TestAccessLevelLabelUsesStreamElementsVocabulary(t *testing.T) {
	res := parseDoc(t, `{"commands":[{"command":"x","reply":"y","accessLevel":300,"cooldown":{"global":0}}],"timers":[]}`)
	if !hasDiag(res.Diagnostics, "command_permission_unmapped", "Regular") {
		t.Fatalf("diagnostics = %#v", res.Diagnostics)
	}
}

func TestTimerMessageShapes(t *testing.T) {
	cases := []struct {
		name    string
		message any
		want    string
	}{
		{"plain string", "plain", "plain"},
		{"string array joins with newline", []any{"one", "two"}, "one\ntwo"},
		{"text object array joins with newline", []any{map[string]any{"text": "alpha"}, map[string]any{"text": "beta"}}, "alpha\nbeta"},
		{"null message becomes empty", nil, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := parseDoc(t, toJSON(t, map[string]any{"timers": []any{map[string]any{"name": "t", "message": tc.message}}}))
			got := ""
			if len(res.Manifest.Timers) > 0 {
				got = res.Manifest.Timers[0].Message
			}
			if got != tc.want {
				t.Fatalf("message = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUnparseableTimerEntries(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"numeric message skips the entry", `{"timers":[{"name":"t","message":42}]}`, "timer message must be a string or an array of strings/{text} objects"},
		{"bad array element names the shape rule", `{"timers":[{"name":"t","message":[42]}]}`, "timer message array elements must be strings or {text} objects"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := parseDoc(t, tc.raw)
			if len(res.Manifest.Timers) != 0 || len(res.Diagnostics) == 0 {
				t.Fatalf("timers = %#v, diagnostics = %#v", res.Manifest.Timers, res.Diagnostics)
			}
			if res.Diagnostics[0].Code != codeTimerUnparseable || !strings.Contains(res.Diagnostics[0].Message, tc.want) {
				t.Fatalf("diagnostic = %#v", res.Diagnostics[0])
			}
		})
	}
}

func TestCommandCooldownScopes(t *testing.T) {
	cases := []struct {
		name       string
		cooldown   map[string]any
		wantGlobal float64
		wantUser   float64
	}{
		{"shared and per-user", map[string]any{"global": 5, "user": 60}, 5, 60},
		{"per-user only", map[string]any{"global": 0, "user": 60}, 0, 60},
		{"shared only", map[string]any{"global": 5, "user": 0}, 5, 0},
		{"neither", map[string]any{"global": 0, "user": 0}, 0, 0},
		{"clamped to one day", map[string]any{"global": 90000, "user": 90000}, 86400, 86400},
		{"fractions pass through", map[string]any{"global": 0.5, "user": 19.8}, 0.5, 19.8},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := parseDoc(t, commandsDoc(t, map[string]any{
				"command": "lurk", "reply": "hi", "enabled": true, "accessLevel": 100, "cooldown": tc.cooldown,
			}))
			cmd := res.Manifest.Commands[0]
			got := [2]float64{cmd.CooldownSeconds, cmd.UserCooldownSeconds}
			if got != [2]float64{tc.wantGlobal, tc.wantUser} || len(res.Diagnostics) != 0 {
				t.Fatalf("cooldowns = %v, diagnostics = %#v", got, res.Diagnostics)
			}
		})
	}
}

func TestTimerGateAndWindows(t *testing.T) {
	online := func(interval int) map[string]any { return map[string]any{"enabled": true, "interval": interval} }
	offlineOff := map[string]any{"enabled": false, "interval": 30}
	cases := []struct {
		name       string
		timer      map[string]any
		wantTimer  importer.ManifestTimer
		wantDiags  []string
		wantInText string
	}{
		{
			name:      "chatLines becomes a five minute line gate",
			timer:     map[string]any{"chatLines": 7, "online": online(5)},
			wantTimer: importer.ManifestTimer{Message: "hi", IntervalSeconds: 300, OnlineOnly: new(true), MinChatLines: 7, ChatWindowMinutes: 5},
		},
		{
			name:      "zero chatLines adds no gate",
			timer:     map[string]any{"chatLines": 0, "online": online(5)},
			wantTimer: importer.ManifestTimer{Message: "hi", IntervalSeconds: 300, OnlineOnly: new(true)},
		},
		{
			name:      "missing chatLines adds no gate",
			timer:     map[string]any{"online": online(5)},
			wantTimer: importer.ManifestTimer{Message: "hi", IntervalSeconds: 300, OnlineOnly: new(true)},
		},
		{
			name:      "online only stays live only",
			timer:     map[string]any{"online": online(5), "offline": offlineOff},
			wantTimer: importer.ManifestTimer{Message: "hi", IntervalSeconds: 300, OnlineOnly: new(true)},
		},
		{
			name:      "same interval runs offline too without a warning",
			timer:     map[string]any{"online": online(5), "offline": online(5)},
			wantTimer: importer.ManifestTimer{Message: "hi", IntervalSeconds: 300, OnlineOnly: new(false)},
		},
		{
			name:      "different intervals keep the online interval and warn",
			timer:     map[string]any{"online": online(5), "offline": online(30)},
			wantTimer: importer.ManifestTimer{Message: "hi", IntervalSeconds: 300, OnlineOnly: new(false)},
			wantDiags: []string{"timer_offline_interval_dropped|warn|0"},
		},
		{
			name:       "offline only keeps the offline interval and warns about widening",
			timer:      map[string]any{"online": map[string]any{"enabled": false, "interval": 5}, "offline": online(15)},
			wantTimer:  importer.ManifestTimer{Message: "hi", IntervalSeconds: 900, OnlineOnly: new(false)},
			wantDiags:  []string{"timer_offline_only_widened|warn|0"},
			wantInText: "also post while live",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			timer := map[string]any{"name": "t", "message": "hi", "enabled": true}
			for k, v := range tc.timer {
				timer[k] = v
			}
			res := parseDoc(t, toJSON(t, map[string]any{"timers": []any{timer}}))
			var gotDiags []string
			for _, d := range res.Diagnostics {
				gotDiags = append(gotDiags, fmt.Sprintf("%s|%s|%d", d.Code, d.Severity, d.ItemIndex))
			}
			if !reflect.DeepEqual(res.Manifest.Timers, []importer.ManifestTimer{tc.wantTimer}) || !reflect.DeepEqual(gotDiags, tc.wantDiags) {
				t.Fatalf("timers = %#v, diagnostics = %v", res.Manifest.Timers, gotDiags)
			}
			if tc.wantInText != "" && !strings.Contains(res.Diagnostics[0].Message, tc.wantInText) {
				t.Fatalf("message = %q", res.Diagnostics[0].Message)
			}
		})
	}
}
