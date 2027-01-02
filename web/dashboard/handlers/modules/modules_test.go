// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"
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

func savedConfigs(t *testing.T, g *tests.Rig) []string {
	t.Helper()
	var saved []string
	for _, raw := range g.Seen(g.Svc.Config.Subjects.Modules + ".patch") {
		var request modulesrpc.DashboardRequest
		if err := json.Unmarshal([]byte(raw), &request); err != nil {
			t.Fatal(err)
		}
		saved = append(saved, string(request.Configs))
	}
	return saved
}

func TestCommandEditorLevels(t *testing.T) {
	cases := []struct {
		name    string
		action  string
		partial string
		status  int
		want    []string
	}{
		{"subscribers may add", "patch", `{"addPerm":"sub"}`, 200, []string{`{"addPerm":"sub"}`}},
		{"VIPs may edit", "patch", `{"editPerm":"vip"}`, 200, []string{`{"editPerm":"vip"}`}},
		{"only the broadcaster may remove", "patch", `{"removePerm":"broadcaster"}`, 200, []string{`{"removePerm":"broadcaster"}`}},
		{"moderators may disable", "patch", `{"disablePerm":"mod"}`, 200, []string{`{"disablePerm":"mod"}`}},
		{"lead moderators may enable", "patch", `{"enablePerm":"lead_mod"}`, 200, []string{`{"enablePerm":"lead_mod"}`}},
		{"only the broadcaster may set access", "patch", `{"permPerm":"broadcaster"}`, 200, []string{`{"permPerm":"broadcaster"}`}},
		{"a trigger turns off", "patch", `{"disabledTriggers":"cmds"}`, 200, []string{`{"disabledTriggers":"cmds"}`}},
		{"everyone is never an option", "patch", `{"removePerm":"everyone"}`, 400, nil},
		{"a level nobody holds", "patch", `{"removePerm":"viewer"}`, 400, nil},
		{"an empty level", "patch", `{"removePerm":""}`, 400, nil},
		{"a setting the module lacks", "patch", `{"removePerm":"mod","purgePerm":"mod"}`, 400, nil},
		{"a full save keeps the stored levels", "save", "", 200, []string{"{}"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t)
			g.Answer(t, g.Svc.Config.Subjects.Modules+".patch", `{"modules":[]}`)
			g.Client.PostJSON("/modules/cmd?/"+c.action, map[string]any{"is_enabled": "on", "partial": c.partial}).AssertStatus(c.status)
			if saved := savedConfigs(t, g); !slices.Equal(saved, c.want) {
				t.Fatalf("saved configs = %v, want %v", saved, c.want)
			}
		})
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
