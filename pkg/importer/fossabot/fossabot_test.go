// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package fossabot

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"
)

type doc = map[string]any

var unmapped = importer.CodeVariableUnmapped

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

func wantCodes(t *testing.T, diags []importer.Diagnostic, want []string) {
	t.Helper()
	if got := codesOf(diags); !slices.Equal(got, want) {
		t.Errorf("codes = %v, want %v", got, want)
	}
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

func fbRow(over doc) doc {
	row := doc{
		"id":              "90019",
		"name":            "hello",
		"response":        "Hi $(user)!",
		"type":            "custom",
		"aliases":         []string{},
		"role_ids":        []string{},
		"enabled_online":  true,
		"enabled_offline": true,
	}
	for k, v := range over {
		row[k] = v
	}
	return row
}

var roles = []any{
	doc{"id": "242749", "name": "Moderator", "default": true},
	doc{"id": "242755", "name": "[Imported] Channel Editor", "default": false},
	doc{"id": "242753", "name": "Broadcaster", "default": true},
}

func feed(rows ...doc) doc {
	commands := make([]any, len(rows))
	for i, r := range rows {
		commands[i] = r
	}
	return doc{"channel": doc{"id": "30602", "login": "myth"}, "roles": roles, "commands": commands}
}

func mustParse(t *testing.T, v any) importer.ParseResult {
	t.Helper()
	res, err := Parse(bytesOf(t, v))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return res
}

func responsesOf(res importer.ParseResult) [][]string {
	var out [][]string
	for _, c := range res.Manifest.Commands {
		out = append(out, c.Responses)
	}
	return out
}

func namesOf(res importer.ParseResult) []string {
	var out []string
	for _, c := range res.Manifest.Commands {
		out = append(out, c.Name)
	}
	return out
}

func TestParseAcceptsFeedShapes(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want bool
	}{
		{"accepts the stapled fetch envelope", bytesOf(t, feed(fbRow(nil))), true},
		{"accepts a bare array of rows", bytesOf(t, []any{fbRow(nil)}), true},
		{"accepts a lone commands key", bytesOf(t, doc{"commands": []any{fbRow(nil)}}), true},
		{"rejects a Nightbot envelope wearing the same key", bytesOf(t, doc{"commands": []any{doc{"name": "!hello", "message": "hi"}}}), false},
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

func TestUnrecognizedFeedThrows(t *testing.T) {
	for _, data := range [][]byte{bytesOf(t, doc{"hello": "world"}), []byte("{")} {
		t.Run(string(data), func(t *testing.T) {
			_, err := Parse(data)
			var want exportError
			if !errors.As(err, &want) {
				t.Errorf("err = %v, want exportError", err)
			}
		})
	}
}

func TestCommandTranslation(t *testing.T) {
	res := mustParse(t, feed(fbRow(doc{
		"name":     "Hello",
		"aliases":  []string{"HI", "hello"},
		"response": "Hi $(touser), welcome to $(channel): $(query)",
	})))
	want := importer.ManifestCommand{
		Name:            "hello",
		Aliases:         []string{"hi"},
		Responses:       []string{"Hi {touser}, welcome to {channel}: {args}"},
		SourceResponses: []string{"Hi $(touser), welcome to $(channel): $(query)"},
		Permission:      catalog.PermEveryone,
	}
	if !reflect.DeepEqual(res.Manifest.Commands, []importer.ManifestCommand{want}) {
		t.Errorf("commands = %+v, want %+v", res.Manifest.Commands, want)
	}
	if len(res.Diagnostics) != 0 {
		t.Errorf("diagnostics = %+v", res.Diagnostics)
	}
}

func TestResponseVariables(t *testing.T) {
	cases := []struct {
		name      string
		responses []string
		want      [][]string
		codes     []string
	}{
		{"the user subfields map onto the identity tokens", []string{"$(user.id) / $(user.login) / $(user)"}, [][]string{{"{user.id} / {user.login} / {user}"}}, nil},
		{"word numbers map onto the positional tokens", []string{"$(1) hugs $(2)"}, [][]string{{"{1} hugs {2}"}}, nil},
		{"$(sender) and $(user) both mean the caller", []string{"$(sender) / $(user)"}, [][]string{{"{user} / {user}"}}, nil},
		{
			"unmappable variables stay literal and are reported once each",
			[]string{"$(setgame) $(setgame) $(time America/Los_Angeles) $(count.increment died 1)"},
			[][]string{{"$(setgame) $(setgame) $(time America/Los_Angeles) $(count.increment died 1)"}},
			[]string{unmapped, unmapped, unmapped},
		},
		{"the bare channel facts map, and only those", []string{"live $(uptime) with $(title) - $(game) $(stream.title)"}, [][]string{{"live {uptime} with {title} - {game} $(stream.title)"}}, []string{unmapped}},
		{
			"followage/accountage/time/user.followers/chatters map",
			[]string{"here $(followage) $(accountage) $(time) $(user.followers) $(chatters.count) $(chatters.random)"},
			[][]string{{"here {followage} {accountage} {time} {followers} {chatters} {random.viewer}"}},
			nil,
		},
		{
			"count.get, randint, math, repeat map; count.increment stays literal",
			[]string{"$(count.get deaths) $(randint 1 100) $(math 2+2) $(repeat 3 go) $(count.increment deaths)"},
			[][]string{{"{counter:deaths} {random:1-100} {math:2+2} {repeat:3:go} $(count.increment deaths)"}},
			[]string{unmapped},
		},
		{"randint orders reversed bounds and keeps negative ones", []string{"$(randint 100 1) $(randint -5 -1)"}, [][]string{{"{random:1-100} {random:-5--1}"}}, nil},
		{
			"countdown maps a parseable date, warns on an unparseable one",
			[]string{"left: $(countdown 2026-12-25)", "left: $(countdown whenever)"},
			[][]string{{"left: {countdown:2026-12-25}"}, {"left: $(countdown whenever)"}},
			[]string{unmapped},
		},
		{"$(index2) maps to the plain positional word", []string{"you said $(index2)"}, [][]string{{"you said {2}"}}, nil},
		{"$(index2 everyone) carries the fallback", []string{"hi $(index2 everyone)"}, [][]string{{"hi {2|everyone}"}}, nil},
		{"$(fromindex2) maps to the rest-from-word-2 slice", []string{"rest: $(fromindex2)"}, [][]string{{"rest: {2:}"}}, nil},
		{"$(fromindex2 nothing) carries the fallback", []string{"rest: $(fromindex2 nothing)"}, [][]string{{"rest: {2:|nothing}"}}, nil},
		{"index30 is in range, index31 is past the positional cap and stays literal", []string{"$(index30) $(index31)"}, [][]string{{"{30} $(index31)"}}, []string{unmapped}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var rows []doc
			for i, response := range tc.responses {
				rows = append(rows, fbRow(doc{"name": fmt.Sprintf("c%d", i), "response": response}))
			}
			res := mustParse(t, feed(rows...))
			if got := responsesOf(res); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("responses = %q, want %q", got, tc.want)
			}
			wantCodes(t, res.Diagnostics, tc.codes)
		})
	}
}

func TestPermissions(t *testing.T) {
	cases := []struct {
		name    string
		roleIDs []string
		want    catalog.Perm
		codes   []string
	}{
		{"an empty role list is everyone", []string{}, catalog.PermEveryone, nil},
		{"several roles resolve to the most permissive mapped tier", []string{"242753", "242749"}, catalog.PermMod, nil},
		{"an unrecognized role is named and the mapped ones still decide", []string{"242755", "242753"}, catalog.PermBroadcaster, []string{importer.CodePermissionUnmapped}},
		{"a role nothing maps lands on everyone with the same warn", []string{"242755"}, catalog.PermEveryone, []string{importer.CodePermissionUnmapped}},
		{"a role id absent from the roles table warns instead of widening silently", []string{"404404"}, catalog.PermEveryone, []string{importer.CodePermissionUnmapped}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := mustParse(t, feed(fbRow(doc{"role_ids": tc.roleIDs})))
			if got := res.Manifest.Commands[0].Permission; got != tc.want {
				t.Errorf("permission = %q, want %q", got, tc.want)
			}
			wantCodes(t, res.Diagnostics, tc.codes)
		})
	}

	t.Run("an unrecognized role is named in the warning", func(t *testing.T) {
		res := mustParse(t, feed(fbRow(doc{"role_ids": []string{"242755", "242753"}})))
		if got := res.Manifest.Commands[0].Warnings[0]; !strings.Contains(got, "[Imported] Channel Editor") {
			t.Errorf("warning = %q", got)
		}
	})
}
