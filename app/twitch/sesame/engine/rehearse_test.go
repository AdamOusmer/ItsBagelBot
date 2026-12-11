// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine_test

import (
	"cmp"
	"fmt"
	"strings"
	"testing"

	"ItsBagelBot/app/twitch/sesame/engine"
	automationsrpc "ItsBagelBot/internal/domain/rpc/automations"
	autocore "ItsBagelBot/pkg/automation"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const helloTrigger = `{"type":"command","params":{"name":"!hello"}}`

type runOptions struct {
	trigger    string
	conditions string
	scenario   func(*autocore.Scenario)
	overrides  autocore.Overrides
}

type kindName string

func act(kind kindName, params string) string {
	return fmt.Sprintf(`{"type":%q,"params":%s}`, kind, params)
}

func chat(text string) string { return act("chat", fmt.Sprintf(`{"text":%q}`, text)) }

func list(items ...string) string { return "[" + strings.Join(items, ",") + "]" }

func cond(kind kindName, params string) string {
	return fmt.Sprintf(`{"type":%q,"params":%s}`, kind, params)
}

func choose(condition string) string {
	return act("if", fmt.Sprintf(`{"condition":%s,"then":%s,"else":%s}`, condition, list(chat("yes")), list(chat("no"))))
}

func fork(branches ...string) string {
	parts := make([]string, len(branches))
	for i, branch := range branches {
		parts[i] = fmt.Sprintf(`{"weight":1,"actions":%s}`, branch)
	}
	return act("parallel", fmt.Sprintf(`{"branches":[%s]}`, strings.Join(parts, ",")))
}

func loopOf(times, body string) string {
	return act("loop", fmt.Sprintf(`{"times":%q,"actions":%s}`, times, body))
}

func num(v float64) *float64 { return &v }

func flag(v bool) *bool { return &v }

type definitionParts struct {
	trigger    string
	conditions string
	actions    string
}

func definitionOf(t *testing.T, parts definitionParts) autocore.Definition {
	t.Helper()
	raw := `{"version":1,"trigger":` + parts.trigger + `,"conditions":` + parts.conditions + `,"actions":` + parts.actions + `}`
	var def autocore.Definition
	require.NoError(t, codec.Unmarshal([]byte(raw), &def))
	return def
}

func execute(t *testing.T, actions string, o runOptions) autocore.Result {
	t.Helper()
	def := definitionOf(t, definitionParts{cmp.Or(o.trigger, helloTrigger), cmp.Or(o.conditions, "[]"), actions})
	scenario := autocore.DefaultScenario(def)
	if o.scenario != nil {
		o.scenario(&scenario)
	}
	return engine.Rehearse(def, scenario, o.overrides, autocore.Options{})
}

func eventsOf(result autocore.Result, kind kindName) []autocore.Event {
	var out []autocore.Event
	for _, event := range result.Events {
		if event.Kind == string(kind) {
			out = append(out, event)
		}
	}
	return out
}

func sayings(result autocore.Result) (lines []string, times []int64) {
	for _, event := range eventsOf(result, autocore.KindSay) {
		lines = append(lines, event.Lines...)
		times = append(times, event.AtMs)
	}
	return lines, times
}

func seeded(state autocore.StateSeed) func(*autocore.Scenario) {
	return func(s *autocore.Scenario) { s.State = &state }
}

type wantEffect struct {
	status string
	port   string
	code   string
}

type runCase struct {
	name    string
	actions string
	options runOptions
	lines   []string
	times   []int64
	effects []wantEffect
}

func pointsIs(value int) string { return cond("points", fmt.Sprintf(`{"op":"eq","value":%d}`, value)) }

var spendPoints = act("points_spend", `{"amount":100,"on_ok":`+list(chat("Enough: {points}"))+`,"on_failure":`+list(chat("Not enough: {points}"))+`}`)

var scheduleCases = []runCase{
	{name: "parallel pause starts the sibling and continuation immediately",
		actions: list(fork(list(act("delay", `{"ms":5000}`), chat("A")), list(chat("B"))), chat("join")),
		lines:   []string{"B", "join", "A"}, times: []int64{0, 0, 5000}},
	{name: "resumed branches update shared state in time order",
		actions: list(fork(list(act("delay", `{"ms":5000}`), chat("{var:score}")), list(act("var_set", `{"scope":"channel","name":"score","value":"9"}`)))),
		lines:   []string{"9"}},
	{name: "later branches cannot observe future state",
		actions: list(fork(list(act("delay", `{"ms":5000}`), act("var_set", `{"scope":"channel","name":"score","value":"9"}`)), list(chat("{var:score}")))),
		lines:   nil},
	{name: "parallel locals are cloned and restored",
		actions: list(act("math", `{"expression":"1","save_as":"x"}`),
			fork(list(act("math", `{"expression":"2","save_as":"x"}`), chat("{local:x}")), list(chat("{local:x}"))), chat("{local:x}")),
		lines: []string{"2", "1", "1"}},
	{name: "loop executes three times", actions: list(loopOf("3", list(chat("{local:index}")))), lines: []string{"1", "2", "3"}},
	{name: "loop delay carries the remaining body and iterations",
		actions: list(loopOf("3", list(act("delay", `{"ms":5000}`), chat("{local:index}"))), chat("done")),
		lines:   []string{"1", "2", "3", "done"}, times: []int64{5000, 10000, 15000, 15000}},
	{name: "nested loop restores index",
		actions: list(loopOf("2", list(loopOf("1", list(chat("inner {local:index}"))), chat("outer {local:index}"))), chat("{local:index}")),
		lines:   []string{"inner 1", "outer 1", "inner 1", "outer 2"}},
	{name: "zero loop goes straight to done", actions: list(loopOf("0", list(chat("never"))), chat("done")), lines: []string{"done"}},
}

var localStateCases = []runCase{
	{name: "http failure followed by success clears only error",
		actions: list(
			act("http_get", `{"url":"https://example.com","save_as":"result","on_failure":`+list(chat("{local:error}"))+`}`),
			act("http_get", `{"url":"https://example.com","save_as":"result","on_ok":`+list(chat("{local:result}|{local:error}"))+`}`)),
		options: runOptions{overrides: autocore.Overrides{"actions[0]": "failure", "actions[1].response": "hello"}},
		lines:   []string{"upstream_error", "hello|"}},
	{name: "bad JSON takes failure only",
		actions: list(act("http_get", `{"url":"https://example.com","json_path":["value"],"on_ok":`+list(chat("never"))+`,"on_failure":`+list(chat("{local:error}"))+`}`)),
		options: runOptions{overrides: autocore.Overrides{"actions[0].response": "not JSON"}},
		lines:   []string{"bad_def"}},
	{name: "json_path extracts a nested scalar",
		actions: list(act("http_get", `{"url":"https://example.com","json_path":["data","items","1","name"],"save_as":"got","on_ok":`+list(chat("{local:got}"))+`}`)),
		options: runOptions{overrides: autocore.Overrides{"actions[0].response": `{"data":{"items":[{"name":"a"},{"name":"b"}]}}`}},
		lines:   []string{"b"}},
	{name: "json_path reads numbers and booleans as text",
		actions: list(act("http_get", `{"url":"https://example.com","json_path":["count"],"save_as":"got","on_ok":`+list(chat("n={local:got}"))+`}`)),
		options: runOptions{overrides: autocore.Overrides{"actions[0].response": `{"count":42}`}},
		lines:   []string{"n=42"}},
	{name: "math saves a computed local",
		actions: list(act("math", `{"expression":"2.5 * 4 + max(1, 8)","save_as":"answer"}`), chat("{local:answer}")), lines: []string{"18"}},
	{name: "actions store an empty expansion for missing values",
		actions: list(act("var_set", `{"scope":"channel","name":"score","value":"{local:absent}"}`), chat("value={var:score}.")),
		lines:   []string{"value=."}},
	{name: "disabled chat is skipped",
		actions: list(`{"type":"chat","enabled":false,"params":{"text":"never"}}`, chat("enabled")), lines: []string{"enabled"}},
	{name: "command args derive from the edited message", actions: list(chat("{args}")),
		options: runOptions{scenario: func(s *autocore.Scenario) { s.Message, s.Args = "!hello changed words", "stale" }},
		lines:   []string{"changed words"}},
	{name: "named arguments come from the scenario values", actions: list(chat("{arg:color}/{arg:missing}")),
		options: runOptions{scenario: func(s *autocore.Scenario) { s.Values = map[string]string{"arg.color": "teal"} }},
		lines:   []string{"teal/"}},
}

var storedStateCases = []runCase{
	{name: "stored variables mutate independently by scope",
		actions: list(act("var_set", `{"scope":"channel","name":"score","value":"2"}`), act("var_add", `{"scope":"channel","name":"score","amount":3}`),
			act("var_set", `{"scope":"viewer","name":"score","value":"8"}`), chat("{var:score}/{viewervar:score}"),
			act("var_delete", `{"scope":"channel","name":"score"}`), chat("{var:score}/{viewervar:score}")),
		lines: []string{"5/8", "/8"}},
	{name: "counters and points reflect seeded state",
		actions: list(act("counter_add", `{"name":"wins","amount":2}`), act("points_add", `{"amount":5}`), chat("{counter:wins}"), choose(pointsIs(15))),
		options: runOptions{scenario: seeded(autocore.StateSeed{Counters: map[string]float64{"wins": 3}, Points: 10})}, lines: []string{"5", "yes"}},
	{name: "stored template text is never expanded twice", actions: list(chat("{var:literal}")),
		options: runOptions{scenario: seeded(autocore.StateSeed{ChannelVars: map[string]string{"literal": "{user}"}})}, lines: []string{"{user}"}},
	{name: "taking points floors the viewer balance at zero",
		actions: list(act("points_add", `{"amount":-10}`), choose(pointsIs(0))),
		options: runOptions{scenario: seeded(autocore.StateSeed{Points: 3})}, lines: []string{"yes"},
		effects: []wantEffect{{status: "ok"}}},
	{name: "setting points uses the allowed bounds",
		actions: list(act("points_set", `{"amount":-1,"who":"viewer"}`), choose(pointsIs(0)), act("points_set", `{"amount":1000000001,"who":"viewer"}`), choose(pointsIs(1000000000))),
		lines:   []string{"yes", "yes"}},
	{name: "targeting another viewer preserves the seed and reports each target",
		actions: list(act("points_add", `{"amount":5,"who":"user","user_id":"42","login":"Bob"}`), act("points_set", `{"amount":50,"who":"login","login":"@Ana"}`),
			act("points_add", `{"amount":5,"who":"mention"}`), choose(pointsIs(3))),
		options: runOptions{scenario: seeded(autocore.StateSeed{Points: 3})}, lines: []string{"yes"},
		effects: []wantEffect{{status: "ok"}, {status: "ok"}, {status: "ok"}}},
	{name: "redemption steps report the status for the reward trigger",
		actions: list(act("redemption", `{"status":"fulfill"}`), act("redemption", `{"status":"cancel"}`)),
		options: runOptions{trigger: `{"type":"reward","params":{"reward_id":"hydrate"}}`},
		effects: []wantEffect{{status: "ok"}, {status: "ok"}}},
	{name: "a command cannot settle a redemption", actions: list(act("redemption", `{"status":"cancel"}`)),
		effects: []wantEffect{{status: "failed"}}},
	{name: "reward updates report changes and reject reset without a change",
		actions: list(act("reward_update", `{"reward_id":"hydrate","enabled":false,"cost":500,"reset_on_stream_end":true}`),
			act("reward_update", `{"reward_id":"hydrate","enabled":null,"cost":null,"reset_on_stream_end":true}`)),
		effects: []wantEffect{{status: "ok"}, {status: "failed", code: "nothing_to_change"}}},
	{name: "ending a contest needs one running",
		actions: list(act("poll_end", `{"status":"end"}`), act("poll", `{"title":"t","choices":["a","b"],"seconds":30}`), act("poll_end", `{"status":"end"}`),
			act("prediction_end", `{"status":"cancel"}`)),
		effects: []wantEffect{{status: "skipped", code: "nothing_running"}, {status: "ok"}, {status: "ok"}, {status: "skipped", code: "nothing_running"}}},
	{name: "a locked prediction stays running",
		actions: list(act("prediction", `{"title":"t","outcomes":["a","b"],"seconds":30}`), act("prediction_end", `{"status":"lock"}`),
			act("prediction_end", `{"status":"cancel"}`), act("prediction_end", `{"status":"cancel"}`)),
		effects: []wantEffect{{status: "ok"}, {status: "ok"}, {status: "ok"}, {status: "skipped", code: "nothing_running"}}},
	{name: "run reports the child outcome",
		actions: list(act("run", `{"automation_id":"other"}`), act("run", `{"automation_id":"other"}`), act("run", `{"automation_id":" "}`)),
		options: runOptions{overrides: autocore.Overrides{"actions[1]": "failure"}},
		effects: []wantEffect{{status: "ok"}, {status: "failed", code: "child_failed"}, {status: "failed", code: "not_found"}}},
	{name: "speak rehearses the spoken text", actions: list(act("speak", `{"text":"hello {user}"}`)),
		effects: []wantEffect{{status: "ok"}}},
	{name: "var_add keeps decimals and refuses an overflow",
		actions: list(act("var_add", `{"scope":"channel","name":"rate","amount":1}`), act("var_add", `{"scope":"channel","name":"big","amount":1}`), chat("{var:rate}/{var:big}")),
		options: runOptions{scenario: seeded(autocore.StateSeed{ChannelVars: map[string]string{"rate": "2.5", "big": "9223372036854775807"}})},
		lines:   []string{"3.5/9223372036854775807"},
		effects: []wantEffect{{status: "ok"}, {status: "failed", code: "var_limit"}}},
	{name: "counter writes, seeds and token lookups use the same name",
		actions: list(act("counter_add", `{"name":"Deaths","amount":1}`), chat("{counter:DEATHS}"), act("counter_set", `{"name":"Deaths","value":0}`), chat("{counter:deaths}/{counter:WINS}")),
		options: runOptions{scenario: seeded(autocore.StateSeed{Counters: map[string]float64{"deaths": 3, "Wins": 8}})}, lines: []string{"4", "0/8"},
		effects: []wantEffect{{status: "ok"}, {status: "ok"}}},
	{name: "points and counter conditions compare the seeded values",
		actions: list(choose(cond("points", `{"op":"eq","value":10}`)), choose(cond("points", `{"op":"ne","value":10}`)),
			choose(cond("points", `{"op":"gt","value":9}`)), choose(cond("counter", `{"name":"WINS","op":"gte","value":4}`)),
			choose(cond("counter", `{"name":"wins","op":"lt","value":4}`)), choose(cond("counter", `{"name":"Wins","op":"lte","value":4}`))),
		options: runOptions{scenario: seeded(autocore.StateSeed{Points: 10, Counters: map[string]float64{"wins": 4}})},
		lines:   []string{"yes", "no", "yes", "yes", "no", "yes"}},
	{name: "spend points deducts the amount before taking Enough", actions: list(spendPoints),
		options: runOptions{scenario: seeded(autocore.StateSeed{Points: 250})}, lines: []string{"Enough: 150"},
		effects: []wantEffect{{port: "enough"}}},
	{name: "spend points preserves the balance on Not enough", actions: list(spendPoints),
		options: runOptions{scenario: seeded(autocore.StateSeed{Points: 75})}, lines: []string{"Not enough: 75"},
		effects: []wantEffect{{port: "notEnough"}}},
	{name: "spend points fails before branching when no viewer is present", actions: list(spendPoints),
		options: runOptions{scenario: func(s *autocore.Scenario) { s.UserID, s.State = "", &autocore.StateSeed{Points: 250} }},
		effects: []wantEffect{{status: "failed"}}},
}

var timerCases = []runCase{
	{name: "cooldown loop sees its earlier claim",
		actions: list(loopOf("3", list(choose(cond("cooldown", `{"name":"test","global_s":30}`))))), lines: []string{"yes", "no", "no"}},
	{name: "seeded cooldown refuses the first check",
		actions: list(choose(cond("cooldown", `{"name":"test","global_s":30}`))),
		options: runOptions{scenario: seeded(autocore.StateSeed{Cooldowns: map[string]int64{"test": 30000}})}, lines: []string{"no"}},
	{name: "ready override replaces seed but cannot bypass a claim in this run",
		actions: list(loopOf("3", list(choose(cond("cooldown", `{"name":"test","global_s":30}`))))),
		options: runOptions{scenario: seeded(autocore.StateSeed{Cooldowns: map[string]int64{"test": 30000}}),
			overrides: autocore.Overrides{"actions[0].params.actions[0]": "ready"}},
		lines: []string{"yes", "no", "no"}},
	{name: "cooling override refuses an otherwise ready check",
		actions: list(choose(cond("cooldown", `{"name":"test","global_s":30}`))),
		options: runOptions{overrides: autocore.Overrides{"actions[0]": "cooling"}}, lines: []string{"no"}},
	{name: "cooling override reports the full window as time left",
		actions: list(act("if", `{"condition":`+cond("cooldown", `{"name":"test","global_s":30}`)+`,"else":`+list(chat("{cooldown:left}"))+`}`)),
		options: runOptions{overrides: autocore.Overrides{"actions[0]": "cooling"}}, lines: []string{"30s"}},
	{name: "cooldown expires on the logical clock",
		actions: list(choose(cond("cooldown", `{"name":"test","global_s":1}`)), act("delay", `{"ms":1000}`), choose(cond("cooldown", `{"name":"test","global_s":1}`))),
		lines:   []string{"yes", "yes"}},
	{name: "named cooldown extends only a running window",
		actions: list(choose(cond("cooldown", `{"name":"timer","global_s":60}`)), act("cooldown_add", `{"name":"timer","seconds":30}`), chat("{cooldown:left}")),
		lines:   []string{"yes", "1m 30s"}},
	{name: "cooling branch reports current time left",
		actions: list(choose(cond("cooldown", `{"name":"timer","global_s":60}`)), act("delay", `{"ms":5000}`),
			act("if", `{"condition":`+cond("cooldown", `{"name":"timer","global_s":60}`)+`,"else":`+list(chat("{cooldown:left}"))+`}`)),
		lines: []string{"yes", "55s"}},
	{name: "reset preserves unnamed cooldowns with names that could collide",
		actions: list(loopOf("2", list(choose(cond("cooldown", `{"global_s":60}`)), choose(cond("cooldown", `{"user_s":60}`)),
			act("cooldown_reset", `{"name":"global"}`), act("cooldown_reset", `{"name":"viewer"}`)))),
		lines: []string{"yes", "yes", "no", "no"}},
	{name: "reset clears a named cooldown",
		actions: list(choose(cond("cooldown", `{"name":"timer","global_s":60}`)), act("cooldown_reset", `{"name":"timer"}`), choose(cond("cooldown", `{"name":"timer","global_s":60}`))),
		lines:   []string{"yes", "yes"}},
	{name: "countdown starts and extends with time left",
		actions: list(act("countdown_start", `{"name":"timer","seconds":60}`), act("delay", `{"ms":5000}`),
			act("countdown_add", `{"name":"timer","seconds":10}`), chat("{countdown:left}")),
		lines: []string{"1m 5s"}},
	{name: "countdown add skips a countdown that is not running",
		actions: list(act("countdown_add", `{"name":"timer","seconds":10}`), chat("[{countdown:left}]")),
		lines:   []string{"[]"}},
	{name: "stop countdown removes a seeded timer and fails when repeated",
		actions: list(act("countdown_stop", `{"name":"subathon"}`), act("countdown_stop", `{"name":"subathon"}`)),
		options: runOptions{scenario: seeded(autocore.StateSeed{Countdowns: map[string]int64{"subathon": 60000}})},
		effects: []wantEffect{{status: "ok"}, {status: "failed"}}},
}

func TestRehearseRuns(t *testing.T) {
	var cases []runCase
	for _, group := range [][]runCase{scheduleCases, localStateCases, storedStateCases, timerCases} {
		cases = append(cases, group...)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := execute(t, tc.actions, tc.options)
			lines, times := sayings(result)
			assert.Equal(t, tc.lines, lines)
			if tc.times != nil {
				assert.Equal(t, tc.times, times)
			}
			assertEffects(t, result, tc.effects)
			assert.Len(t, eventKeys(result), len(result.Events))
		})
	}
}

func eventKeys(result autocore.Result) map[string]bool {
	keys := map[string]bool{}
	for _, event := range result.Events {
		keys[event.Key] = true
	}
	return keys
}

func assertEffects(t *testing.T, result autocore.Result, want []wantEffect) {
	t.Helper()
	if want == nil {
		return
	}
	got := eventsOf(result, autocore.KindEffect)
	require.Len(t, got, len(want))
	for i, effect := range want {
		assert.Equal(t, cmp.Or(effect.status, got[i].Status), got[i].Status)
		assert.Equal(t, cmp.Or(effect.port, got[i].Port), got[i].Port)
		assert.Equal(t, cmp.Or(effect.code, got[i].Detail["code"]), got[i].Detail["code"])
	}
}

func TestStopEndsOnlyItsLane(t *testing.T) {
	stopped := list(chat("before"), act("stop", `{}`), chat("unreachable"))
	cases := []struct {
		name    string
		actions string
		lane    []int
		lines   []string
	}{
		{"whole run", stopped, []int{}, []string{"before"}},
		{"parallel lane", list(fork(stopped, list(chat("sibling"))), chat("after")), []int{0}, []string{"before", "sibling", "after"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := execute(t, tc.actions, runOptions{})
			skips := eventsOf(result, autocore.KindSkip)
			require.Len(t, skips, 1)
			assert.Equal(t, "stopped", skips[0].Detail["code"])
			assert.Equal(t, tc.lane, skips[0].Lane)
			lines, _ := sayings(result)
			assert.Equal(t, tc.lines, lines)
		})
	}
}

func TestRandomPickHonoursOverride(t *testing.T) {
	branches := `{"branches":[{"weight":1,"actions":` + list(chat("first")) + `},{"weight":2,"actions":` + list(chat("second")) + `}]}`
	cases := []struct{ override, path, text string }{{"", "1", "first"}, {"2", "2", "second"}, {"5", "1", "first"}}
	for _, tc := range cases {
		t.Run("override "+tc.override, func(t *testing.T) {
			overrides := autocore.Overrides{}
			if tc.override != "" {
				overrides["actions[0].path"] = tc.override
			}
			result := execute(t, list(act("random_pick", branches), chat("after")), runOptions{overrides: overrides})
			row := result.Events[1]
			assert.Equal(t, "p"+tc.path, row.Port)
			assert.Equal(t, map[string]string{"path": tc.path, "random": "1"}, row.Detail)
			lines, _ := sayings(result)
			assert.Equal(t, []string{tc.text, "after"}, lines)
		})
	}
}

func TestRoleRequirements(t *testing.T) {
	cases := []struct{ role, level, want string }{
		{"viewer", "sub", "no"}, {"sub", "sub", "yes"}, {"sub", "everyone", "yes"}, {"vip", "mod", "no"},
		{"lead_mod", "mod", "yes"}, {"mod", "lead_mod", "no"}, {"broadcaster", "lead_mod", "yes"},
	}
	for _, tc := range cases {
		t.Run(tc.role+" requires "+tc.level, func(t *testing.T) {
			scenario := func(s *autocore.Scenario) { s.Role = tc.role }
			result := execute(t, list(choose(cond("perm", fmt.Sprintf(`{"level":%q}`, tc.level)))), runOptions{scenario: scenario})
			lines, _ := sayings(result)
			assert.Equal(t, []string{tc.want}, lines)
		})
	}
}

type conditionCase struct {
	condition string
	scenario  func(*autocore.Scenario)
	overrides autocore.Overrides
	want      string
}

func withUser(user, id string) func(*autocore.Scenario) {
	return func(s *autocore.Scenario) { s.User, s.UserID = user, id }
}

func withMessage(message string) func(*autocore.Scenario) {
	return func(s *autocore.Scenario) { s.Message = message }
}

func withGame(game string) func(*autocore.Scenario) {
	return func(s *autocore.Scenario) { s.Game = game }
}

var conditionCases = []conditionCase{
	{condition: cond("users", `{"allow_ids":["40000001"]}`), want: "yes"},
	{condition: cond("users", `{"allow_ids":["40000002"]}`), want: "no"},
	{condition: cond("users", `{"deny_ids":["40000001"]}`), want: "no"},
	{condition: cond("users", `{"allow":["alice"]}`), scenario: withUser("Alice", "40000001"), want: "yes"},
	{condition: cond("users", `{"allow":["alice"]}`), scenario: withUser("Bob", "40000001"), want: "no"},
	{condition: cond("users", `{"deny":["alice"],"allow_ids":["42"]}`), scenario: withUser("Alice", "42"), want: "no"},
	{condition: cond("users", `{"allow_ids":["00042"]}`), scenario: withUser("PrincessBarney", "42"), want: "yes"},
	{condition: cond("users", `{"allow_ids":["000"]}`), scenario: withUser("PrincessBarney", "0"), want: "no"},
	{condition: cond("compare", `{"left":"9","op":"gte","right":"10"}`), want: "no"},
	{condition: cond("compare", `{"left":"{args}","op":"contains","right":"@Lotti"}`), want: "yes"},
	{condition: cond("compare", `{"left":"{local:missing}","op":"eq","right":""}`), want: "yes"},
	{condition: cond("compare", `{"left":"HYPE train","op":"starts","right":"hype","ignore_case":true}`), want: "yes"},
	{condition: cond("compare", `{"left":"HYPE train","op":"starts","right":"hype"}`), want: "no"},
	{condition: cond("var", `{"scope":"channel","name":"score","op":"eq","value":"01"}`), want: "yes"},
	{condition: cond("var", `{"scope":"channel","name":"absent","op":"exists"}`), want: "no"},
	{condition: cond("var", `{"scope":"channel","name":"word","op":"lt","value":"z"}`), want: "yes"},
	{condition: cond("var", `{"scope":"channel","name":"score","op":"not_exists"}`), want: "no"},
	{condition: cond("var", `{"scope":"channel","name":"score","op":"starts","value":"1"}`), want: "yes"},
	{condition: cond("var", `{"name":"score","op":"exists"}`), want: "no"},
	{condition: cond("live", `{"state":"offline"}`), want: "no"},
	{condition: cond("chance", `{"percent":50}`), overrides: autocore.Overrides{"actions[0]": "no"}, want: "no"},
	{condition: cond("chance", `{"percent":50}`), want: "yes"},
	{condition: cond("chance", `{"percent":100}`), overrides: autocore.Overrides{"actions[0]": "no"}, want: "yes"},
	{condition: cond("chance", `{"percent":0}`), overrides: autocore.Overrides{"actions[0]": "yes"}, want: "no"},
	{condition: cond("arg_regex", `{"pattern":"^[0-9]+$"}`), scenario: withMessage("!hello 42"), want: "yes"},
	{condition: cond("arg_regex", `{"pattern":"^[0-9]+$"}`), scenario: withMessage("!hello x"), want: "no"},
	{condition: cond("arg_regex", `{"pattern":"["}`), want: "no"},
	{condition: cond("category", `{"allow":["minecraft"]}`), scenario: withGame("Minecraft"), want: "yes"},
	{condition: cond("category", `{"deny":["minecraft"],"allow":["Minecraft"]}`), scenario: withGame("Minecraft"), want: "no"},
	{condition: cond("category", `{"allow":["minecraft"]}`), want: "yes"},
	{condition: cond("category", `{"allow":["minecraft"]}`), overrides: autocore.Overrides{"actions[0]": "no"}, want: "no"},
	{condition: cond("follow", `{"min_days":0}`), want: "yes"},
	{condition: cond("follow", `{"min_days":30}`), want: "yes"},
	{condition: cond("follow", `{"min_days":30}`), overrides: autocore.Overrides{"actions[0]": "no"}, want: "no"},
	{condition: cond("follow", `{"min_days":30}`), scenario: withUser("", ""), want: "no"},
	{condition: cond("account_age", `{"min_days":7}`), want: "yes"},
	{condition: cond("account_age", `{"min_days":7}`), overrides: autocore.Overrides{"actions[0]": "no"}, want: "no"},
	{condition: cond("account_age", `{"min_days":7}`), scenario: withUser("", ""), overrides: autocore.Overrides{"actions[0]": "yes"}, want: "no"},
}

func TestRehearseConditions(t *testing.T) {
	for _, tc := range conditionCases {
		t.Run(fmt.Sprintf("%s %v %v", tc.condition, tc.overrides, tc.want), func(t *testing.T) {
			seed := seeded(autocore.StateSeed{ChannelVars: map[string]string{"score": "1", "word": "a"}})
			result := execute(t, list(choose(tc.condition)), runOptions{overrides: tc.overrides, scenario: func(s *autocore.Scenario) {
				seed(s)
				if tc.scenario != nil {
					tc.scenario(s)
				}
			}})
			require.NotEmpty(t, eventsOf(result, autocore.KindCheck))
			lines, _ := sayings(result)
			assert.Equal(t, []string{tc.want}, lines)
		})
	}
}

func TestUnfinishedUserListNeedsSetup(t *testing.T) {
	result := execute(t, list(choose(cond("users", `{"allow":["_setup_required"]}`))), runOptions{scenario: withUser("_setup_required", "42")})
	checks := eventsOf(result, autocore.KindCheck)
	require.Len(t, checks, 1)
	assert.Equal(t, map[string]string{"type": "users", "code": "setup_required"}, checks[0].Detail)
	lines, _ := sayings(result)
	assert.Equal(t, []string{"no"}, lines)
}

func TestRootConditionOrdering(t *testing.T) {
	unnamed := cond("cooldown", `{"global_s":30}`)
	result := execute(t, "[]", runOptions{
		conditions: list(unnamed, cond("chance", `{"percent":50}`)),
		overrides:  autocore.Overrides{"conditions[1]": "no"},
	})
	assert.False(t, result.Starts)
	require.NotNil(t, result.Reason)
	assert.Equal(t, "condition_failed", result.Reason.Reason)
	assert.Equal(t, "conditions[1]", result.Reason.Values["path"])
	assert.Len(t, eventsOf(result, autocore.KindCheck), 1)
}

func TestUnnamedCooldownOrdinals(t *testing.T) {
	unnamed := func(seconds int) string { return cond("cooldown", fmt.Sprintf(`{"global_s":%d}`, seconds)) }
	actions := list(
		act("if", `{"condition":`+unnamed(5)+`,"then":`+list(choose(unnamed(5)))+`,"else":`+list(choose(unnamed(5)))+`}`),
		choose(unnamed(5)))
	result := execute(t, actions, runOptions{
		conditions: list(unnamed(30)),
		scenario:   seeded(autocore.StateSeed{Cooldowns: map[string]int64{"global:2": 30000, "global:4": 30000}}),
	})
	var states []string
	for _, event := range eventsOf(result, autocore.KindCheck) {
		states = append(states, event.Status)
	}
	assert.Equal(t, []string{"yes", "yes", "no", "no"}, states)
}

func TestLimitsStopRunawayLoops(t *testing.T) {
	cases := map[string]struct{ body, code string }{
		"effects": {chat("hi"), "max_actions"},
		"visits":  {`{"type":"chat","enabled":false,"params":{"text":"never"}}`, "max_steps"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			result := execute(t, list(loopOf("100", list(loopOf("100", list(tc.body))))), runOptions{})
			var codes []string
			for _, skip := range eventsOf(result, autocore.KindSkip) {
				if skip.Status == autocore.StatusFailed {
					codes = append(codes, skip.Detail["code"])
				}
			}
			assert.Equal(t, []string{tc.code}, codes)
		})
	}
}

func TestDelayBudget(t *testing.T) {
	result := execute(t, list(act("delay", `{"ms":40000}`), act("delay", `{"ms":40000}`), chat("late")), runOptions{})
	waits := eventsOf(result, autocore.KindWait)
	require.Len(t, waits, 2)
	assert.Equal(t, autocore.StatusFailed, waits[1].Status)
	assert.Equal(t, map[string]string{"code": "delay_budget"}, waits[1].Detail)
	assert.Empty(t, eventsOf(result, autocore.KindSkip))
}

func TestLoopStartReportsItsTimesOnce(t *testing.T) {
	result := execute(t, list(loopOf("3", list(chat("x")))), runOptions{})
	var times []string
	for _, event := range eventsOf(result, autocore.KindLoop) {
		times = append(times, event.Detail["times"])
	}
	assert.Equal(t, []string{"3", ""}, times)
}

func TestLightsHoldRestores(t *testing.T) {
	lights := act("lights", `{"device":"AA:BB","sku":"H6001","device_name":"Desk","mode":"on","any_time":true,"hold_s":5,"extra_lights":["CC:DD/H6002"]}`)
	result := execute(t, list(fork(list(lights), list(chat("sibling"))), chat("after")), runOptions{})
	restores := eventsOf(result, autocore.KindLightsRestore)
	require.Len(t, restores, 1)
	assert.Equal(t, int64(5000), restores[0].AtMs)
	assert.Equal(t, map[string]string{"count": "2", "device_name": "Desk"}, restores[0].Detail)
	assert.Equal(t, []int{0}, restores[0].Lane)
	assert.Equal(t, "actions[0].params.branches[0].actions[0]", restores[0].Path)
}

func TestLightsWithoutHoldNeverRestore(t *testing.T) {
	lights := act("lights", `{"device":"AA:BB","sku":"H6001","mode":"on","any_time":true}`)
	result := execute(t, list(lights), runOptions{})
	assert.Empty(t, eventsOf(result, autocore.KindLightsRestore))
}

func TestSayStylesAndLineLimit(t *testing.T) {
	text := "/announceblue hi\n/shoutout @Ana thanks\n/pin note\nplain\nfive\nsix"
	result := execute(t, list(act("chat", fmt.Sprintf(`{"text":%q}`, text))), runOptions{})
	events := eventsOf(result, autocore.KindSay)
	require.Len(t, events, 1)
	assert.Equal(t, []string{"hi", "thanks", "note", "plain", "five"}, events[0].Lines)
	assert.Equal(t, []autocore.LineStyle{
		{Mode: "announce", Color: "blue"}, {Mode: "shoutout", Target: "Ana"}, {Mode: "pin"}, {Mode: "chat"}, {Mode: "chat"},
	}, events[0].LineStyles)
}

func TestRehearseJSONRoundTrip(t *testing.T) {
	raw := `{"definition":{"version":1,"trigger":` + helloTrigger + `,"conditions":[],"actions":` + list(chat("Hi {user}!")) + `}}`
	var request automationsrpc.RehearseRequest
	require.NoError(t, codec.Unmarshal([]byte(raw), &request))
	result := engine.Rehearse(request.Definition, autocore.DefaultScenario(request.Definition), request.Overrides, autocore.Options{Locale: request.Locale})
	assert.True(t, result.Starts)
	lines, _ := sayings(result)
	assert.Equal(t, []string{"Hi PrincessBarney!"}, lines)
	assert.Empty(t, result.Issues)
}

func eventTrigger(kind kindName, filters string) string {
	return fmt.Sprintf(`{"type":"event","params":{"kind":%q,"filters":%s}}`, kind, filters)
}

func TestFailedTriggersExplainThemselves(t *testing.T) {
	cases := []struct {
		name     string
		trigger  string
		scenario func(*autocore.Scenario)
		reason   string
	}{
		{"other message", helloTrigger, withMessage("!other"), "trigger_message"},
		{"empty name", `{"type":"command","params":{"name":""}}`, withMessage(""), "no_name"},
		{"empty regex name", `{"type":"command","params":{"name":"","match":"regex"}}`, withMessage("anything"), "no_name"},
		{"other reward", `{"type":"reward","params":{"reward_id":"r"}}`, func(s *autocore.Scenario) { s.RewardID = "other" }, "trigger_filter"},
		{"other countdown", `{"type":"countdown","params":{"name":"timer"}}`, func(s *autocore.Scenario) { s.Name = "other" }, "trigger_filter"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			def := definitionOf(t, definitionParts{tc.trigger, "[]", list(chat("never"))})
			scenario := autocore.DefaultScenario(def)
			tc.scenario(&scenario)
			result := engine.Rehearse(def, scenario, nil, autocore.Options{})
			assert.False(t, result.Starts)
			require.NotNil(t, result.Reason)
			assert.Equal(t, tc.reason, result.Reason.Reason)
			assert.Empty(t, result.Events)
		})
	}
}

func TestScenarioTokensExpand(t *testing.T) {
	cases := []struct {
		name     string
		trigger  string
		scenario func(*autocore.Scenario)
		text     string
		want     string
	}{
		{"gift totals", eventTrigger("channel.subscription.gift", `{}`), func(s *autocore.Scenario) { s.Total, s.GiftCount = num(20), num(6) },
			"{event.total}/{event.amount}", "20/6"},
		{"resub message", eventTrigger("channel.subscription.message", `{}`), func(s *autocore.Scenario) { s.Streak, s.Message = num(4), "Hello again!" },
			"{event.streak}/{event.message}", "4/Hello again!"},
		{"command args", helloTrigger, withMessage("!hello hi"), "{args}/{event.message}", "hi/"},
		{"reward", `{"type":"reward","params":{"reward_id":"r"}}`, func(s *autocore.Scenario) { s.Reward, s.Cost = "Highlight", num(100) },
			"{event.reward}/{event.cost}", "Highlight/100"},
		{"stream online", eventTrigger("stream.online", `{}`), func(s *autocore.Scenario) { s.Title, s.Category = "Speedrun", "Minecraft" },
			"{event.title}/{event.category}", "Speedrun/Minecraft"},
		{"ad break", eventTrigger("channel.ad_break.begin", `{}`), func(s *autocore.Scenario) { s.Seconds, s.Automatic = num(120), flag(false) },
			"{event.seconds}/{event.automatic}", "120/false"},
		{"manual", `{"type":"manual"}`, func(s *autocore.Scenario) { s.Args, s.Live = "one two", false }, "{args}/{2}", "one two/two"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			def := definitionOf(t, definitionParts{tc.trigger, "[]", list(chat(tc.text))})
			scenario := autocore.DefaultScenario(def)
			tc.scenario(&scenario)
			lines, _ := sayings(engine.Rehearse(def, scenario, nil, autocore.Options{}))
			assert.Equal(t, []string{tc.want}, lines)
		})
	}
}

func TestTriggerIdentity(t *testing.T) {
	cases := []struct {
		name     string
		trigger  string
		scenario func(*autocore.Scenario)
		level    string
		want     []string
	}{
		{"command keeps the viewer", helloTrigger, func(s *autocore.Scenario) { s.Role = "mod" }, "mod", []string{"PrincessBarney/40000001"}},
		{"follow has no role", eventTrigger("channel.follow", `{}`), func(s *autocore.Scenario) { s.Role = "mod" }, "mod", nil},
		{"manual is the broadcaster", `{"type":"manual"}`, func(s *autocore.Scenario) { s.Role = "viewer" }, "broadcaster", []string{"/40000000"}},
		{"anonymous cheer hides the viewer", eventTrigger("channel.cheer", `{}`), func(s *autocore.Scenario) { s.Anonymous = flag(true) }, "everyone", []string{"/"}},
		{"named gifter shows the viewer", eventTrigger("channel.subscription.gift", `{}`), func(s *autocore.Scenario) { s.Anonymous = flag(false) }, "everyone", []string{"PrincessBarney/40000001"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			conditions := list(cond("perm", fmt.Sprintf(`{"level":%q}`, tc.level)))
			def := definitionOf(t, definitionParts{tc.trigger, conditions, list(chat("{user}/{userid}"))})
			scenario := autocore.DefaultScenario(def)
			tc.scenario(&scenario)
			lines, _ := sayings(engine.Rehearse(def, scenario, nil, autocore.Options{}))
			assert.Equal(t, tc.want, lines)
		})
	}
}

type detailCase struct {
	name     string
	actions  string
	scenario func(*autocore.Scenario)
	want     map[string]string
}

var detailCases = []detailCase{
	{name: "counter", actions: list(act("counter_add", `{"name":"Deaths","amount":2}`)), want: map[string]string{"type": "counter_add", "name": "deaths", "value": "2"}},
	{name: "points", actions: list(act("points_add", `{"who":"viewer","amount":5}`)), scenario: withUser("Ann", "7"), want: map[string]string{"type": "points_add", "login": "ann", "target": "ann", "value": "5"}},
	{name: "math", actions: list(act("math", `{"expression":"2+3","save_as":"sum"}`)), want: map[string]string{"type": "math", "value": "5", "expression": "2+3"}},
	{name: "chat mode", actions: list(act("chat_mode", `{"mode":"slow","on":true,"value":0}`)), want: map[string]string{"type": "chat_mode", "value": "30", "mode": "slow"}},
	{name: "countdown", actions: list(act("countdown_start", `{"name":"Brb","seconds":90}`), act("countdown_add", `{"name":"brb","seconds":30}`)), want: map[string]string{"type": "countdown_add", "name": "brb", "left": "120"}},
	{name: "poll", actions: list(act("poll", `{"title":"t","choices":["a"," b ","c"],"seconds":30}`)), want: map[string]string{"type": "poll", "choices": "a\nb\nc"}},
	{name: "lights", actions: list(act("lights", `{"device":"AA","sku":"H","mode":"on","any_time":true,"extra_lights":["CC/H"]}`)), want: map[string]string{"type": "lights", "count": "2"}},
}

func TestRehearseEffectsReportTheirDetail(t *testing.T) {
	for _, c := range detailCases {
		t.Run(c.name, func(t *testing.T) {
			result := execute(t, c.actions, runOptions{scenario: c.scenario})
			effects := eventsOf(result, autocore.KindEffect)
			require.NotEmpty(t, effects)
			got := effects[len(effects)-1].Detail
			for key, value := range c.want {
				assert.Equal(t, value, got[key], key)
			}
		})
	}
}

func TestRehearseReportsUnresolvedTokens(t *testing.T) {
	result := execute(t, list(chat("{bogus} hi"), act("math", `{"expression":"1","save_as":"n"}`)), runOptions{})
	says := eventsOf(result, autocore.KindSay)
	require.Len(t, says, 1)
	assert.Equal(t, "bogus", says[0].Detail["missing"])
	effects := eventsOf(result, autocore.KindEffect)
	require.Len(t, effects, 1)
	assert.NotContains(t, effects[0].Detail, "missing")
}
