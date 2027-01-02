// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package settings_test

import (
	"context"
	"net/url"
	"testing"
	"time"

	"go.uber.org/zap"

	"ItsBagelBot/web/console/platform/session"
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

func TestRefusedDeletionKeepsTheChannelConnected(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	g.Answer(t, g.Svc.Config.Subjects.Dashboard+".delete_self", `{"error":"account cannot be deleted","code":"forbidden"}`)
	channelJobs := g.Svc.Config.Subjects.Outgress
	g.Answer(t, channelJobs, `{}`)
	client := g.Client.WithHeader("Accept", "application/json").WithHeader("Referer", "/settings")
	client.Post("/settings?/delete", url.Values{}).AssertStatus(502)
	if waitSeen(g, channelJobs) {
		t.Errorf("channel jobs = %q, want none", g.Seen(channelJobs))
	}
}

var sessionEndings = map[string]func(*tests.Rig) map[string]string{
	"signOutEverywhere": deviceRevoked, "delete": accountDeleted,
}

func TestSessionsEndEvenWhenTheTabCloses(t *testing.T) {
	for action, answers := range sessionEndings {
		t.Run(action, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, `{"status":"free","active":true}`)
			var closeTab context.CancelFunc
			for subject, reply := range answers(g) {
				g.AnswerFunc(t, subject, func([]byte) string {
					closeTab()
					return reply
				})
			}
			client := g.Client.WithHeader("Accept", "application/json").WithHeader("Referer", "/settings").
				WithContext(func(ctx context.Context) context.Context {
					ctx, closeTab = context.WithCancel(ctx)
					return ctx
				})
			client.Post("/settings?/"+action, url.Values{})

			older := session.Session{UserID: g.UID, SID: "sid-older-" + g.UID, IssuedAt: time.Now().Unix() - 60}
			if !session.NewRevocations(g.Svc.Valkey, zap.NewNop()).IsRevoked(g.Client.Context(), older) {
				t.Fatal("an older session outlived the request")
			}
		})
	}
}

func TestEndedAccountsRefuseOlderSessions(t *testing.T) {
	for action, answers := range sessionEndings {
		t.Run(action, func(t *testing.T) {
			var older session.Session
			g := tests.NewRig(t, func(s *session.Session) {
				s.IssuedAt -= 60
				older = *s
			})
			g.AnswerState(t, `{"status":"paid","active":true}`)
			g.Answer(t, g.Svc.Config.Subjects.Dashboard+".voice_get", `{"reason":"no_plan"}`)
			for subject, reply := range answers(g) {
				g.Answer(t, subject, reply)
			}
			client := g.Client.WithHeader("Accept", "application/json").WithHeader("Referer", "/settings")
			client.Post("/settings?/"+action, url.Values{})

			older.SID = "sid-older-" + g.UID
			g.Client.WithSession(map[string]any{session.Key: older}).Get("/voice").AssertRedirect("/login?e=revoked")

			signedInAgain := older
			signedInAgain.SID, signedInAgain.IssuedAt = "sid-again-"+g.UID, time.Now().Unix()
			g.Client.WithSession(map[string]any{session.Key: signedInAgain}).Get("/voice").AssertOK()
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
