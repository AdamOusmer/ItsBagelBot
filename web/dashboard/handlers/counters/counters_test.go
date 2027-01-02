// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package counters_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/console/platform/session"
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

func TestDashboardQuoteNamesThePersonWhoAddedIt(t *testing.T) {
	cases := []struct {
		name  string
		rig   func(*testing.T, func(*session.Session)) *tests.Rig
		login string
		want  string
	}{
		{"the channel owner", tests.NewRig, "streamer", "streamer"},
		{"a helper on the owner's dashboard", tests.NewDelegateRig, "trusty_mod", "trusty_mod"},
		{"a session without a login", tests.NewRig, "", "dashboard"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := c.rig(t, func(s *session.Session) { s.Login, s.Sections = c.login, []string{"modules"} })
			g.AnswerState(t, `{"status":"free","active":true}`)
			subject := g.Svc.Config.Subjects.Modules + ".quote.add"
			g.Answer(t, subject, `{"quote":{"number":1,"text":"hello","created_at":"2026-11-01T12:00:00.000Z"}}`)
			g.Client.PostJSON("/quotes?/add", map[string]any{"text": "hello", "quote_date": "2026-11-01"}).AssertOK()
			if seen := g.Seen(subject); len(seen) != 1 || !strings.Contains(seen[0], `"added_by":"`+c.want+`"`) {
				t.Fatalf("quote requests %v, want added_by %s", seen, c.want)
			}
		})
	}
}

func TestQuoteDeletionAnswersForTheQuoteItNames(t *testing.T) {
	for _, c := range []struct {
		name   string
		reply  string
		status int
	}{
		{"a stored quote", `{"found":true}`, 200},
		{"a quote that is already gone", `{"found":false}`, 404},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t)
			subject := g.Svc.Config.Subjects.Modules + ".quote.remove"
			g.Answer(t, subject, c.reply)

			g.Client.PostJSON("/quotes?/delete", map[string]any{"number": "12", "text": "teh bagels"}).AssertStatus(c.status).AssertJSONPath("ok", c.status == 200)

			require.Contains(t, strings.Join(g.Seen(subject), ""), `"number":12,"text":"teh bagels"`)
		})
	}
}

func TestTimerSwitchKeepsTheStoredTimer(t *testing.T) {
	const stored = `{"timers":[{"id":"t-1","message":"latest text","intervalSeconds":900,"enabled":%t},{"id":"t-2","message":"other"}]}`
	for _, c := range []struct {
		name string
		sent string
		on   bool
	}{
		{"turning a timer off", "off", false},
		{"turning a timer on", "on", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t)
			modules := g.Svc.Config.Subjects.Modules
			g.Answer(t, modules+".list", `{"modules":[{"name":"timers","is_enabled":true,"revision":4,"configs":`+fmt.Sprintf(stored, !c.on)+`}]}`)
			g.Answer(t, modules+".patch", `{"modules":[]}`)

			g.Client.PostJSON("/timers?/visibility", map[string]any{"id": "t-1", "is_enabled": c.sent}).AssertOK()

			var saved modulesrpc.DashboardRequest
			require.NoError(t, codec.Unmarshal([]byte(strings.Join(g.Seen(modules+".patch"), "")), &saved))
			require.JSONEq(t, fmt.Sprintf(stored, c.on), string(saved.Configs))
		})
	}
}

func TestTimerEditsNeedAStoredTimer(t *testing.T) {
	for _, c := range []struct {
		name   string
		action string
		form   map[string]any
		status int
	}{
		{"saving a deleted timer", "update", map[string]any{"timer": `{"id":"t-9","message":"rewritten"}`}, 404},
		{"switching a deleted timer", "visibility", map[string]any{"id": "t-9", "is_enabled": "off"}, 404},
		{"switching without a timer", "visibility", map[string]any{"is_enabled": "off"}, 400},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t)
			modules := g.Svc.Config.Subjects.Modules
			g.Answer(t, modules+".list", `{"modules":[{"name":"timers","is_enabled":true,"revision":4,"configs":{"timers":[{"id":"t-1","message":"kept"}]}}]}`)
			g.Answer(t, modules+".patch", `{"modules":[]}`)

			g.Client.PostJSON("/timers?/"+c.action, c.form).AssertStatus(c.status).AssertJSONPath("ok", false)

			require.Empty(t, g.Seen(modules+".patch"))
		})
	}
}

func TestTimerSaveKeepsANewerSave(t *testing.T) {
	const opened = `{"id":"t-1","message":"hi","intervalSeconds":600,"enabled":true,"chatWindowMinutes":5}`
	for _, c := range []struct {
		name   string
		stored string
		before string
		status int
	}{
		{"nothing changed since", opened, opened, 200},
		{"an older record with fewer fields", `{"id":"t-1","message":"hi"}`, `{"message":"hi","id":"t-1","enabled":false}`, 200},
		{"a new message since", `{"id":"t-1","message":"newer","intervalSeconds":600}`, opened, 409},
		{"only switched off since", `{"id":"t-1","message":"hi","intervalSeconds":600,"enabled":false,"chatWindowMinutes":5}`, opened, 200},
		{"a page without the opened timer", `{"id":"t-1","message":"newer"}`, "", 200},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t)
			modules := g.Svc.Config.Subjects.Modules
			g.Answer(t, modules+".list", `{"modules":[{"name":"timers","is_enabled":true,"revision":4,"configs":{"timers":[`+c.stored+`]}}]}`)
			g.Answer(t, modules+".patch", `{"modules":[]}`)

			g.Client.PostJSON("/timers?/update", map[string]any{"timer": `{"id":"t-1","message":"mine"}`, "before": c.before}).
				AssertStatus(c.status).AssertJSONPath("ok", c.status == 200)

			require.Len(t, g.Seen(modules+".patch"), map[int]int{200: 1, 409: 0}[c.status])
		})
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
			g.Answer(t, g.Svc.Config.Subjects.Modules+".list", `{"modules":[]}`)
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

func TestQuoteEditFromAnOlderPageIsRefused(t *testing.T) {
	g := newRig(t)
	subject := g.Svc.Config.Subjects.Modules + ".quote.edit"
	g.Answer(t, subject, `{"error":"quote changed since it was opened","code":"conflict"}`)

	g.Client.PostJSON("/quotes?/edit", map[string]any{"number": "1", "text": "mine", "quote_date": "2026-07-01", "before_text": "older", "before_date": "2026-06-30"}).
		AssertStatus(409).AssertJSONPath("code", "conflict")

	require.Contains(t, g.Seen(subject)[0], `"opened":{"text":"older","date":"2026-06-30"}`)
}
