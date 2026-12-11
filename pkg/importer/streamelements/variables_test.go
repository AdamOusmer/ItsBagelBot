// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import (
	"reflect"
	"testing"

	"ItsBagelBot/pkg/importer"
)

func TestVariableTranslation(t *testing.T) {
	cases := []struct {
		input string
		want  string
		warns []string
	}{
		{"$(user)!", "{user}!", nil},
		{"${user.name} x $(sender) $(source)", "{user} x {user} {user}", nil},
		{"$(USER.NAME)", "{user}", nil},
		{"$(touser) $(target.user) {target}", "{touser} {touser} {touser}", nil},
		{"$(1:) words", "{args} words", nil},
		{"$(2:) tail", "{2:} tail", nil},
		{"$(1) solo", "{1} solo", nil},
		{"$(2:5) mid", "{2:5} mid", nil},
		{"$(:3)", "{:2}", nil},
		{"$(:2)", "{:1}", nil},
		{"$(:1)", "$(:1)", []string{"$(:1)"}},
		{"$(1|everyone)", "{1|everyone}", nil},
		{"$(31)", "$(31)", []string{"$(31)"}},
		{"$(1 username)", "$(1 username)", []string{"$(1 username)"}},
		{"$(channel)/${channel.alias}/$(channel.display_name)", "{channel}/{channel}/{channel}", nil},
		{"$(channel.viewers)", "$(channel.viewers)", []string{"$(channel.viewers)"}},
		{"$(getcount deaths)", "{counter:deaths}", nil},
		{"$(getcount !Deaths)", "{counter:deaths}", nil},
		{"$(count deaths)", "$(count deaths)", []string{"$(count deaths)"}},
		{"{count hugs} hugs", "{count hugs} hugs", []string{"{count hugs}"}},
		{"$(random)", "{random}", nil},
		{"$(random.5-10)", "{random:5-10}", nil},
		{"${random.-5--1}", "{random:-5--1}", nil},
		{"$(random.number 1-100)", "{random:1-100}", nil},
		{"$(random.chatter)", "$(random.chatter)", []string{"$(random.chatter)"}},
		{"$(random.pick a b c)", "{choice:a,b,c}", nil},
		{"$(random.pick pizza,pasta,'garlic bread')", "{choice:pizza,pasta,garlic bread}", nil},
		{"$(random.pick 'a,b')", "$(random.pick 'a,b')", []string{"$(random.pick 'a,b')"}},
		{"{choose tea,coffee}", "{choice:tea,coffee}", nil},
		{"{random 1-6}", "{random:1-6}", nil},
		{"$(game $(touser))", "$(game {touser})", []string{"$(game {touser})"}},
		{"$(weather ${1:})", "$(weather {args})", []string{"$(weather {args})"}},
		{"{target.user} is live", "{touser} is live", nil},
		{"{notavariable} and {} stay", "{notavariable} and {} stay", nil},
		{"oops $(user", "oops $(user", nil},
		{"smile :) ($(user))", "smile :) ({user})", nil},
		{"$(uptime) $(title)", "$(uptime) $(title)", []string{"$(uptime)", "$(title)"}},
		{"$(args)", "$(args)", []string{"$(args)"}},
		{"use {args} here", "use {args} here", nil},
		{"{target.nickname} shows up", "{target.nickname} shows up", []string{"{target.nickname}"}},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			res := parseDoc(t, commandsDoc(t, map[string]any{"command": "x", "reply": tc.input, "accessLevel": 100}))
			var wantWarns []string
			for _, tok := range tc.warns {
				wantWarns = append(wantWarns, "response uses "+tok+", which has no equivalent; left as literal text")
			}
			var gotWarns []string
			for _, d := range diagsWithCode(res.Diagnostics, importer.CodeVariableUnmapped) {
				gotWarns = append(gotWarns, d.Message)
			}
			got := res.Manifest.Commands[0].Responses[0]
			if got != tc.want || !reflect.DeepEqual(gotWarns, wantWarns) {
				t.Fatalf("text = %q (want %q), warns = %q (want %q)", got, tc.want, gotWarns, wantWarns)
			}
		})
	}
}
