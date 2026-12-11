// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"slices"
	"strings"
	"testing"

	domain "ItsBagelBot/internal/domain/automation"
)

func fsShowcaseRows() []FlowExportRow {
	return []FlowExportRow{
		{
			ID:   "11111111-aaaa-4bbb-8ccc-000000000001",
			Name: "  Hype redeem  ",
			Definition: Definition{
				Version:    1,
				Trigger:    domain.Trigger{Type: "reward", Params: fsTestRaw(map[string]any{"reward_id": "7e0f9a58-real-reward-id"})},
				Conditions: []domain.Condition{{Type: "users", Params: fsTestRaw(map[string]any{"allow": []string{"realviewer"}, "deny": []string{"realtroll"}})}},
				Actions: []domain.Action{
					fsChatAction("{user} redeemed, deaths at {counter:deaths}, {urlfetch:weather}"),
					{Type: "http_post", Params: fsTestRaw(map[string]any{"url": "https://hooks.example.org/secret-token", "body": "key=hunter2"})},
					fsRunAction("11111111-aaaa-4bbb-8ccc-000000000002"),
					fsRunAction("99999999-not-exported"),
					{Type: "counter_add", Params: fsTestRaw(map[string]any{"name": "deaths", "amount": 1})},
				},
			},
		},
		{
			ID:   "11111111-aaaa-4bbb-8ccc-000000000002",
			Name: "Mod helper",
			Definition: Definition{
				Version: 1,
				Trigger: domain.Trigger{Type: "event", Params: fsTestRaw(map[string]any{"kind": "channel.follow", "filters": map[string]any{"user_id": "555000111"}})},
				Actions: []domain.Action{{Type: "if", Params: fsTestRaw(map[string]any{
					"condition": map[string]any{"type": "users", "params": map[string]any{"deny": []string{"realtroll"}}},
					"then": []map[string]any{
						{"type": "points_add", "params": map[string]any{"login": "realfriend", "amount": 500}},
						{"type": "shoutout", "params": map[string]any{"login": "{user}"}},
					},
					"else": []map[string]any{
						{"type": "chat", "params": map[string]any{"text": "/mod realfriend"}},
						{"type": "run", "params": map[string]any{"automation_id": "11111111-aaaa-4bbb-8ccc-000000000001"}},
					},
				})}},
			},
		},
	}
}

func TestFlowShareExportFlowsNeverLeaks(t *testing.T) {
	out := ExportFlows(fsShowcaseRows())
	text := SerializeFlowFile(out.File)
	leaks := []string{
		"7e0f9a58", "realviewer", "realtroll", "realfriend", "hunter2", "secret-token",
		"555000111", "99999999", "11111111-aaaa-4bbb-8ccc-000000000001", "11111111-aaaa-4bbb-8ccc-000000000002",
	}
	for _, leak := range leaks {
		if strings.Contains(text, leak) {
			t.Fatalf("export leaked %q:\n%s", leak, text)
		}
	}
	for _, field := range []string{"user_id\"", "revision", "created_at", "updated_at", "preview", "\"id\"", "uses"} {
		if strings.Contains(strings.ReplaceAll(text, `"user_id": "setup-required"`, ""), field) {
			t.Fatalf("export carried row metadata field %q", field)
		}
	}
}

func TestFlowShareExportFlowsLinksRunsInsideSelection(t *testing.T) {
	rows := fsShowcaseRows()
	off := false
	rows[0].Definition.Actions[2].Enabled = &off
	out := ExportFlows(rows)
	first := out.File.Flows[0]
	runs := slices.DeleteFunc(slices.Clone(first.Definition.Actions), func(a domain.Action) bool { return a.Type != "run" })
	if len(runs) != 2 {
		t.Fatalf("got %d run actions want 2", len(runs))
	}
	var linked map[string]any
	_ = codecUnmarshalInto(runs[0].Params, &linked)
	if linked["automation_id"] != "f2" {
		t.Fatalf("first run target = %v want f2", linked["automation_id"])
	}
	if i := slices.IndexFunc(runs, func(a domain.Action) bool { return a.Enabled == nil || *a.Enabled }); i >= 0 {
		t.Fatalf("run should stay disabled: %+v", runs[i])
	}
}

func TestFlowShareExportFlowsReports(t *testing.T) {
	out := ExportFlows(fsShowcaseRows())
	first := out.Report[0]
	wantCodes := []SetupCode{SetupCodeRewardTrigger, SetupCodeUsersList, SetupCodeHTTPTarget, SetupCodeCounter, SetupCodeFetch}
	for _, code := range wantCodes {
		if !fsHasNote(first.Setup, code) {
			t.Fatalf("missing setup code %s in %+v", code, first.Setup)
		}
	}
	if i := slices.IndexFunc(out.Report, func(r FlowExportReport) bool { return len(r.Issues) != 0 }); i >= 0 {
		t.Fatalf("unexpected issues: %+v", out.Report[i].Issues)
	}
}

func TestFlowShareExportFlowsInvalidRowExcluded(t *testing.T) {
	out := ExportFlows([]FlowExportRow{{Name: "broken", Definition: Definition{Version: 99, Trigger: domain.Trigger{Type: "manual"}}}})
	if len(out.File.Flows) != 0 {
		t.Fatalf("expected no flows, got %+v", out.File.Flows)
	}
	if !fsOnlyIssue(out.Report[0].Issues, Issue{Code: domain.CodeUnsupportedVer}) {
		t.Fatalf("got issues %+v", out.Report[0].Issues)
	}
}

func TestFlowShareExportFlowsRestrictedRow(t *testing.T) {
	def := fsCommandDefinition("hug")
	out := ExportFlows([]FlowExportRow{{ID: "r", Name: "one", Definition: def, Restricted: true}})
	conditions := out.File.Flows[0].Definition.Conditions
	if len(conditions) != 1 || conditions[0].Type != "users" {
		t.Fatalf("got conditions %+v", conditions)
	}
	var params map[string]any
	_ = codecUnmarshalInto(conditions[0].Params, &params)
	allow, _ := params["allow"].([]any)
	if len(allow) != 1 || allow[0] != SetupLogin {
		t.Fatalf("got allow %+v", params["allow"])
	}
	if len(SetupGaps(out.File.Flows[0].Definition)) != 1 {
		t.Fatalf("expected one setup gap")
	}
}

func TestFlowShareExportFlowsManagedReward(t *testing.T) {
	def := Definition{
		Version: 1,
		Trigger: domain.Trigger{Type: "reward", Params: fsTestRaw(map[string]any{
			"reward_id": "7e0f9a58-real-reward-id", "title": "Hydrate", "cost": 500, "color": "#00ccff",
			"cooldown_s": 60, "on_redeem": "cancel", "input_required": true,
		})},
		Actions: []domain.Action{fsChatAction("drink up {user}")},
	}
	out := ExportFlows([]FlowExportRow{{ID: "11111111-aaaa-4bbb-8ccc-000000000001", Name: "Hydrate", Definition: def}})
	var params map[string]any
	_ = codecUnmarshalInto(out.File.Flows[0].Definition.Trigger.Params, &params)
	if params["reward_id"] != setupRewardID || params["title"] != "Hydrate" {
		t.Fatalf("got params %+v", params)
	}
	if params["cost"] != float64(500) {
		t.Fatalf("got params %+v", params)
	}
	text := SerializeFlowFile(out.File)
	if strings.Contains(text, "7e0f9a58") {
		t.Fatalf("leaked reward id:\n%s", text)
	}
	if !fsHasNote(out.Report[0].Setup, SetupCodeRewardTrigger) {
		t.Fatalf("missing reward_trigger note: %+v", out.Report[0].Setup)
	}
}

func TestFlowShareSerializeFlowFileFallsBackWhenOversize(t *testing.T) {
	long := strings.Repeat("x", MaxFlowFileBytes)
	f := FlowFile{Format: FlowFileFormat, Version: FlowFileVersion, Flows: []FlowFileEntry{{Ref: "f1", Name: "n", Definition: fsManualDefinition(fsChatAction(long))}}}
	out := SerializeFlowFile(f)
	if strings.Contains(out, "\n  ") {
		t.Fatalf("expected compact fallback, got pretty output")
	}
}
