// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package commands_test

import (
	"encoding/json"
	"maps"
	"testing"
)

type mutationCase struct {
	action   string
	form     map[string]any
	metadata map[string]any
	row      map[string]any
}

func (c mutationCase) check(t *testing.T, body string) {
	t.Helper()
	var reply map[string]any
	if err := json.Unmarshal([]byte(body), &reply); err != nil {
		t.Fatal(err)
	}
	if c.row != nil {
		c.checkCommand(t, reply["command"])
		delete(reply, "command")
	}
	if !maps.Equal(reply, c.metadata) {
		t.Fatalf("unexpected mutation envelope %s, want %v", body, c.metadata)
	}
}

func (c mutationCase) checkCommand(t *testing.T, value any) {
	t.Helper()
	row, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("expected a single command, got %v", value)
	}
	for key, want := range c.row {
		if got, present := row[key]; got != want || present != (want != nil) {
			t.Errorf("command %s: got %v, want %v in %v", key, got, want, row)
		}
	}
}

func TestCommandMutationReplies(t *testing.T) {
	cases := []mutationCase{
		{
			action:   "save",
			form:     map[string]any{"name": "nextcmd", "response": "hello", "edit": "1", "original_name": "oldcmd"},
			metadata: map[string]any{"ok": true, "action": "updated", "name": "nextcmd", "original": "oldcmd", "restored": false},
			row:      map[string]any{"name": "nextcmd", "response": "hello", "uses": "9007199254740993", "created_at": float64(100)},
		},
		{
			action:   "save",
			form:     map[string]any{"name": "backcmd", "response": "hello", "restore": "1", "restore_uses": "9007199254740993"},
			metadata: map[string]any{"ok": true, "action": "created", "name": "backcmd", "restored": true},
			row:      map[string]any{"name": "backcmd", "uses": "9007199254740993", "created_at": nil},
		},
		{
			action:   "toggle",
			form:     map[string]any{"name": "oldcmd", "response": "stale", "is_active": "on"},
			metadata: map[string]any{"ok": true, "action": "updated", "name": "oldcmd", "silent": true},
			row:      map[string]any{"name": "oldcmd", "response": "latest", "is_active": true, "uses": "9007199254740993", "created_at": float64(100)},
		},
		{
			action:   "toggleBuiltin",
			form:     map[string]any{"name": "uptime"},
			metadata: map[string]any{"ok": true, "action": "updated", "name": "uptime", "silent": true},
			row:      map[string]any{"name": "uptime", "builtin": true, "is_active": false},
		},
		{
			action:   "delete",
			form:     map[string]any{"name": "oldcmd"},
			metadata: map[string]any{"ok": true, "action": "deleted", "name": "oldcmd"},
		},
	}
	for _, c := range cases {
		t.Run(c.action+"/"+c.form["name"].(string), c.run)
	}
}

func (c mutationCase) run(t *testing.T) {
	g := newRig(t)
	subjects := g.Svc.Config.Subjects
	g.Answer(t, subjects.Modules+".automation.list", "{}")
	g.Answer(t, subjects.Modules+".list", "{}")
	g.Answer(t, subjects.Modules+".patch", "{}")
	g.Answer(t, subjects.Projector+".modules.replace", "{}")
	g.Answer(t, subjects.Commands+".upsert", "{}")
	g.Answer(t, subjects.Commands+".restore", `{"restored":true}`)
	g.Answer(t, subjects.Commands+".set_active", `{"command":{"name":"oldcmd","response":"latest","is_active":true,"uses":"9007199254740993","created_at":100}}`)
	g.Answer(t, subjects.Commands+".delete", "{}")
	g.Answer(t, subjects.Projector+".commands.get", `{"commands":[{"name":"othercmd"},{"name":"oldcmd","response":"hello","uses":"9007199254740993","created_at":100}]}`)
	g.Answer(t, subjects.Projector+".commands.replace", "{}")
	res := g.Client.PostJSON("/commands?/"+c.action, c.form)
	res.AssertOK()
	c.check(t, res.Body)
	if writes := g.Seen(subjects.Projector + ".commands.replace"); len(writes) != 0 {
		t.Fatalf("unexpected full projection write %v", writes)
	}
}

func TestMissingToggleNeverUpsertsOrReplacesTheList(t *testing.T) {
	g := newRig(t)
	subjects := g.Svc.Config.Subjects
	subject := subjects.Commands + ".set_active"
	g.Answer(t, subject, `{"error":"gone","code":"not_found"}`)
	g.Answer(t, subjects.Projector+".commands.replace", "{}")
	g.Answer(t, subjects.Projector+".commands.get", `{"commands":[{"name":"gone","response":"stale"}]}`)
	g.Answer(t, subjects.Commands+".upsert", "{}")
	g.Client.PostJSON("/commands?/toggle", map[string]any{"name": "gone", "is_active": "on", "response": "stale"}).
		AssertStatus(404).AssertJSONPath("code", "missing")
	g.Client.PostJSON(bulkAction, map[string]any{"op": "disable", "name": []string{"gone"}}).
		AssertOK().AssertJSONPath("results.0.missing", true).AssertJSONPath("results.0.ok", false)
	writes := g.Seen(subject)
	if len(writes) != 2 {
		t.Fatalf("toggle requests: %v", writes)
	}
	for i, raw := range writes {
		var body map[string]any
		want := map[string]any{"name": "gone", "user_id": g.UID, "is_active": i == 0}
		if err := json.Unmarshal([]byte(raw), &body); err != nil || !maps.Equal(body, want) {
			t.Errorf("toggle request = %s, want %v", raw, want)
		}
	}
	for _, key := range []string{subjects.Commands + ".upsert", subjects.Projector + ".commands.get", subjects.Projector + ".commands.replace"} {
		if calls := g.Seen(key); len(calls) != 0 {
			t.Errorf("unexpected %s requests: %v", key, calls)
		}
	}
}

func TestUndoRefusesAReusedNameEvenAtZeroUses(t *testing.T) {
	g := newRig(t)
	subjects := g.Svc.Config.Subjects
	g.Answer(t, subjects.Modules+".automation.list", "{}")
	g.Answer(t, subjects.Projector+".commands.get", `{"commands":[]}`)
	g.Answer(t, subjects.Commands+".restore", `{"error":"already exists","code":"conflict"}`)
	g.Client.PostJSON(saveAction, map[string]any{"name": "oldcmd", "response": "hello", "restore": "1"}).
		AssertStatus(409).AssertJSONPath("code", "name_taken").AssertJSONPath("conflict", "oldcmd")
	if calls := g.Seen(subjects.Commands + ".upsert"); len(calls) != 0 {
		t.Fatalf("unexpected upserts %v", calls)
	}
}

func TestEditAnswersConflictWhenTheCommandChanged(t *testing.T) {
	g := newRig(t)
	g.Answer(t, g.Svc.Config.Subjects.Commands+".upsert", `{"error":"command changed","code":"conflict"}`)
	form := map[string]any{"name": "raid", "response": "hi", "edit": "1", "original_name": "raid", "expected_id": "42", "expected_rev": "3"}
	g.Client.PostJSON(saveAction, form).AssertStatus(409).AssertJSONPath("code", "conflict")
}

func TestBulkTransientFailureKeepsTheRow(t *testing.T) {
	g := newRig(t)
	g.Answer(t, g.Svc.Config.Subjects.Commands+".set_active", `{"error":"retry","code":"unavailable"}`)
	res := g.Client.PostJSON(bulkAction, map[string]any{"op": "enable", "name": []string{"oldcmd"}})
	res.AssertOK().AssertJSONPath("results.0.ok", false).AssertJSONMissingPath("results.0.missing")
}

func TestToggleThenDeleteKeepsTheCommittedRowWhileProjectionCatchesUp(t *testing.T) {
	g := newRig(t)
	subjects := g.Svc.Config.Subjects
	g.Answer(t, subjects.Projector+".commands.get", `{"commands":[{"name":"oldcmd","response":"stale"},{"name":"othercmd"}]}`)
	g.Answer(t, subjects.Projector+".commands.replace", "{}")
	g.Answer(t, subjects.Commands+".set_active", `{"command":{"name":"oldcmd","response":"latest","is_active":true}}`)
	g.Answer(t, subjects.Commands+".delete", "{}")
	g.Client.PostJSON("/commands?/toggle", map[string]any{"name": "oldcmd", "is_active": "on"}).AssertOK()
	g.Client.PostJSON("/commands?/delete", map[string]any{"name": "othercmd"}).AssertOK()
	rows, err := g.Svc.ListCommands(t.Context(), g.UID)
	if err != nil || len(rows) != 1 {
		t.Fatalf("commands = %v, err = %v", rows, err)
	}
	if !rows[0].IsActive || rows[0].Response != "latest" {
		t.Fatalf("lost toggle or concurrent edit: %+v", rows[0])
	}
	if writes := g.Seen(subjects.Projector + ".commands.replace"); len(writes) != 0 {
		t.Fatalf("unexpected projection writes %v", writes)
	}
}
