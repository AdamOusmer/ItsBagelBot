// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automations_test

import (
	"encoding/json"
	"testing"

	"ItsBagelBot/web/dashboard/tests"
)

var automationDraft = map[string]string{
	"id": "qa", "name": "QA recipe", "revision": "8",
	"definition": `{"version":1,"trigger":{"type":"manual"},"actions":[]}`,
}

func TestAutomationWritesReturnTheStoredRevision(t *testing.T) {
	cases := []struct {
		name, path, subject string
		form                map[string]string
	}{
		{"toggle", "/automations?/setEnabled", "set_enabled", map[string]string{"id": "qa", "revision": "8"}},
		{"save", "/automations/qa?/save", "upsert", automationDraft},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			g := premiumRig(t)
			g.Answer(t, g.Svc.Config.Subjects.Modules+".automation."+tt.subject,
				`{"automation":{"id":"qa","name":"QA recipe","revision":9,"enabled":false}}`)
			res := g.Client.PostJSON(tt.path, tt.form).AssertOK()
			var reply struct {
				OK       bool  `json:"ok"`
				Revision int64 `json:"revision"`
			}
			if err := json.Unmarshal([]byte(res.Body), &reply); err != nil {
				t.Fatal(err)
			}
			if !reply.OK || reply.Revision != 9 {
				t.Fatalf("got %s, want success with revision 9", res.Body)
			}
		})
	}
}

func TestAutomationActionsStayOnTheirOwnRoutes(t *testing.T) {
	g := premiumRig(t)
	for _, path := range []string{"/automations?/save", "/automations/qa?/setEnabled", "/automations/qa?/remove"} {
		g.Client.PostJSON(path, map[string]string{}).AssertNotFound()
	}
}

func TestLockedAutomationPagesRedirectAndActionsStayInPlace(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	client := g.Client.WithCookie("locale", "fr")
	client.Get("/automations").AssertRedirect("/modules")
	client.Get("/automations/qa").AssertRedirect("/modules")
	message := g.Svc.Catalog.Translate("fr", "serverErrors.premiumOnly", nil)
	for _, path := range []string{
		"/automations?/toggle", "/automations?/setEnabled", "/automations?/remove",
		"/automations?/run", "/automations/qa?/run", "/automations/qa?/save",
	} {
		client.PostJSON(path, automationDraft).AssertForbidden().AssertJSONPath("error", message)
	}
}

func TestAutomationSaveRejectsLockedAndStaleDrafts(t *testing.T) {
	for _, tc := range []struct {
		name, state    string
		status, writes int
	}{
		{"free", `{"status":"free","active":true}`, 403, 0},
		{"stale", `{"status":"paid","active":true}`, 409, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, tc.state)
			subject := g.Svc.Config.Subjects.Modules + ".automation.upsert"
			g.Answer(t, subject, `{"conflict":true}`)
			g.Client.PostJSON("/automations/qa?/save", automationDraft).AssertStatus(tc.status).AssertJSONPath("ok", false)
			if calls := len(g.Seen(subject)); calls != tc.writes {
				t.Errorf("upsert calls = %d, want %d", calls, tc.writes)
			}
		})
	}
}

func TestAutomationFormReturnsErrorsToTheEditor(t *testing.T) {
	const editor = "/automations/new"
	client := premiumRig(t).Client.WithHeader("Referer", editor)
	client.Post(editor+"?/save", nil).AssertRedirect(editor)
	client.Get(editor).AssertInertia("AutomationEditor").AssertFlash("form.status", 400).AssertFlash("form.data.ok", false)
}
