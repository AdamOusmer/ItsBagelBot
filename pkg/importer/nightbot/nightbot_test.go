// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package nightbot

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"
)

type doc = map[string]any

func bytesOf(t *testing.T, v any) []byte {
	t.Helper()
	b, err := codec.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func codesOf(diags []importer.Diagnostic) []string {
	codes := []string{}
	for _, d := range diags {
		codes = append(codes, d.Code)
	}
	return codes
}

func cmdRow(over doc) doc {
	row := doc{
		"_id":       "abc",
		"name":      "!hello",
		"message":   "Hi $(user)!",
		"coolDown":  30,
		"count":     0,
		"userLevel": "everyone",
	}
	for k, v := range over {
		row[k] = v
	}
	return row
}

func mustParse(t *testing.T, v any) importer.ParseResult {
	t.Helper()
	res, err := Parse(bytesOf(t, v))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return res
}

func errorCodes(diags []importer.Diagnostic) []string {
	codes := []string{}
	for _, d := range diags {
		if d.Severity == importer.SeverityError {
			codes = append(codes, d.Code)
		}
	}
	return codes
}

func wantCodes(t *testing.T, diags []importer.Diagnostic, want []string) {
	t.Helper()
	if got := codesOf(diags); !slices.Equal(got, want) {
		t.Errorf("codes = %v, want %v", got, want)
	}
}

func TestParseAcceptsExportShapes(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want bool
	}{
		{"accepts a saved /1/commands response", bytesOf(t, doc{"_total": 1, "commands": []any{cmdRow(nil)}}), true},
		{"accepts a bare array of command rows", bytesOf(t, []any{cmdRow(nil)}), true},
		{"accepts a spam-protection save-out on its own", bytesOf(t, doc{"spam_protection": []any{doc{"type": "blacklist", "blacklist": []string{"badword"}}}}), true},
		{"rejects text that is not JSON", []byte("not json"), false},
		{"rejects an object with nothing recognizable", bytesOf(t, doc{"hello": "world"}), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Parse(tc.data); (err == nil) != tc.want {
				t.Errorf("Parse err = %v, want accepted = %v", err, tc.want)
			}
		})
	}
}

func TestEnvelopeShapes(t *testing.T) {
	t.Run("bundle of raw API responses carries both collections", func(t *testing.T) {
		res := mustParse(t, doc{
			"commands": doc{"_total": 1, "commands": []any{cmdRow(nil)}},
			"timers":   doc{"_total": 1, "timers": []any{doc{"name": "promo", "message": "follow me", "interval": 10}}},
		})
		if len(res.Manifest.Commands) != 1 || len(res.Manifest.Timers) != 1 {
			t.Errorf("commands=%d timers=%d, want 1 and 1", len(res.Manifest.Commands), len(res.Manifest.Timers))
		}
	})

	for _, data := range [][]byte{bytesOf(t, doc{"hello": "world"}), []byte("{")} {
		t.Run("a file with nothing recognizable throws "+string(data), func(t *testing.T) {
			_, err := Parse(data)
			var want exportError
			if !errors.As(err, &want) {
				t.Errorf("err = %v, want exportError", err)
			}
		})
	}
}

func TestCommandTranslation(t *testing.T) {
	res := mustParse(t, doc{"commands": []any{cmdRow(doc{"name": "!HELLO", "message": "Hi $(touser), welcome to $(channel), $(query)", "coolDown": 45})}})
	want := importer.ManifestCommand{
		Name:            "hello",
		Responses:       []string{"Hi {touser}, welcome to {channel}, {args}"},
		SourceResponses: []string{"Hi $(touser), welcome to $(channel), $(query)"},
		Permission:      catalog.PermEveryone,
		CooldownSeconds: 45,
	}
	if !reflect.DeepEqual(res.Manifest.Commands, []importer.ManifestCommand{want}) {
		t.Errorf("commands = %+v, want %+v", res.Manifest.Commands, want)
	}
	if len(res.Diagnostics) != 0 {
		t.Errorf("diagnostics = %+v, want none", res.Diagnostics)
	}
}

func TestUserLevels(t *testing.T) {
	levels := []string{"everyone", "subscriber", "twitch_vip", "moderator", "owner"}
	want := []catalog.Perm{catalog.PermEveryone, catalog.PermSub, catalog.PermVIP, catalog.PermMod, catalog.PermBroadcaster}
	var rows []any
	for i, level := range levels {
		rows = append(rows, cmdRow(doc{"name": fmt.Sprintf("!c%d", i), "userLevel": level, "message": "hi"}))
	}
	var got []catalog.Perm
	for _, c := range mustParse(t, doc{"commands": rows}).Manifest.Commands {
		got = append(got, c.Permission)
	}
	if !slices.Equal(got, want) {
		t.Errorf("permissions = %v, want %v", got, want)
	}
}

func TestLevelWidening(t *testing.T) {
	cases := []struct {
		name     string
		level    string
		wantCode string
		warnings int
	}{
		{"regular widens to everyone with a note", "regular", codeCommandRegularWidened, 1},
		{"an unknown user level widens with permission_unmapped", "founder", importer.CodePermissionUnmapped, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := mustParse(t, doc{"commands": []any{cmdRow(doc{"userLevel": tc.level, "message": "hi"})}})
			cmd := res.Manifest.Commands[0]
			if cmd.Permission != catalog.PermEveryone || len(cmd.Warnings) != tc.warnings {
				t.Errorf("permission=%q warnings=%d", cmd.Permission, len(cmd.Warnings))
			}
			wantCodes(t, res.Diagnostics, []string{tc.wantCode})
		})
	}
}

func TestSkippedAndEmptyRows(t *testing.T) {
	t.Run("a row without name/message is skipped, not fatal", func(t *testing.T) {
		res := mustParse(t, doc{"commands": []any{doc{"_id": "x"}, cmdRow(doc{"name": "   "}), cmdRow(nil)}})
		if len(res.Manifest.Commands) != 1 {
			t.Errorf("commands = %d, want 1", len(res.Manifest.Commands))
		}
		wantCodes(t, res.Diagnostics, []string{codeCommandUnparseable, codeCommandNameInvalid})
	})

	t.Run("an empty response errors so commit skips it", func(t *testing.T) {
		res := mustParse(t, doc{"commands": []any{cmdRow(doc{"message": "   "})}})
		if got := errorCodes(res.Diagnostics); !slices.Equal(got, []string{importer.CodeResponseInvalid}) {
			t.Errorf("error codes = %v", got)
		}
	})
}

func TestMessageVariables(t *testing.T) {
	unmapped := importer.CodeVariableUnmapped
	twitch := func(field string) string { return `$(twitch $(channel) "{{` + field + `}}")` }
	cases := []struct {
		name      string
		messages  []string
		responses [][]string
		codes     []string
	}{
		{"unmappable variables stay literal and are reported once each", []string{"$(eval 1+1) $(eval 1+1) $(twitch x) $(31)"}, [][]string{{"$(eval 1+1) $(eval 1+1) $(twitch x) $(31)"}}, []string{unmapped, unmapped, unmapped}},
		{"$(count) translates to bare {count}, the per-command run count", []string{"hugged $(count) times"}, [][]string{{"hugged {count} times"}}, nil},
		{"$(querystring) translates to {querystring}, not to {args}", []string{"https://x.test/?q=$(querystring)"}, [][]string{{"https://x.test/?q={querystring}"}}, nil},
		{"word numbers map onto the positional tokens", []string{"$(1) hugs $(2), $(30) last"}, [][]string{{"{1} hugs {2}, {30} last"}}, nil},
		{"a word number past the cap stays literal rather than becoming a dead span", []string{"$(31) $(0) $(1x)"}, [][]string{{"$(31) $(0) $(1x)"}}, []string{unmapped, unmapped, unmapped}},
		{"$(time tz) passes the timezone payload through", []string{"it is $(time America/New_York) there"}, [][]string{{"it is {time:America/New_York} there"}}, nil},
		{"$(countdown d)/$(countup d) normalize a parseable date", []string{"left: $(countdown Dec 25 2026 12:00:00 AM EST)", "since: $(countup 2026-01-01)"}, [][]string{{"left: {countdown:2026-12-25T05:00:00.000Z}"}, {"since: {countup:2026-01-01}"}}, nil},
		{"$(countdown d) warns on an unparsable or time-only date", []string{"$(countdown whenever)", "$(countdown 5:00:00 PM EST)"}, [][]string{{"$(countdown whenever)"}, {"$(countdown 5:00:00 PM EST)"}}, []string{unmapped, unmapped}},
		{"$(twitch $(channel) {{title}}) maps the single field, own channel", []string{"now: " + twitch("title")}, [][]string{{"now: {title}"}}, nil},
		{
			"$(twitch $(channel) game/uptimeLength/viewers/followers/subscriberCount)",
			[]string{twitch("game"), twitch("uptimeLength"), twitch("viewers"), twitch("followers"), twitch("subscriberCount")},
			[][]string{{"{game}"}, {"{uptime}"}, {"{channel.viewers}"}, {"{followers}"}, {"{subs}"}},
			nil,
		},
		{
			"$(twitch bob {{title}}) names another channel",
			[]string{`$(twitch bob "{{title}}")`, `$(twitch bob "{{game}}")`, `$(twitch bob "{{uptimeLength}}")`},
			[][]string{{"{title:bob}"}, {"{game:bob}"}, {"{uptime:bob}"}},
			nil,
		},
		{"$(twitch bob {{viewers}}) has no other-channel form and stays unmapped", []string{`$(twitch bob "{{viewers}}")`}, [][]string{{"{{viewers}}"}}, []string{unmapped}},
		{"a mixed format string keeps its text, maps what it can, warns on the rest", []string{`$(twitch $(channel) "{{displayName}} is playing {{game}}")`}, [][]string{{"{{displayName}} is playing {game}"}}, []string{unmapped}},
		{"stray braces around a mapped field refuse the whole call rather than mint a broken span", []string{`$(twitch $(channel) "{oops {{game}}")`}, [][]string{{`$(twitch {channel} "{oops {{game}}")`}}, []string{unmapped}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var rows []any
			for i, message := range tc.messages {
				rows = append(rows, cmdRow(doc{"name": fmt.Sprintf("!c%d", i), "message": message}))
			}
			res := mustParse(t, doc{"commands": rows})
			var got [][]string
			for _, c := range res.Manifest.Commands {
				got = append(got, c.Responses)
			}
			if !reflect.DeepEqual(got, tc.responses) {
				t.Errorf("responses = %q, want %q", got, tc.responses)
			}
			wantCodes(t, res.Diagnostics, tc.codes)
		})
	}
}

func TestURLFetchSynthesis(t *testing.T) {
	t.Run("urlfetch and customapi become definitions with legal slugs", func(t *testing.T) {
		res := mustParse(t, doc{"commands": []any{cmdRow(doc{
			"name":    "!weather",
			"message": "$(urlfetch https://api.example.com/w) / $(customapi https://api.example.com/x)",
		})}})
		wantFetches := []importer.ManifestFetch{
			{Name: "nightbot_weather", URL: "https://api.example.com/w", Source: importer.SourceNightbot},
			{Name: "nightbot_weather_2", URL: "https://api.example.com/x", Source: importer.SourceNightbot},
		}
		if !reflect.DeepEqual(res.Manifest.Fetches, wantFetches) {
			t.Errorf("fetches = %+v", res.Manifest.Fetches)
		}
		if got := res.Manifest.Commands[0].Responses; !slices.Equal(got, []string{"{urlfetch:nightbot_weather} / {urlfetch:nightbot_weather_2}"}) {
			t.Errorf("responses = %q", got)
		}
		if got := errorCodes(importer.ValidateManifest(&res.Manifest)); len(got) != 0 {
			t.Errorf("validation errors = %v", got)
		}
		wantCodes(t, res.Diagnostics, []string{"fetch_def_created", "fetch_def_created"})
	})

	cases := []struct {
		name      string
		message   string
		fetches   []importer.ManifestFetch
		responses []string
		codes     []string
	}{
		{
			"the same URL twice in one command shares its definition",
			"$(urlfetch https://a.example/1) $(urlfetch https://a.example/1)",
			[]importer.ManifestFetch{{Name: "nightbot_x", URL: "https://a.example/1", Source: importer.SourceNightbot}},
			[]string{"{urlfetch:nightbot_x} {urlfetch:nightbot_x}"},
			[]string{"fetch_def_created"},
		},
		{
			"json mode maps but flags the missing path",
			"$(urlfetch json https://a.example/j)",
			[]importer.ManifestFetch{{Name: "nightbot_x", URL: "https://a.example/j", Source: importer.SourceNightbot}},
			[]string{"{urlfetch:nightbot_x}"},
			[]string{"fetch_def_created", importer.CodeVariableUnmapped},
		},
		{
			"a URL built out of another variable is never baked into a definition",
			"$(urlfetch https://a.example/?q=$(query))",
			nil,
			[]string{"$(urlfetch https://a.example/?q={args})"},
			[]string{importer.CodeVariableUnmapped},
		},
		{
			"a non-https URL is refused rather than synthesized dead",
			"$(urlfetch ftp://a.example/x)",
			nil,
			[]string{"$(urlfetch ftp://a.example/x)"},
			[]string{importer.CodeVariableUnmapped},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := mustParse(t, doc{"commands": []any{cmdRow(doc{"name": "!x", "message": tc.message})}})
			if !reflect.DeepEqual(res.Manifest.Fetches, tc.fetches) {
				t.Errorf("fetches = %+v, want %+v", res.Manifest.Fetches, tc.fetches)
			}
			if got := res.Manifest.Commands[0].Responses; !slices.Equal(got, tc.responses) {
				t.Errorf("responses = %q, want %q", got, tc.responses)
			}
			wantCodes(t, res.Diagnostics, tc.codes)
		})
	}
}

func TestTimers(t *testing.T) {
	online := new(true)
	cases := []struct {
		name   string
		timers []any
		want   []importer.ManifestTimer
		codes  []string
	}{
		{
			"minutes become seconds and the timer stays live-only",
			[]any{doc{"name": "promo", "message": "follow $(channel)", "interval": 15, "lines": 0}},
			[]importer.ManifestTimer{{Message: "follow {channel}", IntervalSeconds: 900, OnlineOnly: online}},
			nil,
		},
		{
			"lines becomes a 5 minute chat gate",
			[]any{doc{"name": "promo", "message": "hi", "interval": 5, "lines": 20}},
			[]importer.ManifestTimer{{Message: "hi", IntervalSeconds: 300, OnlineOnly: online, MinChatLines: 20, ChatWindowMinutes: 5}},
			nil,
		},
		{
			"a missing or non-positive lines value adds no gate",
			[]any{doc{"name": "a", "message": "hi", "interval": 5}, doc{"name": "b", "message": "hi", "interval": 5, "lines": -3}},
			[]importer.ManifestTimer{{Message: "hi", IntervalSeconds: 300, OnlineOnly: online}, {Message: "hi", IntervalSeconds: 300, OnlineOnly: online}},
			nil,
		},
		{
			"a disabled timer is skipped",
			[]any{doc{"name": "off", "message": "hi", "interval": 5, "enabled": false}},
			nil,
			[]string{codeTimerDisabledSkipped},
		},
		{
			"timer variables translate but never synthesize a definition",
			[]any{doc{"name": "t", "message": "$(urlfetch https://a.example/t)", "interval": 5}},
			[]importer.ManifestTimer{{Message: "$(urlfetch https://a.example/t)", IntervalSeconds: 300, OnlineOnly: online}},
			[]string{codeTimerVariableUnmapped},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := mustParse(t, doc{"timers": tc.timers})
			if !reflect.DeepEqual(res.Manifest.Timers, tc.want) {
				t.Errorf("timers = %+v, want %+v", res.Manifest.Timers, tc.want)
			}
			if res.Manifest.Fetches != nil {
				t.Errorf("fetches = %+v, want none", res.Manifest.Fetches)
			}
			wantCodes(t, res.Diagnostics, tc.codes)
		})
	}
}

func TestSpamProtection(t *testing.T) {
	cases := []struct {
		name string
		spam []any
	}{
		{"live-API filter shape: newline-delimited blacklist string under _type", []any{
			doc{"_type": "links", "enabled": true},
			doc{"_type": "blacklist", "enabled": true, "blacklist": "badword\nBadWord\n~/spam.*/\n  "},
		}},
		{"blacklist terms become automod block terms, regex entries skipped", []any{
			doc{"type": "links", "enabled": true},
			doc{"type": "blacklist", "blacklist": []string{"badword", "BadWord", "~/spam.*/", "  "}},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := mustParse(t, doc{"spam_protection": tc.spam})
			want := &importer.AutomodTerms{Block: []string{"badword"}}
			if !reflect.DeepEqual(res.Manifest.Automod, want) {
				t.Errorf("automod = %+v, want %+v", res.Manifest.Automod, want)
			}
			wantCodes(t, res.Diagnostics, []string{codeAutomodRegexSkipped})
		})
	}
}

type recorded struct {
	path          string
	authorization string
	accept        string
}

type testServer struct {
	mu       sync.Mutex
	requests []recorded
}

func (s *testServer) all() []recorded {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.requests)
}

func (s *testServer) paths() []string {
	var paths []string
	for _, r := range s.all() {
		paths = append(paths, r.path)
	}
	return paths
}

func serve(t *testing.T, handler http.HandlerFunc) *testServer {
	t.Helper()
	rec := &testServer{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.mu.Lock()
		rec.requests = append(rec.requests, recorded{r.URL.Path, r.Header.Get("Authorization"), r.Header.Get("Accept")})
		rec.mu.Unlock()
		handler(w, r)
	}))
	previous := apiBase
	apiBase = srv.URL
	t.Cleanup(func() {
		apiBase = previous
		srv.Close()
	})
	return rec
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = codec.NewEncoder(w).Encode(v)
}

const testToken = "nb-test-access-token"

func nightbotAPI(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/1/commands":
		writeJSON(w, doc{"_total": 1, "status": 200, "commands": []any{cmdRow(nil)}})
	case "/1/timers":
		writeJSON(w, doc{"_total": 1, "status": 200, "timers": []any{doc{"_id": "t1", "name": "plug", "message": "follow me", "interval": "*/15 * * * *", "enabled": true}}})
	case "/1/spam_protection":
		writeJSON(w, doc{"status": 200, "filters": []any{doc{"_type": "blacklist", "enabled": true, "blacklist": "badword\nother"}}})
	default:
		http.NotFound(w, r)
	}
}

func spamProtectionFails(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/1/spam_protection":
		http.Error(w, "boom", http.StatusInternalServerError)
	case "/1/commands":
		writeJSON(w, doc{"_total": 1, "status": 200, "commands": []any{cmdRow(nil)}})
	default:
		writeJSON(w, doc{"_total": 0, "status": 200, "timers": []any{}})
	}
}

func unauthorized(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"status":401,"message":"invalid token"}`))
}

func notJSON(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("not json"))
}

func isNightbotRequest(r recorded) bool {
	if r.authorization != "Bearer "+testToken {
		return false
	}
	return strings.Contains(r.accept, "application/json")
}

func TestFetchStaplesThreeBearerCalls(t *testing.T) {
	rec := serve(t, nightbotAPI)
	data, err := Fetch(context.Background(), testToken)
	if err != nil {
		t.Fatal(err)
	}
	if got := rec.paths(); !slices.Equal(got, []string{"/1/commands", "/1/timers", "/1/spam_protection"}) {
		t.Errorf("paths = %v", got)
	}
	for _, r := range rec.all() {
		if !isNightbotRequest(r) {
			t.Errorf("request = %+v", r)
		}
	}
	checkStapledManifest(t, data)
}

func checkStapledManifest(t *testing.T, data []byte) {
	t.Helper()
	res, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Manifest.Commands) != 1 || len(res.Manifest.Timers) != 1 {
		t.Errorf("commands=%d timers=%d", len(res.Manifest.Commands), len(res.Manifest.Timers))
	}
	if want := (&importer.AutomodTerms{Block: []string{"badword", "other"}}); !reflect.DeepEqual(res.Manifest.Automod, want) {
		t.Errorf("automod = %+v", res.Manifest.Automod)
	}
}

func TestFetchRefusesBadTokensBeforeTransport(t *testing.T) {
	rec := serve(t, func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, doc{}) })
	for token, want := range map[string]string{"   ": "access token is required", "has spaces inside": "malformed"} {
		_, err := Fetch(context.Background(), token)
		requireErrorContains(t, err, want)
	}
	if got := rec.paths(); len(got) != 0 {
		t.Errorf("requests = %v, want none", got)
	}
}

func requireErrorContains(t *testing.T, err error, fragments ...string) {
	t.Helper()
	for _, want := range fragments {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want %q", err, want)
		}
	}
}

func TestFetchFailureMessages(t *testing.T) {
	cases := []struct {
		name    string
		handler http.HandlerFunc
		want    []string
	}{
		{"401 carries endpoint, status and reconnect remediation", unauthorized, []string{"/1/commands returned 401", "reconnect your Nightbot account"}},
		{"malformed upstream JSON fails descriptively", notJSON, []string{"/1/commands", "decoding response"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			serve(t, tc.handler)
			_, err := Fetch(context.Background(), testToken)
			requireErrorContains(t, err, tc.want...)
		})
	}
}

func hasEmptySpamArray(data []byte) bool {
	var env struct {
		SpamProtection []any `json:"spam_protection"`
	}
	if codec.Unmarshal(data, &env) != nil {
		return false
	}
	return env.SpamProtection != nil && len(env.SpamProtection) == 0
}

func TestFetchSpamProtectionFailureDegradesToNoBlacklist(t *testing.T) {
	serve(t, spamProtectionFails)
	data, err := Fetch(context.Background(), testToken)
	if err != nil {
		t.Fatal(err)
	}
	if !hasEmptySpamArray(data) {
		t.Errorf("spam_protection is not an empty array in %s", data)
	}
	if res, err := Parse(data); err != nil || len(res.Manifest.Commands) != 1 {
		t.Errorf("parse err = %v", err)
	}
}

func TestGolden(t *testing.T) {
	envelope := doc{
		"commands": []any{
			cmdRow(doc{"name": "!hello", "message": "Hi $(touser), welcome to $(channel), $(query)", "coolDown": 45}),
			cmdRow(doc{"name": "!hug", "message": "$(1) hugs $(2), $(30) last", "userLevel": "subscriber"}),
			cmdRow(doc{"name": "!count", "message": "hugged $(count) times"}),
			cmdRow(doc{"name": "!weather", "message": "$(urlfetch https://api.example.com/w) / $(customapi https://api.example.com/x)"}),
			cmdRow(doc{"name": "!unmapped", "message": "$(eval 1+1) $(twitch x)"}),
		},
		"timers": []any{doc{"name": "promo", "message": "follow $(channel)", "interval": 15, "lines": 0}},
	}
	res := mustParse(t, envelope)

	raw, err := os.ReadFile("../testdata/nightbot-golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Manifest    any `json:"manifest"`
		Diagnostics any `json:"diagnostics"`
	}
	if err := codec.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	got := struct {
		Manifest    any `json:"manifest"`
		Diagnostics any `json:"diagnostics"`
	}{res.Manifest, res.Diagnostics}
	var round struct {
		Manifest    any `json:"manifest"`
		Diagnostics any `json:"diagnostics"`
	}
	if err := codec.Unmarshal(bytesOf(t, got), &round); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(round, golden) {
		t.Errorf("golden mismatch\n got: %s\nwant: %s", bytesOf(t, round), bytesOf(t, golden))
	}
}
