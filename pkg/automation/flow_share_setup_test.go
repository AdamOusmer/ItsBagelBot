// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"reflect"
	"testing"

	domain "ItsBagelBot/internal/domain/automation"
)

func TestFlowShareSetupGaps(t *testing.T) {
	def := Definition{
		Version: 1,
		Trigger: domain.Trigger{Type: "reward", Params: fsTestRaw(map[string]any{"reward_id": setupRewardID})},
		Actions: []domain.Action{
			{Type: "http_post", Enabled: flag(false), Params: fsTestRaw(map[string]any{"url": setupURL})},
			{Type: "lights", Enabled: flag(false), Params: fsTestRaw(map[string]any{"device": setupText})},
			fsChatAction("hi"),
		},
	}
	got := SetupGaps(def)
	want := []Issue{
		{Path: "trigger", Code: "setup_required"},
		{Path: "actions[0]", Code: "setup_required"},
		{Path: "actions[1]", Code: "setup_required"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v want %+v", got, want)
	}
}

func TestFlowShareSetupGapsNoneLeft(t *testing.T) {
	def := fsManualDefinition(fsChatAction("hi"), domain.Action{Type: "http_post", Params: fsTestRaw(map[string]any{"url": "https://hooks.example.org/a"})})
	if got := SetupGaps(def); len(got) != 0 {
		t.Fatalf("got %+v want none", got)
	}
}

func TestFlowShareSetupGapsUsersAllowList(t *testing.T) {
	users := domain.Condition{Type: "users", Params: fsTestRaw(map[string]any{"allow": []string{SetupLogin}})}
	branch := domain.Action{Type: "if", Params: fsTestRaw(map[string]any{"condition": users, "then": []any{fsChatAction("yes")}})}
	def := Definition{
		Version:    1,
		Trigger:    domain.Trigger{Type: "event", Params: fsTestRaw(map[string]any{"kind": "channel.follow"})},
		Conditions: []domain.Condition{users},
		Actions:    []domain.Action{fsChatAction("hi"), branch},
	}
	got := SetupGaps(def)
	want := []Issue{{Path: "conditions[0]", Code: "setup_required"}, {Path: "actions[1]", Code: "setup_required"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v want %+v", got, want)
	}
}

func TestFlowShareNeedsSetup(t *testing.T) {
	cases := []struct {
		code SetupCode
		want bool
	}{
		{SetupCodeRewardTrigger, true},
		{SetupCodeSecretRemoved, true},
		{SetupCodeRunLinked, false},
		{SetupCodeCounter, false},
		{SetupCodeFetch, false},
		{SetupCodeCommandInUse, false},
		{SetupCodePrivilegedAction, false},
		{SetupCodeTimerUnowned, false},
	}
	for _, tc := range cases {
		if got := NeedsSetup(SetupNote{Code: tc.code}); got != tc.want {
			t.Fatalf("NeedsSetup(%s) = %v want %v", tc.code, got, tc.want)
		}
	}
}
