// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"reflect"
	"testing"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/pkg/codec"
)

func flChatAction(text string) domain.Action {
	p, _ := codec.Marshal(domain.TextAction{Text: text})
	return domain.Action{Type: "chat", Params: codec.RawMessage(p)}
}

func flCommandDef(conditions []domain.Condition, actions []domain.Action) Definition {
	p, _ := codec.Marshal(map[string]any{"name": "!hug"})
	if actions == nil {
		actions = []domain.Action{flChatAction("hi")}
	}
	return Definition{
		Version:    1,
		Trigger:    domain.Trigger{Type: "command", Params: codec.RawMessage(p)},
		Conditions: conditions, Actions: actions,
	}
}

func flEventDef(kind string, filters map[string]string, conditions []domain.Condition, actions []domain.Action) Definition {
	params := map[string]any{"kind": kind}
	if filters != nil {
		params["filters"] = filters
	}
	p, _ := codec.Marshal(params)
	if actions == nil {
		actions = []domain.Action{flChatAction("hi")}
	}
	return Definition{
		Version:    1,
		Trigger:    domain.Trigger{Type: "event", Params: codec.RawMessage(p)},
		Conditions: conditions, Actions: actions,
	}
}

func flPermCond(level string) domain.Condition {
	p, _ := codec.Marshal(domain.PermCondition{Level: level})
	return domain.Condition{Type: "perm", Params: codec.RawMessage(p)}
}

func flCooldownCond(c domain.CooldownCondition) domain.Condition {
	p, _ := codec.Marshal(c)
	return domain.Condition{Type: "cooldown", Params: codec.RawMessage(p)}
}

func flRawCond(typ string, params map[string]any) domain.Condition {
	p, _ := codec.Marshal(params)
	return domain.Condition{Type: typ, Params: codec.RawMessage(p)}
}

func flRawAction(typ string, params map[string]any) domain.Action {
	p, _ := codec.Marshal(params)
	return domain.Action{Type: typ, Params: codec.RawMessage(p)}
}

var flSimpleCommand = SimpleCommand{Name: "hug", Aliases: []string{"cuddle"}, Response: "hi", Perm: "mod", Cooldown: 30, UserCooldown: 5}

func TestClassifyFlowCommand(t *testing.T) {
	def := flCommandDef([]domain.Condition{flPermCond("vip"), flCooldownCond(domain.CooldownCondition{GlobalS: 10}), flCooldownCond(domain.CooldownCondition{UserS: 4})}, nil)
	got := ClassifyFlow(def)
	want := FlowLayer{Layer: "command", Command: SimpleCommand{Name: "hug", Aliases: []string{}, Response: "hi", Perm: "vip", Cooldown: 10, UserCooldown: 4}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v want %+v", got, want)
	}
}

func TestClassifyFlowCooldownExactlyOneDayStaysCommand(t *testing.T) {
	def := flCommandDef([]domain.Condition{flCooldownCond(domain.CooldownCondition{GlobalS: 86400})}, nil)
	if got := ClassifyFlow(def).Layer; got != "command" {
		t.Fatalf("got %q want command", got)
	}
}

func TestClassifyFlowStoredCommandRoundTrips(t *testing.T) {
	def := CommandDefinition(flSimpleCommand)
	if issues := domain.Validate(def); len(issues) != 0 {
		t.Fatalf("issues: %+v", issues)
	}
	got := ClassifyFlow(def)
	want := FlowLayer{Layer: "command", Command: flSimpleCommand}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v want %+v", got, want)
	}
}

func TestClassifyFlowCommandAutomationCases(t *testing.T) {
	chat := flChatAction("hi")
	cases := map[string]Definition{
		"another condition":            flCommandDef([]domain.Condition{flRawCond("chance", map[string]any{"percent": 50})}, nil),
		"two roles":                    flCommandDef([]domain.Condition{flPermCond("vip"), flPermCond("mod")}, nil),
		"two global cooldowns":         flCommandDef([]domain.Condition{flCooldownCond(domain.CooldownCondition{GlobalS: 1}), flCooldownCond(domain.CooldownCondition{GlobalS: 2})}, nil),
		"a global cooldown over a day": flCommandDef([]domain.Condition{flCooldownCond(domain.CooldownCondition{GlobalS: 86401})}, nil),
		"a viewer cooldown over a day": flCommandDef([]domain.Condition{flCooldownCond(domain.CooldownCondition{UserS: 86401})}, nil),
		"two lines":                    flCommandDef(nil, []domain.Action{chat, chat}),
		"another action":               flCommandDef(nil, []domain.Action{flRawAction("points_add", map[string]any{"amount": 1})}),
		"a disabled line": func() Definition {
			disabled := false
			a := chat
			a.Enabled = &disabled
			return flCommandDef(nil, []domain.Action{a})
		}(),
		"a nested if": flCommandDef(nil, []domain.Action{flRawAction("if", map[string]any{
			"condition": map[string]any{"type": "chance", "params": map[string]any{"percent": 1}},
			"then":      []any{map[string]any{"type": "chat", "params": map[string]any{"text": "hi"}}},
		})}),
	}
	for name, def := range cases {
		t.Run(name, func(t *testing.T) {
			if got := ClassifyFlow(def).Layer; got != "automation" {
				t.Fatalf("%s: got %q want automation", name, got)
			}
		})
	}
}

func TestClassifyFlowCommandTriggerShapeAutomationCases(t *testing.T) {
	chatParams, _ := codec.Marshal(map[string]any{"text": "hi"})
	chat := domain.Action{Type: "chat", Params: codec.RawMessage(chatParams)}
	cases := []struct {
		name   string
		params map[string]any
	}{
		{"regex match", map[string]any{"name": "h.g", "match": "regex"}},
		{"exact match", map[string]any{"name": "!hug", "match": "exact"}},
		{"a sub message source", map[string]any{"name": "!hug", "sources": []string{"sub_message"}}},
		{"no prefix", map[string]any{"name": "hug"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, _ := codec.Marshal(tc.params)
			def := Definition{Version: 1, Trigger: domain.Trigger{Type: "command", Params: codec.RawMessage(p)}, Actions: []domain.Action{chat}}
			if got := ClassifyFlow(def).Layer; got != "automation" {
				t.Fatalf("%s: got %q want automation", tc.name, got)
			}
		})
	}
}

func TestClassifyFlowAlert(t *testing.T) {
	for _, alert := range AlertKeys() {
		t.Run(string(alert), func(t *testing.T) {
			def := AlertDefinition(alert, "thanks")
			if issues := domain.Validate(def); len(issues) != 0 {
				t.Fatalf("issues: %+v", issues)
			}
			got := ClassifyFlow(def)
			want := FlowLayer{Layer: "alert", Alert: alert, Message: "thanks"}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v want %+v", got, want)
			}
		})
	}
}

func TestClassifyFlowEventAutomationCases(t *testing.T) {
	cases := map[string]Definition{
		"a threshold":             flEventDef("channel.cheer", map[string]string{"amount": "100"}, nil, nil),
		"a condition":             flEventDef("channel.follow", nil, []domain.Condition{flRawCond("chance", map[string]any{"percent": 50})}, nil),
		"two lines":               flEventDef("channel.follow", nil, nil, []domain.Action{flChatAction("hi"), flChatAction("hi")}),
		"a kind without an alert": flEventDef("stream.online", nil, nil, nil),
		"the resub kind":          flEventDef("channel.subscription.message", nil, nil, nil),
	}
	for name, def := range cases {
		t.Run(name, func(t *testing.T) {
			if got := ClassifyFlow(def).Layer; got != "automation" {
				t.Fatalf("%s: got %q want automation", name, got)
			}
		})
	}
}

func TestClassifyFlowAlertTokenForms(t *testing.T) {
	cases := []struct {
		alert  AlertKey
		stored string
		engine string
	}{
		{"cheer", "thanks {user} for {bits}", "thanks {user} for {event.amount}"},
		{"raid", "{user} brought {viewers}", "{user} brought {event.viewers}"},
		{"gift", "{user} gifted {count} at {tier}", "{user} gifted {event.amount} at {event.tier}"},
		{"sub", "tier {tier}", "tier {event.tier}"},
	}
	for _, tc := range cases {
		t.Run(string(tc.alert), func(t *testing.T) {
			def := AlertDefinition(tc.alert, tc.stored)
			p, err := domain.DecodeParams[domain.TextAction](def.Actions[0].Params)
			if err != nil {
				t.Fatal(err)
			}
			if p.Text != tc.engine {
				t.Fatalf("stored text got %q want %q", p.Text, tc.engine)
			}
			got := ClassifyFlow(def)
			want := FlowLayer{Layer: "alert", Alert: tc.alert, Message: tc.stored}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v want %+v", got, want)
			}
		})
	}
}

func TestClassifyFlowCheerUnrenderableTokensStayAutomation(t *testing.T) {
	for _, text := range []string{"{event.message}", "live on {game}", "up for {uptime}", "{args}", "{var:deaths}", "{viewers}"} {
		t.Run(text, func(t *testing.T) {
			def := flEventDef("channel.cheer", nil, nil, []domain.Action{flChatAction(text)})
			if got := ClassifyFlow(def).Layer; got != "automation" {
				t.Fatalf("got %q want automation", got)
			}
		})
	}
}

func TestClassifyFlowNamespacedAlertTokensRead(t *testing.T) {
	def := flEventDef("channel.cheer", nil, nil, []domain.Action{flChatAction("{alerts:user} sent {alerts:bits}")})
	got := ClassifyFlow(def)
	want := FlowLayer{Layer: "alert", Alert: "cheer", Message: "{user} sent {bits}"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v want %+v", got, want)
	}
}

func TestClassifyFlowPureTokensRenderInAlert(t *testing.T) {
	def := flEventDef("channel.follow", nil, nil, []domain.Action{flChatAction("hi {user} {choice:a,b} {random:1-6}")})
	got := ClassifyFlow(def)
	if got.Layer != "alert" || got.Alert != "follow" {
		t.Fatalf("got %+v", got)
	}
}

func TestClassifyFlowOtherTriggersAreAutomations(t *testing.T) {
	p, _ := codec.Marshal(map[string]any{"reward_id": "r"})
	def := Definition{Version: 1, Trigger: domain.Trigger{Type: "reward", Params: codec.RawMessage(p)}, Actions: []domain.Action{flChatAction("hi")}}
	if got := ClassifyFlow(def).Layer; got != "automation" {
		t.Fatalf("got %q want automation", got)
	}
}

func TestPlainAlertLine(t *testing.T) {
	if got := PlainAlertLine("{alerts:user} sent {alerts:bits} and {user}"); got != "{user} sent {bits} and {user}" {
		t.Fatalf("got %q", got)
	}
}
