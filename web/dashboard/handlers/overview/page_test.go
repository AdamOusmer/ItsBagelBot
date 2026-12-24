// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overview_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/i18n"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/session"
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

func connectionSubjects(g *tests.Rig) []string {
	subjects := g.Svc.Config.Subjects
	return []string{subjects.Outgress, subjects.Dashboard + ".active_set", subjects.Dashboard + ".lifecycle_retry"}
}

func connectionWrites(t *testing.T, g *tests.Rig) int {
	t.Helper()
	drain := rpc.Call{Subject: g.Svc.Config.Subjects.Outgress, Timeout: rpc.WriteTimeout}
	if _, err := rpc.Request[map[string]any](t.Context(), g.Svc.RPC, drain); err != nil {
		t.Fatal(err)
	}
	writes := -1
	for _, subject := range connectionSubjects(g) {
		writes += len(g.Seen(subject))
	}
	return writes
}

func requireConnectionStep(t *testing.T, g *tests.Rig, step string, accepted bool) {
	t.Helper()
	for _, subject := range connectionSubjects(g) {
		g.Answer(t, subject, `{}`)
	}
	status, want := 200, map[string]any{"ok": true, "action": step}
	if !accepted {
		status, want = 400, map[string]any{"error": g.Svc.Catalog.Translate(kit.DefaultLocale, "serverErrors.acceptAgreement", nil)}
	}
	g.Client.PostJSON("/?/"+step, map[string]string{}).AssertStatus(status).AssertExactJSON(want)
	if writes := connectionWrites(t, g); (writes > 0) != accepted {
		t.Errorf("connection writes = %d, accepted = %t", writes, accepted)
	}
}

const (
	pendingState   = `{"status":"free","active":true,"terms_version":"","onboarded":false}`
	acceptedState  = `{"status":"free","active":true}`
	onboardedState = `{"status":"free","active":true,"terms_version":"","onboarded":true}`
)

func TestOverviewConnectionCheckFollowsTheTerms(t *testing.T) {
	cases := []struct {
		name, state string
		checked     bool
	}{
		{"before the owner accepts", pendingState, false},
		{"while the account state is unavailable", `{"error":"unavailable","code":"unavailable"}`, false},
		{"after the owner accepts", acceptedState, true},
		{"onboarded without a recorded version", onboardedState, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := tests.NewViewAsRig(t, nil)
			g.AnswerState(t, c.state)
			channel := g.Svc.Config.Subjects.OutgressRPC + ".channel.get"
			g.Answer(t, channel, `{"found":false}`)
			g.Client.Get("/").AssertOK().ReloadOnly("conn").AssertOK()

			want := []string{fmt.Sprintf(`{"broadcaster_id":%q}`, g.UID)}
			if c.checked {
				want = append(want, fmt.Sprintf(`{"broadcaster_id":%q,"verify":true,"repair":true}`, g.UID))
			}
			if got := g.Seen(channel); !slices.Equal(got, want) {
				t.Errorf("channel requests = %v, want %v", got, want)
			}
		})
	}
}

func TestOverviewConnectionStepsFollowTheTerms(t *testing.T) {
	joining := []string{"retry", "enableAndVerify", "enable", "restart", "testChat"}
	cases := []struct {
		name     string
		newRig   func(*testing.T, func(*session.Session)) *tests.Rig
		state    string
		steps    []string
		accepted bool
	}{
		{"owner before accepting", tests.NewRig, pendingState, joining, false},
		{"staff view-as before the owner accepts", tests.NewViewAsRig, pendingState, joining, false},
		{"staff view-as after the owner accepts", tests.NewViewAsRig, acceptedState, joining, true},
		{"owner onboarded without a recorded version", tests.NewRig, onboardedState, joining, true},
		{"disconnect before accepting", tests.NewRig, pendingState, []string{"disconnect"}, true},
	}
	for _, c := range cases {
		for _, step := range c.steps {
			t.Run(c.name+"/"+step, func(t *testing.T) {
				g := c.newRig(t, nil)
				g.AnswerState(t, c.state)
				requireConnectionStep(t, g, step, c.accepted)
			})
		}
	}
}

func TestOverviewSendsATestChatMessage(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true,"locale":"fr","lifecycle":{"admission_generation":3}}`)
	sent := make(chan []byte, 1)
	g.AnswerFunc(t, g.Svc.Config.Subjects.Outgress, func(body []byte) string {
		sent <- body
		return ""
	})
	g.Client.PostJSON("/?/testChat", map[string]string{}).AssertOK().AssertExactJSON(map[string]any{"ok": true, "action": "testChat"})

	var body []byte
	select {
	case body = <-sent:
	case <-time.After(5 * time.Second):
		t.Fatal("no chat message was published")
	}
	var job outgress.Message
	var chat map[string]string
	if err := json.Unmarshal(body, &job); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(job.Payload, &chat); err != nil {
		t.Fatal(err)
	}
	if job.Type != outgress.TypeChat || job.AdmissionGeneration != 3 {
		t.Errorf("job = %+v", job)
	}
	want := map[string]string{"broadcaster_id": g.UID, "message": i18n.T("fr", i18n.KeyBotTestChat)}
	if !maps.Equal(chat, want) {
		t.Errorf("chat = %v, want %v", chat, want)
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
