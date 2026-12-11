// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package consent_test

import (
	"net/http"
	"testing"

	"ItsBagelBot/web/dashboard/tests"
)

const (
	unaccepted = `{"terms_version":"","onboarded":false}`
	unanswered = `{"terms_version":"2026-12","onboarded":true,"marketing_status":"none"}`
	answered   = `{"terms_version":"2026-12","onboarded":true,"marketing_status":"withdrawn","session_replay":false}`
	legacy     = `{"terms_version":"","onboarded":true,"marketing_status":"withdrawn","session_replay":false}`
)

type loadCase struct {
	name     string
	rig      string
	state    string
	screen   string
	location string
}

var loadCases = []loadCase{
	{"unaccepted owner sees the terms", "owner", unaccepted, "terms", ""},
	{"unanswered analytics alone", "owner", unanswered, "improve", ""},
	{"everything answered", "owner", answered, "", "/settings"},
	{"onboarded owner with legacy acceptance", "owner", legacy, "", "/settings"},
	{"delegate who never accepted terms accepts their own", "delegate", unaccepted, "terms", ""},
	{"delegate is never asked about analytics", "delegate", unanswered, "", "/settings"},
	{"view-as is never asked", "viewas", unaccepted, "", "/"},
}

func newRig(t *testing.T, kind string) *tests.Rig {
	t.Helper()
	switch kind {
	case "delegate":
		return tests.NewDelegateRig(t, nil)
	case "viewas":
		return tests.NewViewAsRig(t, nil)
	}
	return tests.NewRig(t, nil)
}

func TestConsentLoad(t *testing.T) {
	for _, c := range loadCases {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t, c.rig)
			g.AnswerState(t, c.state)
			res := g.Client.Get("/consent?next=%2Fsettings")
			if c.location != "" {
				res.AssertStatus(http.StatusSeeOther).AssertRedirect(c.location)
				return
			}
			res.AssertInertia("Consent").AssertProp("screen", c.screen).AssertProp("next", "/settings")
		})
	}
}

type answerCase struct {
	name   string
	rig    string
	action string
	state  string
	status int
}

var answerCases = []answerCase{
	{"analytics before the terms is refused", "owner", "replay", unaccepted, http.StatusBadRequest},
	{"a delegate cannot answer", "delegate", "replay", unanswered, http.StatusForbidden},
	{"view-as cannot answer", "viewas", "marketing", unanswered, http.StatusForbidden},
	{"unknown action", "owner", "other", unanswered, http.StatusNotFound},
}

func TestConsentAnswers(t *testing.T) {
	for _, c := range answerCases {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t, c.rig)
			g.AnswerState(t, c.state)
			client := g.Client.WithHeader("Accept", "application/json").WithHeader("Sec-Fetch-Site", "same-origin")
			res := client.PostJSON("/consent?/"+c.action, map[string]string{"answer": "yes"})
			if res.Status != c.status {
				t.Errorf("status = %d, want %d (body %.200s)", res.Status, c.status, res.Body)
			}
		})
	}
}
