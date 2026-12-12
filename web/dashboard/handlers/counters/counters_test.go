// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package counters_test

import (
	"strings"
	"testing"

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
