// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"testing"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/assert"
)

type fsKeptCase struct {
	name, typ    string
	params, want string
	login        string
}

var fsKeptCases = []fsKeptCase{
	{"a name in a text step", "text", `{"op":"lower","input":"realfriend","save_as":"who"}`,
		`{"op":"lower","input":"_setup_required","save_as":"who"}`, "{local:who}"},
	{"a pick from a list of names", "text", `{"op":"split_pick","input":"alice,realfriend","arg1":",","arg2":"random","save_as":"Who"}`,
		`{"op":"split_pick","input":"_setup_required","arg1":",","arg2":"random","save_as":"Who"}`, "@{local:who}"},
	{"a name swapped in", "text", `{"op":"replace","input":"{args}","arg1":"me","arg2":"realfriend","save_as":"who"}`,
		`{"op":"replace","input":"{args}","arg1":"me","arg2":"_setup_required","save_as":"who"}`, "{local:who}"},
	{"a calculated name", "math", `{"expression":"4815162342","save_as":"who"}`,
		`{"expression":"_setup_required","save_as":"who"}`, "{local:who}"},
	{"a name in a channel variable", "var_set", `{"scope":"channel","name":"who","value":"realfriend"}`,
		`{"scope":"channel","name":"who","value":"_setup_required"}`, "{var:who}"},
	{"a name in a viewer variable", "var_set", `{"scope":"viewer","name":"who","value":"realfriend"}`,
		`{"scope":"viewer","name":"who","value":"_setup_required"}`, "{viewervar:WHO}"},
	{"a name looked up for a variable", "var_set", `{"scope":"channel","name":"who","value":"{title:realfriend}"}`,
		`{"scope":"channel","name":"who","value":"_setup_required"}`, "{var:who}"},
	{"a variable among other options", "var_set", `{"scope":"channel","name":"who","value":"realfriend"}`,
		`{"scope":"channel","name":"who","value":"_setup_required"}`, "{choice:{user},{var:who}}"},
	{"a variable the viewer picks", "var_set", `{"scope":"channel","name":"who","value":"realfriend"}`,
		`{"scope":"channel","name":"who","value":"_setup_required"}`, "{var:{arg:name}}"},
	{"a counter in a variable", "var_set", `{"scope":"channel","name":"who","value":"{counter:x}"}`,
		`{"scope":"channel","name":"who","value":"_setup_required"}`, "{var:who}"},
	{"a balance in a calculation", "math", `{"expression":"{points}","save_as":"who"}`,
		`{"expression":"_setup_required","save_as":"who"}`, "{local:who}"},
	{"a name in the stream title", "set_title", `{"title":"realfriend"}`, `{"title":"_setup_required"}`, "{title}"},
	{"a name in the stream category", "set_game", `{"game":"realfriend"}`, `{"game":"_setup_required"}`, "{game}"},
	{"the viewer in a variable", "var_set", `{"scope":"channel","name":"who","value":"{user}"}`,
		`{"scope":"channel","name":"who","value":"{user}"}`, "{var:who}"},
	{"typed words in a text step", "text", `{"op":"replace","input":"{args}","arg1":"@","arg2":"","save_as":"who"}`,
		`{"op":"replace","input":"{args}","arg1":"@","arg2":"","save_as":"who"}`, "{local:who}"},
	{"a variable no step targets", "var_set", `{"scope":"channel","name":"mood","value":"happy"}`,
		`{"scope":"channel","name":"mood","value":"happy"}`, "{var:who}"},
	{"a channel variable beside a viewer one", "var_set", `{"scope":"channel","name":"who","value":"happy"}`,
		`{"scope":"channel","name":"who","value":"happy"}`, "{viewervar:who}"},
}

func fsRequireKept(t *testing.T, tc fsKeptCase, defs ...Definition) {
	t.Helper()
	for way, recipes := range fsSharedBothWays(t, defs...) {
		first := recipes[0]
		step := first.def.Actions[0]
		waits := tc.want != tc.params
		off, noted, refused := !step.IsEnabled(), fsHasNote(first.notes, SetupCodeLoginTarget), len(SetupGaps(first.def)) > 0
		assert.JSONEq(t, tc.want, string(step.Params), way)
		assert.Equal(t, [3]bool{waits, waits, waits}, [3]bool{off, noted, refused}, "%s: off, noted, refused when turned on", way)
	}
}

func TestFlowShareStoredNamesWaitForTheOwnersOwn(t *testing.T) {
	for _, tc := range fsKeptCases {
		store := domain.Action{Type: tc.typ, Params: codec.RawMessage(tc.params)}
		target := domain.Action{Type: "mod", Params: fsTestRaw(map[string]any{"login": tc.login, "on": true})}
		t.Run(tc.name+" in one recipe", func(t *testing.T) {
			fsRequireKept(t, tc, fsManualDefinition(store, target))
		})
		t.Run(tc.name+" across two recipes", func(t *testing.T) {
			fsRequireKept(t, tc, fsManualDefinition(store), fsManualDefinition(target))
		})
	}
}

var fsAddedNumberCases = []struct {
	scope string
	step  fsStepCase
}{
	{domain.VariableScopeChannel, fsStepCase{"a channel variable", "mod", `{"login":"{var:x}","on":true}`,
		`{"login":"_setup_required","on":true}`, SetupCodeLoginTarget}},
	{domain.VariableScopeViewer, fsStepCase{"a viewer variable", "vip", `{"login":"{viewervar:X}","on":true}`,
		`{"login":"_setup_required","on":true}`, SetupCodeLoginTarget}},
	{domain.VariableScopeChannel, fsStepCase{"a variable the viewer picks", "raid", `{"login":"{var:{arg:name}}"}`,
		`{"login":"_setup_required"}`, SetupCodeLoginTarget}},
	{domain.VariableScopeChannel, fsStepCase{"a variable handed on by a text step", "points_add", `{"login":"{local:y}","amount":5}`,
		`{"login":"_setup_required","amount":5}`, SetupCodeLoginTarget}},
	{domain.VariableScopeChannel, fsStepCase{"another variable", "mod", `{"login":"{var:z}","on":true}`,
		`{"login":"{var:z}","on":true}`, ""}},
}

func TestFlowShareTargetsReadFromAnAddedNumberWaitForTheOwnersOwn(t *testing.T) {
	handed := domain.Action{Type: "text", Params: codec.RawMessage(`{"op":"trim","input":"{var:x}","save_as":"y"}`)}
	for _, tc := range fsAddedNumberCases {
		target := domain.Action{Type: tc.step.typ, Params: codec.RawMessage(tc.step.params)}
		add := domain.Action{Type: "var_add", Params: fsTestRaw(map[string]any{"scope": tc.scope, "name": "x", "amount": 4815162342})}
		for way, recipes := range fsSharedBothWays(t, fsManualDefinition(target, handed), fsManualDefinition(add)) {
			t.Run(tc.step.name+" "+way, func(t *testing.T) { fsRequireStep(t, tc.step, recipes[0]) })
		}
	}
}

func TestFlowShareNamesHandedFromStepToStepWaitForTheOwnersOwn(t *testing.T) {
	first := map[string]any{"type": "text", "params": map[string]any{"op": "trim", "input": "realfriend", "save_as": "first"}}
	def := fsManualDefinition(
		domain.Action{Type: "if", Params: fsTestRaw(map[string]any{
			"condition": map[string]any{"type": "live", "params": map[string]any{"state": "live"}},
			"then":      []any{first},
		})},
		domain.Action{Type: "var_set", Params: codec.RawMessage(`{"scope":"channel","name":"second","value":"{local:first}"}`)},
		domain.Action{Type: "mod", Params: codec.RawMessage(`{"login":"{var:second}","on":true}`)},
	)
	for way, recipes := range fsSharedBothWays(t, def) {
		written, _ := codecMarshalString(recipes[0].def)
		assert.Equal(t, []Issue{{Path: "actions[0].params.then[0]", Code: "setup_required"}}, SetupGaps(recipes[0].def), way)
		assert.NotContains(t, written, "realfriend", way)
	}
}

func TestFlowShareComparisonsWithOneViewerWaitForTheOwnersOwn(t *testing.T) {
	cases := []struct{ name, params, want string }{
		{"a fixed id", `{"left":"{user.id}","op":"eq","right":"4815162342"}`,
			`{"left":"{user.id}","op":"eq","right":"_setup_required"}`},
		{"a fixed name first", `{"left":"realfriend","op":"ne","right":"@{touser}"}`,
			`{"left":"_setup_required","op":"ne","right":"@{touser}"}`},
		{"a fixed name against a nested viewer", `{"left":"{choice:{event.login}}","op":"starts","right":"realfriend"}`,
			`{"left":"{choice:{event.login}}","op":"starts","right":"_setup_required"}`},
		{"a tier", `{"left":"{event.tier}","op":"eq","right":"1000"}`, `{"left":"{event.tier}","op":"eq","right":"1000"}`},
		{"two viewers", `{"left":"{user}","op":"eq","right":"{touser}"}`, `{"left":"{user}","op":"eq","right":"{touser}"}`},
		{"no viewer", `{"left":"{user}","op":"ne","right":""}`, `{"left":"{user}","op":"ne","right":""}`},
		{"a balance", `{"left":"{points:{user}}","op":"gte","right":"100"}`, `{"left":"{points:{user}}","op":"gte","right":"100"}`},
	}
	for _, tc := range cases {
		compare := domain.Condition{Type: "compare", Params: codec.RawMessage(tc.params)}
		def := fsManualDefinition(domain.Action{Type: "if", Params: fsTestRaw(map[string]any{"condition": compare, "then": []any{fsChatAction("hi")}})})
		def.Conditions = []domain.Condition{compare}
		notes := map[bool][]SetupNote{true: {
			{Code: SetupCodeUsersList, Path: "conditions[0]"},
			{Code: SetupCodeUsersList, Path: "actions[0].params.condition"},
		}}
		gaps := map[bool][]Issue{true: {
			{Path: "conditions[0]", Code: "setup_required"},
			{Path: "actions[0]", Code: "setup_required"},
		}}
		waits := tc.want != tc.params
		for way, recipes := range fsSharedBothWays(t, def) {
			t.Run(tc.name+" "+way, func(t *testing.T) {
				var nested struct {
					Condition domain.Condition `json:"condition"`
				}
				_ = codecUnmarshalInto(recipes[0].def.Actions[0].Params, &nested)
				got := []string{string(recipes[0].def.Conditions[0].Params), string(nested.Condition.Params)}
				assert.JSONEq(t, "["+tc.want+","+tc.want+"]", "["+got[0]+","+got[1]+"]")
				assert.ElementsMatch(t, notes[waits], recipes[0].notes)
				assert.ElementsMatch(t, gaps[waits], SetupGaps(recipes[0].def))
			})
		}
	}
}
