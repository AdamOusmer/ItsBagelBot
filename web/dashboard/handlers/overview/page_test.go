// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overview_test

import (
	"testing"

	"ItsBagelBot/web/dashboard/tests"
)

func TestOverviewOwnerActions(t *testing.T) {
	cases := []struct {
		name, reply string
		status      int
		want        map[string]any
	}{
		{"retry succeeds", `{}`, 200, map[string]any{"ok": true, "action": "retry"}},
		{"retry fails", `{"error":"down","code":"internal"}`, 502, map[string]any{"error": "retry failed"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, `{"status":"free","active":true}`)
			g.Answer(t, g.Svc.Config.Subjects.Dashboard+".lifecycle_retry", c.reply)
			g.Client.PostJSON("/?/retry", map[string]string{}).AssertStatus(c.status).AssertExactJSON(c.want)
		})
	}
}

func TestOverviewActionsRedirectDelegatesAndRejectUnknownNames(t *testing.T) {
	delegateRig(t).Client.PostJSON("/?/restart", map[string]string{}).AssertRedirect("/commands")
	owner := tests.NewRig(t, nil)
	owner.AnswerState(t, `{"status":"free","active":true}`)
	owner.Client.PostJSON("/?/nope", map[string]string{}).AssertNotFound()
}

func TestOverviewWelcomeRedirect(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	g.Client.Get("/?welcome=1").AssertRedirect("/welcome")
}
