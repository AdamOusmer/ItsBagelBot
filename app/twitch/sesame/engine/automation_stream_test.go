// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"strings"
	"testing"

	"ItsBagelBot/internal/domain/automation"
	automationrpc "ItsBagelBot/internal/domain/rpc/automation"
	"ItsBagelBot/internal/moderation"
	"ItsBagelBot/pkg/tmpl"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAutomationStreamControlActions(t *testing.T) {
	args := map[string]string{"a": "Target"}
	cases := []struct {
		name   string
		action automation.Action
		want   string
	}{
		{"poll", act("poll", obj{"title": "Best {arg:a}", "choices": []string{"x", "y"}, "seconds": 60, "points_per_vote": 100}), `poll_create {"title":"Best Target","choices":["x","y"],"duration":60,"channel_points_per_vote":100}`},
		{"poll end terminate", act("poll_end", obj{"status": "terminate"}), `poll_end {"status":"TERMINATED"}`},
		{"poll end archive", act("poll_end", obj{"status": "archive"}), `poll_end {"status":"ARCHIVED"}`},
		{"prediction", act("prediction", obj{"title": "Win?", "outcomes": []string{"yes", "no"}, "seconds": 120}), `prediction_create {"title":"Win?","outcomes":["yes","no"],"window":120}`},
		{"prediction lock", act("prediction_end", obj{"status": "lock"}), `prediction_end {"status":"LOCKED"}`},
		{"prediction cancel", act("prediction_end", obj{"status": "cancel", "winner": 3}), `prediction_end {"status":"CANCELED"}`},
		{"prediction resolve", act("prediction_end", obj{"status": "resolve", "winner": 2}), `prediction_end {"status":"RESOLVED","winner":2}`},
		{"prediction resolve by name", act("prediction_end", obj{"status": "resolve", "outcome": " {arg:a} "}), `prediction_end {"status":"RESOLVED","outcome":"Target"}`},
		{"raid", act("raid", obj{"login": "@{arg:a}"}), `raid_start to=target target_user_id=99 {}`},
		{"raid cancel", act("raid_cancel", obj{}), `raid_cancel {}`},
		{"mod add", act("mod", obj{"login": "Target", "on": true}), `mod_add to=target {}`},
		{"mod remove", act("mod", obj{"login": "Target", "on": false}), `mod_remove to=target {}`},
		{"vip add", act("vip", obj{"login": "target", "on": true}), `vip_add to=target {}`},
		{"vip remove", act("vip", obj{"login": "target", "on": false}), `vip_remove to=target {}`},
		{"slow on", act("chat_mode", obj{"mode": "slow", "on": true, "value": 30}), `chat_settings {"mode":"slow","enabled":true,"duration":30}`},
		{"slow on with a legacy default", act("chat_mode", obj{"mode": "slow", "on": true, "value": 0}), `chat_settings {"mode":"slow","enabled":true,"duration":30}`},
		{"followers on", act("chat_mode", obj{"mode": "followers", "on": true, "value": 10}), `chat_settings {"mode":"follower","enabled":true,"duration":10}`},
		{"emote off", act("chat_mode", obj{"mode": "emote_only", "on": false, "value": 5}), `chat_settings {"mode":"emote","enabled":false}`},
		{"subscribers on", act("chat_mode", obj{"mode": "subscribers", "on": true}), `chat_settings {"mode":"subscriber","enabled":true}`},
		{"unique on", act("chat_mode", obj{"mode": "unique", "on": true}), `chat_settings {"mode":"unique","enabled":true}`},
		{"chat delay on", act("chat_mode", obj{"mode": "chat_delay", "on": true, "value": 4}), `chat_settings {"mode":"delay","enabled":true,"duration":4}`},
		{"chat delay off", act("chat_mode", obj{"mode": "chat_delay", "on": false, "value": 5}), `chat_settings {"mode":"delay","enabled":false}`},
		{"clear chat", act("clear_chat", obj{}), `clear_chat {}`},
		{"ad snooze", act("ad_snooze", obj{}), `ad_snooze {}`},
		{"whisper", act("whisper", obj{"login": "Target", "text": "hi {arg:a}"}), `whisper to=target {"message":"hi Target"}`},
		{"branded content on", act("branded_content", obj{"on": true}), `branded_content {"enabled":true}`},
		{"branded content off", act("branded_content", obj{"on": false}), `branded_content {"enabled":false}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fx := newAutoFixture(manual("main", tc.action))
			rec := fx.run(t, "main", "req-"+tc.name, args)
			assert.Equal(t, automationrpc.OutcomeOK, rec.Outcome, statuses(rec))
			assert.Equal(t, []string{tc.want}, fx.described(t))
		})
	}
}

func TestAutomationTextIsCheckedAsDelivered(t *testing.T) {
	slur := moderation.EmbeddedLexicon().Terms(moderation.CatHate)[0]
	asked := "chat, " + slur + "?"
	wordAtLimit := func(limit int) string { return strings.Repeat("a", limit-1-len(slur)) + " " + slur + "x" }
	announce := act("announce", obj{"text": "{arg:a}"})
	whisper := act("whisper", obj{"login": "target", "text": "{arg:a}"})
	pollTitle := act("poll", obj{"title": "{arg:a}", "choices": []string{"yes", "no"}, "seconds": 60})
	pollChoice := act("poll", obj{"title": "Pick", "choices": []string{"yes", "{arg:a}"}, "seconds": 60})
	predictionTitle := act("prediction", obj{"title": "{arg:a}", "outcomes": []string{"yes", "no"}, "seconds": 60})
	predictionOutcome := act("prediction", obj{"title": "Pick", "outcomes": []string{"yes", "{arg:a}"}, "seconds": 60})
	cases := []struct {
		name   string
		action automation.Action
		text   string
		status string
		want   []string
	}{
		{"an ordinary long announcement is cut to the limit", announce, strings.Repeat("é", 501), "announce:sent:", []string{`announce {"message":"` + strings.Repeat("é", 500) + `"}`}},
		{"an announcement whose cut text carries floor content is suppressed", announce, wordAtLimit(500), "announce:skipped:empty", nil},
		{"an ordinary long whisper is cut to the limit", whisper, strings.Repeat("é", 501), "whisper:sent:", []string{`whisper to=target {"message":"` + strings.Repeat("é", 500) + `"}`}},
		{"a whisper whose cut text carries floor content is suppressed", whisper, wordAtLimit(500), "whisper:skipped:empty", nil},
		{"an ordinary long poll title is cut to the limit", pollTitle, " " + strings.Repeat("é", 61), "poll:sent:", []string{`poll_create {"title":"` + strings.Repeat("é", 60) + `","choices":["yes","no"],"duration":60}`}},
		{"a poll title carrying floor content is suppressed", pollTitle, asked, "poll:skipped:empty", nil},
		{"a poll title whose cut text carries floor content is suppressed", pollTitle, wordAtLimit(60), "poll:skipped:empty", nil},
		{"an ordinary long poll choice is cut to the limit", pollChoice, strings.Repeat("é", 26), "poll:sent:", []string{`poll_create {"title":"Pick","choices":["yes","` + strings.Repeat("é", 25) + `"],"duration":60}`}},
		{"a poll choice carrying floor content is suppressed", pollChoice, asked, "poll:skipped:empty", nil},
		{"a poll choice whose cut text carries floor content is suppressed", pollChoice, wordAtLimit(25), "poll:skipped:empty", nil},
		{"an ordinary long prediction title is cut to the limit", predictionTitle, " " + strings.Repeat("é", 46), "prediction:sent:", []string{`prediction_create {"title":"` + strings.Repeat("é", 45) + `","outcomes":["yes","no"],"window":60}`}},
		{"a prediction title carrying floor content is suppressed", predictionTitle, asked, "prediction:skipped:empty", nil},
		{"a prediction title whose cut text carries floor content is suppressed", predictionTitle, wordAtLimit(45), "prediction:skipped:empty", nil},
		{"a prediction outcome carrying floor content is suppressed", predictionOutcome, asked, "prediction:skipped:empty", nil},
		{"a prediction outcome whose cut text carries floor content is suppressed", predictionOutcome, wordAtLimit(25), "prediction:skipped:empty", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fx := newAutoFixture(manual("main", tc.action))
			rec := fx.run(t, "main", "req-"+tc.name, map[string]string{"a": tc.text})
			assert.Equal(t, tc.status, statusDetail(rec, 0))
			assert.Equal(t, tc.want, fx.described(t))
		})
	}
}

func TestAutomationStreamActionsSkipWhileOffline(t *testing.T) {
	fx := newAutoFixture(manual("main",
		act("marker", obj{}), act("clip", obj{}),
		act("commercial", obj{"seconds": 30}), act("ad_snooze", obj{}),
	))
	fx.p.live = analyticsLive{}

	rec := fx.run(t, "main", "offline-stream", nil)

	assert.Equal(t, []automationrpc.ActionRecord{
		{Type: "marker", Status: automationrpc.StatusSkipped, Detail: "offline"},
		{Index: 1, Type: "clip", Status: automationrpc.StatusSkipped, Detail: "offline"},
		{Index: 2, Type: "commercial", Status: automationrpc.StatusSkipped, Detail: "offline"},
		{Index: 3, Type: "ad_snooze", Status: automationrpc.StatusSkipped, Detail: "offline"},
	}, rec.Actions)
	assert.Empty(t, fx.pub.snapshot())
}

type noRaidLookup struct{ t *testing.T }

func (l noRaidLookup) ResolveLogin(context.Context, string) (string, bool, error) {
	l.t.Error("raid viewer should use the event ID")
	return "", false, nil
}

func TestProcessAutomationRaidTriggerStreamActions(t *testing.T) {
	cases := []struct {
		name    string
		action  automation.Action
		message []string
		detail  string
	}{
		{"clip options", act("clip", obj{
			"title": "  Highlight with {user}  ", "seconds": 12.5,
			"reply": "{user} clipped {clip:title}: {clip:url}", "quiet": true,
		}), []string{`clip {"title":"Highlight with Raider","clipper":"Raider","duration":12.5,"reply":"Raider clipped {clip:title}: {clip:url}","quiet":true}`}, "clip:sent:"},
		{"raid back", act("raid", obj{"login": "{user}"}), []string{`raid_start to=raider target_user_id=777 {}`}, "raid:sent:"},
		{"raid self", act("raid", obj{"login": "my_channel"}), nil, "raid:failed:self_target"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			const kind = "channel.raid"
			a := testAutomation("t", "event", obj{"kind": kind})
			a.Definition.Actions = []automation.Action{tc.action}
			fx := autoFixture{pub: &fakePublisher{}}
			p, runs := autoRig{automations: []automation.Automation{a}, pub: fx.pub, accounts: noRaidLookup{t}}.pipeline()
			if tc.detail == "raid:failed:self_target" {
				p.accounts = autoAccounts{"my_channel": "123"}
			}

			process(t, p, eventEnv(kind, `{"from_broadcaster_user_id":"777","from_broadcaster_user_login":"raider","from_broadcaster_user_name":"Raider","viewers":42}`))

			require.Len(t, runs.recs, 1)
			assert.Equal(t, []string{"0:" + tc.detail}, statuses(runs.recs[0]))
			assert.Equal(t, tc.message, fx.described(t))
		})
	}
}

func TestAutomationClipReplyLeavesOnlyTheOwnersTokens(t *testing.T) {
	const typed = "!hi {choice:/announce hi}"
	cases := []struct{ reply, line, want string }{
		{"{args} {clip:url}", typed, tmpl.LiteralBrace + "choice:/announce hi} {clip:url}"},
		{"{args}", typed, tmpl.LiteralBrace + "choice:/announce hi}"},
		{"{args|nobody} {clip:title|a clip}", "!hi", "nobody {clip:title|a clip}"},
		{" {choice:/pin go,/pin go} {clip:url} ", "!hi", "/pin go {clip:url}"},
	}
	for _, tc := range cases {
		t.Run(tc.reply, func(t *testing.T) {
			want := `clip {"clipper":"Viewer","reply":"` + tc.want + `"}`
			assert.Equal(t, []string{want}, expandedAction(t, act("clip", obj{"reply": tc.reply}), tc.line))
		})
	}
}

func TestAutomationExpandsContestChoices(t *testing.T) {
	cases := []struct {
		name    string
		action  automation.Action
		outcome string
		status  string
		want    []string
	}{
		{
			"poll loses a required choice", act("poll", obj{"title": "Best?", "choices": []string{"{args}", "no"}, "seconds": 60}),
			automationrpc.OutcomeFailed, "poll:failed:too_few_choices", nil,
		},
		{
			"poll trims and drops blank choices", act("poll", obj{"title": "Best?", "choices": []string{" a ", "b", ""}, "seconds": 60}),
			automationrpc.OutcomeOK, "poll:sent:", []string{`poll_create {"title":"Best?","choices":["a","b"],"duration":60}`},
		},
		{
			"prediction loses a required outcome", act("prediction", obj{"title": "Win?", "outcomes": []string{"{args}", "no"}, "seconds": 1}),
			automationrpc.OutcomeFailed, "prediction:failed:too_few_choices", nil,
		},
		{
			"prediction trims and drops blank outcomes", act("prediction", obj{"title": "Win?", "outcomes": []string{" a ", "b", ""}, "seconds": 1}),
			automationrpc.OutcomeOK, "prediction:sent:", []string{`prediction_create {"title":"Win?","outcomes":["a","b"],"window":1}`},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fx := newAutoFixture(manual("main", tc.action))
			rec := fx.run(t, "main", "req-"+tc.name, nil)
			assert.Equal(t, tc.outcome, rec.Outcome)
			assert.Equal(t, tc.status, statusDetail(rec, 0))
			assert.Equal(t, tc.want, fx.described(t))
		})
	}
}

func TestAutomationStreamControlLoginRequired(t *testing.T) {
	cases := map[string]obj{
		"raid":    {"login": "{arg:missing}"},
		"mod":     {"login": "{arg:missing}", "on": true},
		"vip":     {"login": "{arg:missing}", "on": true},
		"whisper": {"login": "{arg:missing}", "text": "x"},
	}
	for typ, params := range cases {
		t.Run(typ, func(t *testing.T) {
			fx := newAutoFixture(manual("main", act(typ, params)))
			rec := fx.run(t, "main", "req-"+typ, nil)
			assert.Equal(t, automationrpc.OutcomeFailed, rec.Outcome)
			assert.Equal(t, typ+":failed:empty_login", statusDetail(rec, 0))
			assert.Empty(t, fx.pub.snapshot())
		})
	}
}

func statusDetail(rec automationrpc.RunRecord, i int) string {
	return rec.Actions[i].Type + ":" + rec.Actions[i].Status + ":" + rec.Actions[i].Detail
}

func TestProcessAutomationUnbanResolveUsesRequestID(t *testing.T) {
	cases := []struct {
		name   string
		params obj
		event  string
		want   []string
		run    string
	}{
		{"approve", obj{"status": "approve", "resolution": "welcome back"}, `{"id":"req-9"}`, []string{`unban_resolve {"request_id":"req-9","status":"approved","resolution":"welcome back"}`}, "t:ok"},
		{"deny", obj{"status": "deny"}, `{"id":"req-9"}`, []string{`unban_resolve {"request_id":"req-9","status":"denied"}`}, "t:ok"},
		{"no request", obj{"status": "deny"}, `{}`, nil, "t:failed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pub := &fakePublisher{}
			a := testAutomation("t", "event", map[string]any{"kind": "channel.unban_request.create"})
			a.Definition.Actions = []automation.Action{act("unban_resolve", tc.params)}
			p, runs := autoRig{automations: []automation.Automation{a}, pub: pub}.pipeline()
			process(t, p, eventEnv("channel.unban_request.create", tc.event))
			assert.Equal(t, []string{tc.run}, runs.summary())
			var got []string
			for _, c := range pub.snapshot() {
				got = append(got, describe(c.msg))
			}
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestProcessAutomationModeratorActionsHonorPermCondition(t *testing.T) {
	a := command("!lock", map[string]any{}, cond("perm", map[string]any{"level": "lead_mod"}))
	a.Definition.Actions = []automation.Action{act("raid", obj{"login": "target"})}
	cases := []struct {
		name  string
		badge string
		want  string
	}{
		{"moderator below lead moderator", "moderator", "!lock:skipped:condition:0:perm"},
		{"regular chatter", "", "!lock:skipped:condition:0:perm"},
		{"broadcaster", "broadcaster", "!lock:ok"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, runs := autoRig{automations: []automation.Automation{a}, accounts: autoAccounts{"target": "99"}}.pipeline()
			process(t, p, chatEnv("!lock", tc.badge))
			assert.Equal(t, []string{tc.want}, runs.summary())
		})
	}
}
