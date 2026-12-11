// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"slices"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/pkg/codec"
)

func codecUnmarshalInto(raw codec.RawMessage, out any) error {
	if len(raw) == 0 {
		return nil
	}
	return codec.Unmarshal(raw, out)
}

func fsTestRaw(m map[string]any) codec.RawMessage {
	if m == nil {
		return nil
	}
	b, _ := codec.Marshal(m)
	return b
}

func fsChatAction(text string) domain.Action {
	return domain.Action{Type: "chat", Params: fsTestRaw(map[string]any{"text": text})}
}

func fsRunAction(id string) domain.Action {
	return domain.Action{Type: "run", Params: fsTestRaw(map[string]any{"automation_id": id})}
}

func fsManualDefinition(actions ...domain.Action) Definition {
	if len(actions) == 0 {
		actions = []domain.Action{fsChatAction("hi")}
	}
	return Definition{Version: 1, Trigger: domain.Trigger{Type: "manual", Params: fsTestRaw(map[string]any{})}, Actions: actions}
}

func fsCommandDefinition(name string, actions ...domain.Action) Definition {
	if len(actions) == 0 {
		actions = []domain.Action{fsChatAction("hi")}
	}
	return Definition{Version: 1, Trigger: domain.Trigger{Type: "command", Params: fsTestRaw(map[string]any{"name": name})}, Actions: actions}
}

func fsAlertDefinition(kind, text string) Definition {
	return Definition{
		Version: 1,
		Trigger: domain.Trigger{Type: "event", Params: fsTestRaw(map[string]any{"kind": kind})},
		Actions: []domain.Action{fsChatAction(text)},
	}
}

func fsIssueCodes(entry FlowImportEntry) []string {
	out := make([]string, len(entry.Issues))
	for i, is := range entry.Issues {
		out[i] = is.Code
	}
	return out
}

func fsNoteCodes(entry FlowImportEntry) []SetupCode {
	out := make([]SetupCode, len(entry.Setup))
	for i, n := range entry.Setup {
		out[i] = n.Code
	}
	return out
}

func fsHasNote(notes []SetupNote, code SetupCode) bool {
	return slices.ContainsFunc(notes, func(n SetupNote) bool { return n.Code == code })
}

func fsOnlyIssue(issues []Issue, want Issue) bool {
	if len(issues) != 1 {
		return false
	}
	if want.Path != "" && issues[0].Path != want.Path {
		return false
	}
	return issues[0].Code == want.Code
}

func fsAsFile(flows []map[string]any, extra map[string]any) string {
	if flows == nil {
		flows = []map[string]any{}
	}
	body := map[string]any{"format": FlowFileFormat, "version": FlowFileVersion, "flows": flows}
	for k, v := range extra {
		body[k] = v
	}
	b, _ := codec.Marshal(body)
	return string(b)
}

type fsText string

func fsEntryMap(ref, name fsText, definition Definition) map[string]any {
	return map[string]any{"ref": ref, "name": name, "definition": definition}
}

func fsPlanOrFail(t fsFatalfer, text string, ctx FlowImportContext, selected []int) []FlowImportEntry {
	plan := PlanFlowImport(text, ctx, selected)
	if !plan.OK {
		t.Fatalf("plan failed: %+v", plan.Issues)
	}
	return plan.Entries
}

type fsFatalfer interface {
	Fatalf(format string, args ...any)
}
