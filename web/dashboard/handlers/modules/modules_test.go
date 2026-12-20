// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules_test

import (
	"slices"
	"strings"
	"testing"

	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/dashboard/tests"
)

func newRig(t *testing.T) *tests.Rig {
	t.Helper()
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	return g
}

func openModule(t *testing.T) catalog.ModuleDef {
	t.Helper()
	mods := catalog.Modules()
	at := slices.IndexFunc(mods, func(def catalog.ModuleDef) bool {
		return def.Href == "" && !def.Hidden && !def.Beta
	})
	if at < 0 {
		t.Fatal("no open module in the catalog")
	}
	return mods[at]
}

func TestPatchRefusesABrokenPartial(t *testing.T) {
	g := newRig(t)
	for _, partial := range []string{"{nope", ""} {
		g.Client.PostJSON("/modules/"+openModule(t).ID+"?/patch", map[string]any{"partial": partial}).AssertStatus(400)
	}
}

func TestRecipesOwnAutomations(t *testing.T) {
	g := newRig(t)
	g.Client.Get("/modules/automations").AssertRedirect("/flows")
	g.Client.PostJSON("/modules?/toggle", map[string]any{"name": catalog.ModAutomations, "is_enabled": "on"}).AssertStatus(400)
}

func TestUnknownModuleWritesAreRefused(t *testing.T) {
	for _, id := range []string{"not-a-module", "automod"} {
		t.Run(id, func(t *testing.T) {
			g := newRig(t)
			g.Client.PostJSON("/modules/"+id+"?/save", map[string]any{}).AssertStatus(404)
			g.Client.PostJSON("/modules/"+id+"?/patch", map[string]any{"partial": "{}"}).AssertStatus(404)
			g.Client.PostJSON("/modules?/toggle", map[string]any{"name": id, "is_enabled": "on"}).AssertStatus(400)
		})
	}
}

func TestEditorRefusesUnknownAction(t *testing.T) {
	g := newRig(t)
	g.Client.PostJSON("/modules/"+openModule(t).ID+"?/nope", map[string]any{}).AssertStatus(404)
}

func TestSaveUsesPatchModule(t *testing.T) {
	g := newRig(t)
	mod := openModule(t)
	g.Answer(t, g.Svc.Config.Subjects.Modules+".patch", `{"modules":[]}`)
	g.Client.PostJSON("/modules/"+mod.ID+"?/save", map[string]any{"is_enabled": "on"}).AssertOK()
	if seen := g.Seen(g.Svc.Config.Subjects.Modules + ".patch"); len(seen) != 1 {
		t.Fatalf("patch calls = %v, want 1", seen)
	}
	if upserts := g.Seen(g.Svc.Config.Subjects.Modules + ".upsert"); len(upserts) != 0 {
		t.Fatalf("unexpected upsert calls %v", upserts)
	}
}

func TestPatchExpectedRevPassthrough(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"negative", "-1", `"expected_rev":-1`},
		{"fractional", "1.5", `"expected_rev":1`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t)
			mod := openModule(t)
			g.Answer(t, g.Svc.Config.Subjects.Modules+".patch", `{"modules":[]}`)
			g.Client.PostJSON("/modules/"+mod.ID+"?/patch", map[string]any{
				"partial":      "{}",
				"expected_rev": c.raw,
			}).AssertOK()
			seen := g.Seen(g.Svc.Config.Subjects.Modules + ".patch")
			if len(seen) != 1 || !strings.Contains(seen[0], c.want) {
				t.Fatalf("patch calls = %v, want %s", seen, c.want)
			}
		})
	}
}
