// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package slcb

import (
	"context"
	"database/sql"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	sqlite3 "github.com/mattn/go-sqlite3"

	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"
)

type cmdRow struct {
	name     string
	response string
	perm     string
	cooldown int
	enabled  string
	typ      string
}

type quoteSpec struct {
	text string
	date string
}

type spec struct {
	commands   []cmdRow
	timers     []string
	quotes     []quoteSpec
	dropTables []string
}

var fixtureSchema = []struct{ table, ddl string }{
	{"Commands", `CREATE TABLE Commands (
		Id INTEGER PRIMARY KEY,
		Name TEXT,
		Response TEXT,
		Permission TEXT,
		Cooldown INTEGER,
		Enabled TEXT,
		Type TEXT
	)`},
	{"Timers", `CREATE TABLE Timers (
		Id INTEGER PRIMARY KEY,
		Message TEXT
	)`},
	{"Quotes", `CREATE TABLE Quotes (
		Id INTEGER PRIMARY KEY,
		Quote TEXT,
		Game TEXT,
		Date TEXT
	)`},
}

func serializeDB(t *testing.T, statements []string, inserts func(conn *sql.Conn)) []byte {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	conn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for _, stmt := range statements {
		if _, err := conn.ExecContext(context.Background(), stmt); err != nil {
			t.Fatal(err)
		}
	}
	if inserts != nil {
		inserts(conn)
	}
	var out []byte
	err = conn.Raw(func(driverConn any) error {
		var serr error
		out, serr = driverConn.(*sqlite3.SQLiteConn).Serialize("")
		return serr
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func mustExec(t *testing.T, conn *sql.Conn, query string, args ...any) {
	t.Helper()
	if _, err := conn.ExecContext(context.Background(), query, args...); err != nil {
		t.Fatal(err)
	}
}

func commandInsert(c cmdRow) (string, []any) {
	cols := []string{"Name", "Response"}
	args := []any{c.name, c.response}
	if c.perm != "" && c.perm != "-" {
		cols = append(cols, "Permission")
		args = append(args, c.perm)
	}
	if c.cooldown != 0 {
		cols = append(cols, "Cooldown")
		args = append(args, c.cooldown)
	}
	if c.enabled != "" {
		cols = append(cols, "Enabled")
		args = append(args, c.enabled)
	}
	if c.typ != "" {
		cols = append(cols, "Type")
		args = append(args, c.typ)
	}
	marks := strings.TrimSuffix(strings.Repeat("?,", len(cols)), ",")
	return "INSERT INTO Commands (" + strings.Join(cols, ",") + ") VALUES (" + marks + ")", args
}

func buildFixtureDB(t *testing.T, s spec) []byte {
	t.Helper()
	var statements []string
	for _, entry := range fixtureSchema {
		dropped := false
		for _, name := range s.dropTables {
			dropped = dropped || name == entry.table
		}
		if !dropped {
			statements = append(statements, entry.ddl)
		}
	}
	return serializeDB(t, statements, func(conn *sql.Conn) {
		mustExec(t, conn, "BEGIN")
		for _, c := range s.commands {
			query, args := commandInsert(c)
			mustExec(t, conn, query, args...)
		}
		for i, msg := range s.timers {
			mustExec(t, conn, `INSERT INTO Timers (Id, Message) VALUES (?, ?)`, i, msg)
		}
		for i, q := range s.quotes {
			mustExec(t, conn, `INSERT INTO Quotes (Id, Quote, Game, Date) VALUES (?, ?, ?, ?)`, i, q.text, "Some Game", q.date)
		}
		mustExec(t, conn, "COMMIT")
	})
}

func mustParse(t *testing.T, data []byte) importer.ParseResult {
	t.Helper()
	parsed, err := Parse(context.Background(), data)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func diagCodes(diags []importer.Diagnostic) []string {
	codes := []string{}
	for _, d := range diags {
		codes = append(codes, d.Code)
	}
	return codes
}

func hasDiagCode(diags []importer.Diagnostic, code string) bool {
	return slices.Contains(diagCodes(diags), code)
}

func hasMessageContaining(diags []importer.Diagnostic, sub string) bool {
	for _, d := range diags {
		if strings.Contains(d.Message, sub) {
			return true
		}
	}
	return false
}

func toJSONValue(t *testing.T, v any) any {
	t.Helper()
	raw, err := codec.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	if err := codec.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestMalformedParameterScanBounds(t *testing.T) {
	names := []string{"randnum", "checkcount", "readline", "desc", "unknown", "countdown", "countup", "readapi"}
	oneDiag := map[string]bool{"randnum": true, "checkcount": true, "unknown": true, "countdown": true, "countup": true, "readapi": true}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			prefix := strings.Repeat("$"+name+"(", 455)
			res := translateVariables(prefix+"$username $randnum(1,2)", "x", nil)
			if res.text != prefix+"{user} {random:1-2}" {
				t.Errorf("text = %q", res.text)
			}
			if res.external != (name == "readline") {
				t.Errorf("external = %v", res.external)
			}
			if oneDiag[name] && len(res.diags) != 1 {
				t.Errorf("diags = %d", len(res.diags))
			}
		})
	}
}

func TestBalancedGroupsInsideUnmatchedGroup(t *testing.T) {
	res := translateVariables(`$randnum($readline("a(b)") $checkcount(!Wins) $randnum(3,1)`, "x", nil)
	got := []any{res.text, res.external, len(res.diags)}
	want := []any{`$randnum($readline("a(b)") {counter:wins} {random:1-3}`, true, 1}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestFullAdmittedCommandCollectionParses(t *testing.T) {
	response := strings.Repeat("$randnum(", 455)
	commands := make([]cmdRow, 2000)
	for i := range commands {
		commands[i] = cmdRow{name: "c" + strconv.Itoa(i), response: response}
	}
	parsed := mustParse(t, buildFixtureDB(t, spec{commands: commands}))
	if len(parsed.Manifest.Commands) != 2000 {
		t.Fatalf("commands = %d", len(parsed.Manifest.Commands))
	}
	for _, c := range parsed.Manifest.Commands {
		if len(c.Responses) != 1 || c.Responses[0] != response[:500] {
			t.Fatalf("response of %q = %q", c.Name, c.Responses)
		}
	}
}

var fullSpec = spec{
	commands: []cmdRow{
		{name: "!Lurk", response: "$username is now lurking!", perm: "Everyone", cooldown: 30},
		{name: "!hug", response: "/me hugs $targetname $randnum(1,5) times!", perm: "+m"},
		{name: "!cookie", response: "$desc(Cookie counter) $count cookies eaten! $checkcount(!lurk) via $readapi(https://example.api)", perm: "Regular", cooldown: -5},
		{name: "!multi", response: "line one\nline two\r\n\nline three"},
		{name: "!slots", response: "$arg1 vs $arg2 who wins?!", perm: "Wizard"},
		{name: "!gone", response: "disabled", perm: "Subscriber", enabled: "False"},
		{name: "!viponly", response: "vip greeting $dummyormsg", perm: "VIP"},
		{name: "!caster", response: "only streamer sees", perm: "Streamer"},
		{name: "!editor", response: "editor tool", perm: "+e"},
		{name: "!quote", response: "$randquote", perm: "Subscriber"},
	},
	timers: []string{"Follow $mychannel for $randnum(60) minute drops!", "$count uses and counting!"},
	quotes: []quoteSpec{
		{"I am a cat! - AnkhHeart", "01/02/2015 3:04 PM"},
		{"Duct tape solves all problems!", "2015-06-07 08:09:10"},
		{"Unparseable date quote", "not a date at all"},
	},
}

type goldenCase struct {
	Name     string `json:"name"`
	Manifest any    `json:"manifest"`
	Diags    any    `json:"diags"`
}

func TestGoldenReplay(t *testing.T) {
	raw, err := os.ReadFile("../testdata/slcb-golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden []goldenCase
	if err := codec.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		label string
		spec  spec
	}{
		{"full_feature_db", fullSpec},
		{"alternate_column_spellings", spec{commands: []cmdRow{{name: "!alt", response: "hey $tousername", perm: "Mod"}}}},
		{"missing_quotes_table_and_clamped_cooldown", spec{dropTables: []string{"Quotes"}, commands: []cmdRow{{name: "!only", response: "just me", cooldown: 90000}}}},
		{"empty_tables", spec{}},
	}
	if len(golden) != len(cases) {
		t.Fatalf("golden has %d cases, corpus has %d", len(golden), len(cases))
	}
	for i, c := range cases {
		t.Run(c.label, func(t *testing.T) {
			want := golden[i]
			if want.Name != c.label {
				t.Fatalf("golden case %d is %q", i, want.Name)
			}
			parsed := mustParse(t, buildFixtureDB(t, c.spec))
			got := []any{toJSONValue(t, parsed.Manifest), toJSONValue(t, parsed.Diagnostics)}
			if !reflect.DeepEqual(got, []any{want.Manifest, want.Diags}) {
				t.Errorf("got %v\nwant %v", got, []any{want.Manifest, want.Diags})
			}
		})
	}
}

func TestReadapiSynthesis(t *testing.T) {
	cases := []struct {
		name      string
		command   cmdRow
		responses []string
		fetches   []importer.ManifestFetch
		codes     []string
		unmapped  bool
	}{
		{
			name:      "a readapi call becomes a definition with a legal slug",
			command:   cmdRow{name: "!weather", response: "now: $readapi(https://api.example.com/w)"},
			responses: []string{"now: {urlfetch:slcb_weather}"},
			fetches:   []importer.ManifestFetch{{Name: "slcb_weather", URL: "https://api.example.com/w", Source: importer.SourceStreamlabs}},
			codes:     []string{"fetch_def_created"},
		},
		{
			name:      "the same URL twice in one command shares its definition",
			command:   cmdRow{name: "!x", response: "$readapi(https://a.example/1) $readapi(https://a.example/1)"},
			responses: []string{"{urlfetch:slcb_x} {urlfetch:slcb_x}"},
			fetches:   []importer.ManifestFetch{{Name: "slcb_x", URL: "https://a.example/1", Source: importer.SourceStreamlabs}},
			codes:     []string{"fetch_def_created"},
		},
		{
			name:      "a URL built out of another param is never baked into a definition",
			command:   cmdRow{name: "!q", response: "$readapi(https://a.example/?u=$username)"},
			responses: []string{"$readapi(https://a.example/?u=$username)"},
			codes:     []string{importer.CodeVariableUnmapped},
			unmapped:  true,
		},
		{
			name:      "a non-https URL is refused rather than synthesized dead",
			command:   cmdRow{name: "!f", response: "$readapi(ftp://a.example/x)"},
			responses: []string{"$readapi(ftp://a.example/x)"},
			codes:     []string{importer.CodeVariableUnmapped},
			unmapped:  true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			parsed := mustParse(t, buildFixtureDB(t, spec{commands: []cmdRow{c.command}}))
			got := []any{parsed.Manifest.Commands[0].Responses, parsed.Manifest.Fetches, hasDiagCode(parsed.Diagnostics, c.codes[0])}
			want := []any{c.responses, c.fetches, true}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %v want %v", got, want)
			}
			if !c.unmapped && !reflect.DeepEqual(diagCodes(parsed.Diagnostics), c.codes) {
				t.Errorf("codes = %v", diagCodes(parsed.Diagnostics))
			}
		})
	}
}

func unitSpec() spec {
	s := fullSpec
	s.commands = nil
	for _, c := range fullSpec.commands {
		if c.name != "!quote" {
			s.commands = append(s.commands, c)
		}
	}
	s.quotes = []quoteSpec{
		{"I am a cat! - AnkhHeart", "01/02/2015 3:04 PM"},
		{"Unparseable date quote", "not a date at all"},
	}
	return s
}

func commandsByName(commands []importer.ManifestCommand) map[string]importer.ManifestCommand {
	out := map[string]importer.ManifestCommand{}
	for _, c := range commands {
		out[strings.ToLower(strings.TrimPrefix(c.Name, "!"))] = c
	}
	return out
}

func codeSetAt(diags []importer.Diagnostic, idx int) []string {
	codes := []string{}
	for _, d := range diags {
		if d.ItemIndex == idx && !slices.Contains(codes, d.Code) {
			codes = append(codes, d.Code)
		}
	}
	slices.Sort(codes)
	return codes
}

func indexOfCommand(commands []importer.ManifestCommand, name string) int {
	for i, c := range commands {
		if strings.ToLower(strings.TrimPrefix(c.Name, "!")) == name {
			return i
		}
	}
	return -1
}

func TestFullFixtureCommands(t *testing.T) {
	parsed := mustParse(t, buildFixtureDB(t, unitSpec()))
	if len(parsed.Manifest.Commands) != 9 {
		t.Fatalf("commands = %d", len(parsed.Manifest.Commands))
	}
	byName := commandsByName(parsed.Manifest.Commands)
	cases := []struct {
		name      string
		perm      string
		cooldown  int
		disabled  bool
		responses []string
	}{
		{"lurk", "everyone", 30, false, []string{"{user} is now lurking!"}},
		{"hug", "mod", 0, false, []string{"/me hugs {touser} {random:1-5} times!"}},
		{"cookie", "everyone", 0, false, []string{"{count} cookies eaten! {counter:lurk} via {urlfetch:slcb_cookie}"}},
		{"multi", "", 0, false, []string{"line one", "line two", "line three"}},
		{"slots", "everyone", 0, false, []string{"{1} vs {2} who wins?!"}},
		{"gone", "sub", 0, true, []string{"disabled"}},
		{"viponly", "vip", 0, false, []string{"vip greeting {args}"}},
		{"caster", "broadcaster", 0, false, []string{"only streamer sees"}},
		{"editor", "lead_mod", 0, false, []string{"editor tool"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cmd := byName[c.name]
			got := []any{string(cmd.Permission), cmd.CooldownSeconds, cmd.Disabled, cmd.Responses}
			if !reflect.DeepEqual(got, []any{c.perm, float64(c.cooldown), c.disabled, c.responses}) {
				t.Errorf("got %v", got)
			}
		})
	}
}

func TestFullFixtureDiagnostics(t *testing.T) {
	parsed := mustParse(t, buildFixtureDB(t, unitSpec()))
	cookie := indexOfCommand(parsed.Manifest.Commands, "cookie")
	slots := indexOfCommand(parsed.Manifest.Commands, "slots")
	cookieCodes := codeSetAt(parsed.Diagnostics, cookie)
	cases := []struct {
		name string
		ok   bool
	}{
		{"disabled command noted", hasDiagCode(parsed.Diagnostics, "command_disabled_imported")},
		{"cookie permission unmapped", slices.Contains(cookieCodes, "command_permission_unmapped")},
		{"cookie not script dependent", !slices.Contains(cookieCodes, "command_script_dependent")},
		{"slots carries only the permission note", reflect.DeepEqual(codeSetAt(parsed.Diagnostics, slots), []string{"command_permission_unmapped"})},
	}
	for _, c := range cases {
		if !c.ok {
			t.Error(c.name)
		}
	}
}

func TestFullFixtureTimersAndQuotes(t *testing.T) {
	parsed := mustParse(t, buildFixtureDB(t, unitSpec()))
	timers := []importer.ManifestTimer{
		{Message: "$count uses and counting!", IntervalSeconds: defaultTimerIntervalSeconds},
		{Message: "Follow {channel} for {random:1-60} minute drops!", IntervalSeconds: defaultTimerIntervalSeconds},
	}
	quotes := []importer.ManifestQuote{
		{Text: "I am a cat! - AnkhHeart", CreatedAt: "2015-01-02T15:04:00Z"},
		{Text: "Unparseable date quote"},
	}
	got := []any{parsed.Manifest.Timers, parsed.Manifest.Quotes, hasDiagCode(parsed.Diagnostics, "quote_date_unparsed"), hasMessageContaining(parsed.Diagnostics, "600")}
	if !reflect.DeepEqual(got, []any{timers, quotes, true, true}) {
		t.Errorf("got %v", got)
	}
}

func TestFullFixtureHasNoCommitErrors(t *testing.T) {
	parsed := mustParse(t, buildFixtureDB(t, unitSpec()))
	for _, d := range importer.ValidateManifest(&parsed.Manifest) {
		if d.Severity == importer.SeverityError {
			t.Errorf("error diagnostic: %+v", d)
		}
	}
}

func TestSchemaFallbacks(t *testing.T) {
	singular := mustParse(t, serializeDB(t, []string{`CREATE TABLE Timer (Message TEXT)`}, nil))
	empty := mustParse(t, buildFixtureDB(t, spec{}))
	foreign := mustParse(t, serializeDB(t, []string{`CREATE TABLE Notes (Message TEXT)`, `INSERT INTO Notes VALUES ('unrelated')`}, nil))
	cases := []struct {
		name string
		ok   bool
	}{
		{"singular Timer table is found", len(singular.Manifest.Timers) == 0 && !hasMessageContaining(singular.Diagnostics, `"timers"`)},
		{"singular Timer database still reports missing commands", hasMessageContaining(singular.Diagnostics, `"commands"`)},
		{"empty tables produce the nothing-importable note", hasMessageContaining(empty.Diagnostics, "no importable")},
		{"unrelated tables yield an empty manifest", importer.IsEmptyStats(importer.StatsOf(&foreign.Manifest))},
		{"unrelated tables produce the nothing-importable note", hasMessageContaining(foreign.Diagnostics, "no importable")},
	}
	for _, c := range cases {
		if !c.ok {
			t.Errorf("%s", c.name)
		}
	}
}

func TestParseRejectsNonDatabases(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want string
	}{
		{"text", []byte("this is definitely not a database"), `streamlabsdesktop: not a SQLite 3 database (missing "SQLite format 3" header)`},
		{"empty", nil, `streamlabsdesktop: not a SQLite 3 database (missing "SQLite format 3" header)`},
		{"junk after magic", []byte("SQLite format 3\x00" + strings.Repeat("junkjunk", 64)), "streamlabsdesktop: reading schema: Error: "},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Parse(context.Background(), c.data)
			if err == nil || !strings.HasPrefix(err.Error(), c.want) {
				t.Errorf("err = %v", err)
			}
		})
	}
}
