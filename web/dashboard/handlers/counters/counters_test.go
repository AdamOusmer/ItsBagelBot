// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package counters_test

import (
	"encoding/json"
	"strings"
	"testing"

	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"

	"ItsBagelBot/web/dashboard/tests"
)

func newRig(t *testing.T) *tests.Rig {
	t.Helper()
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	return g
}

func TestQuotesNumberGrammarAndPermUsesPatch(t *testing.T) {
	g := newRig(t)
	g.Answer(t, g.Svc.Config.Subjects.Modules+".list", `{"modules":[]}`)
	g.Answer(t, g.Svc.Config.Subjects.Modules+".patch", `{"modules":[]}`)

	g.Client.PostJSON("/quotes?/edit", map[string]any{"number": "1_0", "text": "hello"}).AssertStatus(400)
	g.Client.PostJSON("/quotes?/perm", map[string]any{"kind": "add", "perm": "sub"}).AssertOK()

	patchSubject := g.Svc.Config.Subjects.Modules + ".patch"
	if seen := g.Seen(patchSubject); len(seen) != 1 || !strings.Contains(seen[0], `"addPerm":"sub"`) {
		t.Fatalf("patch requests %v, want addPerm=sub", seen)
	}
	if upserts := g.Seen(g.Svc.Config.Subjects.Modules + ".upsert"); len(upserts) != 0 {
		t.Fatalf("unexpected upsert calls %v", upserts)
	}
}

func TestTimerCreatePatch(t *testing.T) {
	cases := []struct {
		name    string
		endsAt  string
		restore string
		want    string
	}{
		{"datetime local", "2026-09-30T14:30", "", `"endsAt":"2026-09-30T14:30:00.000Z"`},
		{"space datetime", "2026-09-30 14:30:00", "", `"endsAt":"2026-09-30T14:30:00.000Z"`},
		{"rfc1123", "Wed, 30 Sep 2026 14:30:00 GMT", "", `"endsAt":"2026-09-30T14:30:00.000Z"`},
		{"first timer enables the module", "", "", `"is_enabled":true`},
		{"undo keeps a disabled module off", "", "1", `"is_enabled":false`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t)
			g.Answer(t, g.Svc.Config.Subjects.Projector+".modules.get", `{"modules":[]}`)
			g.Answer(t, g.Svc.Config.Subjects.Modules+".patch", `{"modules":[]}`)
			g.Client.PostJSON("/timers?/create", map[string]any{
				"timer":   `{"id":"","message":"hi","intervalSeconds":600,"endsAt":"` + c.endsAt + `"}`,
				"restore": c.restore,
			}).AssertOK()
			seen := g.Seen(g.Svc.Config.Subjects.Modules + ".patch")
			if len(seen) != 1 || !strings.Contains(seen[0], c.want) {
				t.Fatalf("patch requests %v, want %s", seen, c.want)
			}
			if upserts := g.Seen(g.Svc.Config.Subjects.Modules + ".upsert"); len(upserts) != 0 {
				t.Fatalf("unexpected upsert calls %v", upserts)
			}
		})
	}
}

func TestQuotePermissionUsesTheLatestSwitchAfterAConflict(t *testing.T) {
	g := newRig(t)
	list := g.Svc.Config.Subjects.Modules + ".list"
	patch := g.Svc.Config.Subjects.Modules + ".patch"
	g.AnswerFunc(t, list, func([]byte) string {
		if len(g.Seen(list)) == 1 {
			return `{"modules":[{"name":"quotes","is_enabled":true,"revision":6}]}`
		}
		return `{"modules":[{"name":"quotes","is_enabled":false,"revision":7}]}`
	})
	g.AnswerFunc(t, patch, func([]byte) string {
		if len(g.Seen(patch)) == 1 {
			return `{"conflict":true,"rev":7}`
		}
		return `{"rev":8}`
	})
	g.Client.PostJSON("/quotes?/perm", map[string]string{"kind": "add", "perm": "vip"}).AssertOK()
	assertPermissionRetry(t, g.Seen(patch))
}

func assertPermissionRetry(t *testing.T, writes []string) {
	t.Helper()
	if len(writes) != 2 {
		t.Fatalf("got %d writes, want one retry", len(writes))
	}
	var retry modulesrpc.DashboardRequest
	if err := json.Unmarshal([]byte(writes[1]), &retry); err != nil {
		t.Fatal(err)
	}
	if retry.ExpectedRev == nil || *retry.ExpectedRev != 7 {
		t.Fatal("missing current revision")
	}
	if retry.IsEnabled || string(retry.Configs) != `{"addPerm":"vip"}` {
		t.Fatalf("permission restored an old module: %s", writes[1])
	}
}
