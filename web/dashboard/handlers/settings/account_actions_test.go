// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package settings_test

import (
	"net/url"
	"testing"
	"time"

	"ItsBagelBot/web/dashboard/tests"
)

type accountCase struct {
	name     string
	action   string
	viewAs   bool
	answers  func(g *tests.Rig) map[string]string
	status   int
	location string
	audited  bool
}

func deviceRevoked(g *tests.Rig) map[string]string {
	return map[string]string{g.Svc.Config.Subjects.DashboardDevice + ".revoke_all": `{}`}
}

func accountDeleted(g *tests.Rig) map[string]string {
	return map[string]string{g.Svc.Config.Subjects.Dashboard + ".delete_self": `{"ok":true}`}
}

func nothingAnswers(*tests.Rig) map[string]string { return nil }

var accountCases = []accountCase{
	{"signOutEverywhere: a failed device revoke keeps the user signed in", "signOutEverywhere", false, nothingAnswers, 502, "", false},
	{"signOutEverywhere: success signs out", "signOutEverywhere", false, deviceRevoked, 303, "/login?e=revoked", false},
	{"signOutEverywhere: a view-as session is audited", "signOutEverywhere", true, deviceRevoked, 303, "/login?e=revoked", true},
	{"delete: a failed delete keeps the account", "delete", false, nothingAnswers, 502, "", false},
	{"delete: success leaves for goodbye", "delete", false, accountDeleted, 302, "/goodbye", false},
}

func TestAccountActions(t *testing.T) {
	for _, c := range accountCases {
		t.Run(c.name, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			if c.viewAs {
				g = tests.NewViewAsRig(t, nil)
			}
			g.AnswerState(t, `{"status":"free","active":true}`)
			for subject, reply := range c.answers(g) {
				g.Answer(t, subject, reply)
			}
			auditSubject := g.Svc.Config.Subjects.Audit + ".append"
			g.Answer(t, auditSubject, `{}`)
			client := g.Client.WithHeader("Accept", "application/json").WithHeader("Referer", "/settings")
			res := client.Post("/settings?/"+c.action, url.Values{})
			if res.Status != c.status {
				t.Fatalf("status = %d, want %d (body %.200s)", res.Status, c.status, res.Body)
			}
			if got := res.Header.Get("Location"); got != c.location {
				t.Errorf("location = %q, want %q", got, c.location)
			}
			if audited := waitSeen(g, auditSubject); audited != c.audited {
				t.Errorf("audited = %t, want %t", audited, c.audited)
			}
		})
	}
}

func waitSeen(g *tests.Rig, subject string) bool {
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if len(g.Seen(subject)) > 0 {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}
