// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overview_test

import (
	"encoding/json"
	"maps"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/i18n"
	"ItsBagelBot/internal/domain/outgress"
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
