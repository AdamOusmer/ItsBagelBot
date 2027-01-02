// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importflow_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/handlers/settings/importflow"
)

type fakeStore struct {
	existing    []string
	recipes     map[string]bool
	modules     []projection.ModuleView
	modulesDown bool
	moduleReads int
	patchErr    error
	namesErr    error
	recipesErr  error
	commandErr  func(name string) error
	upserted    []importflow.Command
	patches     []importflow.ModulePatch
}

func (f *fakeStore) CommandNames(context.Context, importflow.UserID) ([]string, error) {
	return f.existing, f.namesErr
}

func (f *fakeStore) Modules(context.Context, importflow.UserID) ([]projection.ModuleView, error) {
	f.moduleReads++
	if f.modulesDown {
		return nil, errors.New("down")
	}
	return f.modules, nil
}

func (f *fakeStore) UpsertCommand(_ context.Context, _ importflow.UserID, command importflow.Command) error {
	if f.commandErr != nil {
		if err := f.commandErr(command.Name); err != nil {
			return err
		}
	}
	f.upserted = append(f.upserted, command)
	return nil
}

func (f *fakeStore) AddQuote(context.Context, importflow.UserID, importflow.Quote) error { return nil }

func (f *fakeStore) PatchModule(_ context.Context, _ importflow.UserID, patch importflow.ModulePatch) error {
	f.patches = append(f.patches, patch)
	return f.patchErr
}

func (f *fakeStore) RecipeLeftNames(context.Context, importflow.UserID) (map[string]bool, error) {
	return f.recipes, f.recipesErr
}

func (f *fakeStore) Committed(context.Context, importflow.UserID) {}

func commit(t *testing.T, store *fakeStore, manifest importer.Manifest, overwrite bool) (importer.CommitResponse, error) {
	t.Helper()
	engine := importflow.Engine{Store: store}
	return engine.Commit(context.Background(), "u1", importflow.CommitRequest{Source: "nightbot", Manifest: manifest, Overwrite: overwrite})
}

func baseManifest() importer.Manifest {
	return importer.Manifest{
		Commands: []importer.ManifestCommand{{Name: "a", Responses: []string{"x"}}, {Name: "b", Responses: []string{"y"}}, {Name: "c", Responses: []string{"z"}}},
		Timers:   []importer.ManifestTimer{{Message: "tick", IntervalSeconds: 600}},
		Triggers: []importer.ManifestTrigger{{Phrase: "bad\nline", Response: "r"}},
	}
}

func contains(items []importer.FailedItem, want importer.FailedItem) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}

func TestCommitFailures(t *testing.T) {
	refusal := &rpc.Error{Message: "nope"}
	tests := []struct {
		name  string
		store *fakeStore
		want  importer.FailedItem
		count func(importer.CommitResponse) int
		check int
	}{
		{
			name:  "a refused command fails alone and the rest apply",
			store: &fakeStore{commandErr: func(name string) error { return map[bool]error{true: refusal}[name == "b"] }},
			want:  importer.FailedItem{Kind: importer.FailedCommand, Name: "b", Reason: importer.ReasonRejected},
			count: func(r importer.CommitResponse) int { return r.Applied.Commands }, check: 2,
		},
		{
			name:  "a refused module patch marks timers as module failures",
			store: &fakeStore{patchErr: &rpc.Error{Message: "refused"}},
			want:  importer.FailedItem{Kind: importer.FailedTimer, Name: "tick", Reason: importer.ReasonModule},
			count: func(r importer.CommitResponse) int { return r.Applied.Timers }, check: 0,
		},
		{
			name:  "unavailable modules mark timers as module failures",
			store: &fakeStore{modulesDown: true},
			want:  importer.FailedItem{Kind: importer.FailedTimer, Name: "tick", Reason: importer.ReasonModule},
			count: func(r importer.CommitResponse) int { return 0 }, check: 0,
		},
		{
			name:  "a trigger with a line break is invalid",
			store: &fakeStore{},
			want:  importer.FailedItem{Kind: importer.FailedTrigger, Name: "bad\nline", Reason: importer.ReasonInvalid},
			count: func(r importer.CommitResponse) int { return 0 }, check: 0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := commit(t, tc.store, baseManifest(), false)
			if err != nil {
				t.Fatal(err)
			}
			if !contains(res.Failed, tc.want) {
				t.Fatalf("failed = %+v, want %+v", res.Failed, tc.want)
			}
			if got := tc.count(res); got != tc.check {
				t.Fatalf("applied = %d, want %d", got, tc.check)
			}
		})
	}
}

func TestCommitSkipsCollisionsWithoutFailing(t *testing.T) {
	res, err := commit(t, &fakeStore{existing: []string{"a"}}, baseManifest(), false)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.Skipped, []importer.CollisionRef{{Kind: "command", Name: "a"}}) {
		t.Fatalf("skipped = %+v", res.Skipped)
	}
	if contains(res.Failed, importer.FailedItem{Kind: importer.FailedCommand, Name: "a", Reason: importer.ReasonRejected}) {
		t.Fatalf("a collision must not be a failure: %+v", res.Failed)
	}
}

func TestCommitSkipsTimeLeftNames(t *testing.T) {
	manifest := importer.Manifest{Commands: []importer.ManifestCommand{
		{Name: "timeleft", Responses: []string{"x"}},
		{Name: "cd", Aliases: []string{"!TimeLeft"}, Responses: []string{"y"}},
		{Name: "hello", Aliases: []string{"hi"}, Responses: []string{"z"}},
	}}
	byName := importer.CollisionRef{Kind: "command", Name: "timeleft"}
	byAlias := importer.CollisionRef{Kind: "command", Name: "cd"}
	tests := []struct {
		name      string
		existing  []string
		overwrite bool
		skipped   []importer.CollisionRef
	}{
		{"adding new commands", nil, false, []importer.CollisionRef{byName, byAlias}},
		{"replacing existing commands", []string{"cd"}, true, []importer.CollisionRef{byName, byAlias}},
		{"an existing command is listed once", []string{"cd"}, false, []importer.CollisionRef{byAlias, byName}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{existing: tc.existing, recipes: map[string]bool{"timeleft": true}}
			res, err := commit(t, store, manifest, tc.overwrite)
			if err != nil || !slices.Equal(res.Skipped, tc.skipped) {
				t.Fatalf("skipped = %+v, want %+v, err = %v", res.Skipped, tc.skipped, err)
			}
			if len(store.upserted) != 1 || store.upserted[0].Name != "hello" {
				t.Fatalf("upserted = %+v, want only hello", store.upserted)
			}
		})
	}
}

func TestCommitWritesCommandsOnlyWithKnownNames(t *testing.T) {
	down := errors.New("down")
	manifest := importer.Manifest{
		Commands: baseManifest().Commands, Timers: baseManifest().Timers,
		Triggers: triggerManifest().Triggers, Quotes: []importer.ManifestQuote{{Text: "so it goes"}},
	}
	unwritten := []importer.FailedItem{
		{Kind: importer.FailedCommand, Name: "a", Reason: importer.ReasonModule},
		{Kind: importer.FailedCommand, Name: "b", Reason: importer.ReasonModule},
		{Kind: importer.FailedCommand, Name: "c", Reason: importer.ReasonModule},
	}
	tests := []struct {
		name      string
		store     *fakeStore
		overwrite bool
		commands  int
		failed    []importer.FailedItem
	}{
		{"command names are unavailable", &fakeStore{namesErr: down}, false, 0, unwritten},
		{"recipe names are unavailable", &fakeStore{recipesErr: down}, false, 0, unwritten},
		{"a known conflict stays skipped", &fakeStore{existing: []string{"a"}, recipesErr: down}, false, 0, unwritten[1:]},
		{"replacing needs no command names", &fakeStore{namesErr: down}, true, 3, nil},
		{"replacing leaves recipe names alone", &fakeStore{recipesErr: down}, true, 0, unwritten},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := commit(t, tc.store, manifest, tc.overwrite)
			if want := (importer.Stats{Commands: tc.commands, Timers: 1, Triggers: 2, Quotes: 1}); err != nil || res.Applied != want {
				t.Fatalf("applied = %+v, want %+v, err = %v", res.Applied, want, err)
			}
			if len(tc.store.upserted) != tc.commands || !slices.Equal(res.Failed, tc.failed) {
				t.Fatalf("upserted = %+v, failed = %+v, want %+v", tc.store.upserted, res.Failed, tc.failed)
			}
			lookup := importer.ErrDiag(-1, importer.CodeCollisionLookupFailed, "Error: down")
			if slices.Contains(res.Diagnostics, lookup) != (tc.failed != nil) {
				t.Fatalf("diagnostics = %+v", res.Diagnostics)
			}
		})
	}
}

func TestPreviewWarnsWithoutCommandNames(t *testing.T) {
	engine := importflow.Engine{Store: &fakeStore{namesErr: errors.New("down")}}
	manifest := baseManifest()
	preview, err := engine.Preview(t.Context(), "u1", importflow.PreviewRequest{Manifest: &manifest})
	want := importer.WarnDiag(-1, importer.CodeCollisionLookupFailed, "Error: down")
	if err != nil || !slices.Contains(preview.Diagnostics, want) {
		t.Fatalf("diagnostics = %+v, err = %v", preview.Diagnostics, err)
	}
}

func TestCommitRejectsOnTransportFailure(t *testing.T) {
	_, err := commit(t, &fakeStore{commandErr: func(string) error { return errors.New("timeout") }}, baseManifest(), false)
	if err == nil || err.Error() != "timeout" {
		t.Fatalf("a transport failure must reject the commit, got %v", err)
	}
}

func TestCommitCleanManifestHasNoFailures(t *testing.T) {
	clean := importer.Manifest{Commands: []importer.ManifestCommand{{Name: "a", Responses: []string{"x"}}}}
	res, err := commit(t, &fakeStore{}, clean, false)
	if err != nil || res.Failed != nil {
		t.Fatalf("clean commit: %+v %v", res, err)
	}
}

func TestCommitCommandFields(t *testing.T) {
	manifest := importer.Manifest{Commands: []importer.ManifestCommand{
		{Name: "both", Responses: []string{"x"}, CooldownSeconds: 5, UserCooldownSeconds: 60},
		{Name: "viewer", Responses: []string{"y"}, UserCooldownSeconds: 90000},
		{Name: "off", Responses: []string{"z"}, Disabled: true},
	}}
	store := &fakeStore{}
	if _, err := commit(t, store, manifest, true); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range store.upserted {
		got = append(got, fmt.Sprintf("%s:%v:%v:%t", c.Name, c.Cooldown, c.UserCooldown, c.IsActive))
	}
	want := "both:5:60:true,viewer:0:86400:true,off:0:0:false"
	if strings.Join(got, ",") != want {
		t.Fatalf("upserts = %v, want %s", got, want)
	}
}

func offline(value bool) *bool { return &value }

func TestCommitTimerGates(t *testing.T) {
	tests := []struct {
		name  string
		timer importer.ManifestTimer
		want  map[string]any
		warns int
	}{
		{"gated offline timer", importer.ManifestTimer{Message: "gated", IntervalSeconds: 600, OnlineOnly: offline(false), MinChatLines: 20, ChatWindowMinutes: 10}, map[string]any{"minChatLines": 20, "chatWindowMinutes": 10, "allowOffline": true}, 0},
		{"online only timer", importer.ManifestTimer{Message: "live", IntervalSeconds: 600, OnlineOnly: offline(true)}, map[string]any{"minChatLines": 0, "chatWindowMinutes": 5, "allowOffline": false}, 0},
		{"unset gate defaults the window", importer.ManifestTimer{Message: "x", IntervalSeconds: 600, MinChatLines: 3}, map[string]any{"minChatLines": 3, "chatWindowMinutes": 5, "allowOffline": false}, 0},
		{"out of range gate clamps with warnings", importer.ManifestTimer{Message: "x", IntervalSeconds: 600, MinChatLines: 500, ChatWindowMinutes: 90}, map[string]any{"minChatLines": 100, "chatWindowMinutes": 60}, 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{}
			res, err := commit(t, store, importer.Manifest{Timers: []importer.ManifestTimer{tc.timer}}, false)
			if err != nil {
				t.Fatal(err)
			}
			timers := store.patches[len(store.patches)-1].Configs["timers"].([]any)
			assertGate(t, timers[0].(map[string]any), tc.want)
			if warns := clampWarnings(res.Diagnostics); warns != tc.warns {
				t.Fatalf("clamp warnings = %d, want %d", warns, tc.warns)
			}
		})
	}
}

func assertGate(t *testing.T, def, want map[string]any) {
	t.Helper()
	for key, value := range want {
		if def[key] != value {
			t.Fatalf("%s = %v, want %v", key, def[key], value)
		}
	}
}

func clampWarnings(diags []importer.Diagnostic) int {
	warns := 0
	for _, d := range diags {
		if d.Code == importer.CodeTimerGateClamped && d.Severity == importer.SeverityWarn {
			warns++
		}
	}
	return warns
}

func TestCommitClampWarningsNameEachTimer(t *testing.T) {
	manifest := importer.Manifest{Timers: []importer.ManifestTimer{
		{Message: "first", IntervalSeconds: 600, MinChatLines: 500},
		{Message: "second", IntervalSeconds: 600, MinChatLines: 500},
	}}
	res, err := commit(t, &fakeStore{}, manifest, false)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, d := range res.Diagnostics {
		key := d.Code + d.Message
		if seen[key] {
			t.Fatalf("duplicate diagnostic %q", key)
		}
		seen[key] = true
	}
	if len(seen) != 2 {
		t.Fatalf("diagnostics = %d, want 2: %v", len(seen), res.Diagnostics)
	}
}

func storeWithTriggers(t *testing.T, rules string) *fakeStore {
	t.Helper()
	configs, err := json.Marshal(map[string]string{"rules": rules})
	if err != nil {
		t.Fatal(err)
	}
	return &fakeStore{modules: []projection.ModuleView{{Name: "triggers", IsEnabled: true, Configs: configs}}}
}

func triggerManifest() importer.Manifest {
	return importer.Manifest{Triggers: []importer.ManifestTrigger{{Phrase: " bye ", Response: "see you"}, {Phrase: "hello", Response: "again"}}}
}

func TestCommitAddsTriggersToStoredRules(t *testing.T) {
	const (
		stored       = `{"enabled":false,"match":"exact","note":{"by":"owner"},"phrase":"hello","response":"hi"}`
		addedObjects = `{"phrase":"bye","response":"see you","match":"word","enabled":true},{"phrase":"hello","response":"again","match":"word","enabled":true}`
		addedLines   = "bye => see you\nhello => again"
	)
	words := triggerManifest()
	bracketed := importer.Manifest{Triggers: []importer.ManifestTrigger{{Phrase: "[gg]", Response: "wp"}, {Phrase: "bye", Response: "see you"}}}
	tests := []struct {
		name     string
		stored   string
		manifest importer.Manifest
		want     string
	}{
		{"no rules yet", "", words, addedLines},
		{"a first phrase in brackets starts an array", "", bracketed,
			`[{"phrase":"[gg]","response":"wp","match":"word","enabled":true},{"phrase":"bye","response":"see you","match":"word","enabled":true}]`},
		{"text rules stay text", "# note\ncontains: lol => lmao\n", words, "# note\ncontains: lol => lmao\n" + addedLines},
		{"a phrase in brackets joins text rules as text", "yo => sup", bracketed, "yo => sup\n[gg] => wp\nbye => see you"},
		{"an array keeps its rules as they are", "[" + stored + "]", words, "[" + stored + "," + addedObjects + "]"},
		{"an array over several lines is saved on one", " [\n" + stored + "\n]\n", words, "[" + stored + "," + addedObjects + "]"},
		{"an empty array stays an array", "[]", words, "[" + addedObjects + "]"},
		{"text lines after an array join it", "[" + stored + "]\nyo => sup\n\ngg => wp", words, "[" + stored +
			`,{"phrase":"yo","response":"sup","match":"word","enabled":true},{"phrase":"gg","response":"wp","match":"word","enabled":true},` + addedObjects + "]"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := storeWithTriggers(t, tc.stored)
			res, err := commit(t, store, tc.manifest, false)
			if err != nil || res.Applied.Triggers != 2 {
				t.Fatalf("commit = %+v, err = %v", res, err)
			}
			if len(store.patches) != 1 || store.patches[0].Configs["rules"] != tc.want {
				t.Fatalf("patches = %+v, want rules %s", store.patches, tc.want)
			}
		})
	}
}

func TestCommitLeavesUnreadableTriggerRulesAlone(t *testing.T) {
	want := []importer.FailedItem{
		{Kind: importer.FailedTrigger, Name: "bye", Reason: importer.ReasonModule},
		{Kind: importer.FailedTrigger, Name: "hello", Reason: importer.ReasonModule},
	}
	for _, stored := range []string{`[{"phrase":`, `[{"phrase":` + "\nyo => sup", "[hi] => hello", "[] => hello", "[1]"} {
		t.Run(stored, func(t *testing.T) {
			store := storeWithTriggers(t, stored)
			res, err := commit(t, store, triggerManifest(), false)
			if err != nil || res.Applied.Triggers != 0 {
				t.Fatalf("commit = %+v, err = %v", res, err)
			}
			if len(store.patches) != 0 || !slices.Equal(res.Failed, want) {
				t.Fatalf("patches = %+v, failed = %+v", store.patches, res.Failed)
			}
		})
	}
}

func TestCommitSkipsModuleReadForCommandsOnly(t *testing.T) {
	store := &fakeStore{modulesDown: true}
	manifest := importer.Manifest{Commands: baseManifest().Commands}
	result, err := commit(t, store, manifest, false)
	if err != nil {
		t.Fatal(err)
	}
	if store.moduleReads != 0 || result.Applied.Commands != len(manifest.Commands) {
		t.Fatalf("module reads = %d, applied = %+v", store.moduleReads, result.Applied)
	}
}

func TestEmptySelectionNeedsNoStore(t *testing.T) {
	engine := importflow.Engine{}
	manifest := importer.Manifest{}
	preview, err := engine.Preview(t.Context(), "u1", importflow.PreviewRequest{Manifest: &manifest})
	if err != nil || !importer.IsEmptyStats(preview.Stats) {
		t.Fatalf("preview = %+v, err = %v", preview, err)
	}
	result, err := engine.Commit(t.Context(), "u1", importflow.CommitRequest{Manifest: manifest})
	if err != nil || !importer.IsEmptyStats(result.Applied) {
		t.Fatalf("commit = %+v, err = %v", result, err)
	}
}
