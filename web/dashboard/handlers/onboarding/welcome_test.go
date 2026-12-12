// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package onboarding_test

import (
	"net/http"
	"net/url"
	"testing"

	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/tests"
)

const (
	acceptedState   = `{"status":"free","active":true}`
	unacceptedState = `{"status":"free","active":true,"terms_version":"","onboarded":false}`
)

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

type welcomeLoad struct {
	name     string
	rig      string
	state    string
	location string
	accepted bool
}

var welcomeLoads = []welcomeLoad{
	{"owner with unreadable terms still gets a consent form", "owner", unacceptedState, "", false},
	{"accepted owner", "owner", acceptedState, "", true},
	{"delegate is sent to the dashboard", "delegate", unacceptedState, "/", false},
	{"impersonation is sent to the dashboard", "viewas", unacceptedState, "/", false},
}

func TestWelcomeLoad(t *testing.T) {
	for _, c := range welcomeLoads {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t, c.rig)
			g.AnswerState(t, c.state)
			res := g.Client.Get("/welcome")
			if c.location != "" {
				res.AssertStatus(http.StatusSeeOther).AssertRedirect(c.location)
				return
			}
			res.AssertInertia("Welcome").AssertProp("accepted", c.accepted)
			if c.accepted {
				res.AssertProp("consent", nil)
			}
		})
	}
}

type welcomeAction struct {
	name    string
	rig     string
	action  string
	form    url.Values
	state   string
	answers bool
	status  int
}

var chosen = url.Values{"preset": {"quiet"}}

var welcomeActions = []welcomeAction{
	{"done without accepted terms", "owner", "done", chosen, unacceptedState, false, 400},
	{"finishImport without accepted terms", "owner", "finishImport", chosen, unacceptedState, false, 400},
	{"done without a preset", "owner", "done", url.Values{}, acceptedState, false, 400},
	{"finishImport as a delegate", "delegate", "finishImport", chosen, acceptedState, false, 403},
	{"replay before terms", "owner", "replay", url.Values{"answer": {"yes"}}, unacceptedState, false, 400},
	{"marketing as a delegate", "delegate", "marketing", url.Values{"answer": {"yes"}}, acceptedState, false, 403},
	{"link before terms", "owner", "link", url.Values{"feature": {"valorant"}, "account": {"Frosty#EUW1"}}, unacceptedState, false, 400},
	{"link an unknown feature", "owner", "link", url.Values{"feature": {"fortnite"}, "account": {"Ninja"}}, acceptedState, false, 400},
	{"link a blank account", "owner", "link", url.Values{"feature": {"valorant"}, "account": {"  "}}, acceptedState, false, 400},
	{"link as a delegate", "delegate", "link", url.Values{"feature": {"mcsr"}, "account": {"Ninja"}}, acceptedState, false, 403},
	{"finishImport save fails", "owner", "finishImport", chosen, acceptedState, false, 502},
	{"finishImport saves", "owner", "finishImport", chosen, acceptedState, true, 200},
}

func TestWelcomeActions(t *testing.T) {
	for _, c := range welcomeActions {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t, c.rig)
			g.AnswerState(t, c.state)
			if c.answers {
				g.Answer(t, g.Svc.Config.Subjects.Dashboard+".onboarded_set", `{}`)
			}
			client := g.Client.WithHeader("Accept", "application/json").WithHeader("Referer", "/welcome")
			res := client.Post("/welcome?/"+c.action, c.form)
			if res.Status != c.status {
				t.Errorf("status = %d, want %d (body %.200s)", res.Status, c.status, res.Body)
			}
		})
	}
}

func TestDesktopReturnIsConsumedOnlyOnSuccessfulSetup(t *testing.T) {
	g := newRig(t, "owner")
	g.AnswerState(t, acceptedState)
	g.Answer(t, g.Svc.Config.Subjects.Dashboard+".onboarded_set", `{}`)
	device := authorizePath + "?" + authorizeValues(nil).Encode()
	current := session.New(session.Session{UserID: g.UID, Login: "streamer"}, session.TTL)
	client := g.Client.WithSession(map[string]any{session.Key: current, session.DesktopReturn: device}).WithHeader("Accept", "application/json")
	client.Post("/welcome?/done", nil).AssertStatus(400).AssertSessionHas(session.DesktopReturn, device)
	client.Post("/welcome?/finishImport", nil).AssertOK().AssertJSONPath("next", device)
	client.Post("/welcome?/finishImport", nil).AssertOK().AssertJSONPath("next", "")
}

func TestWelcomeAsksForAnalyticsOnlyWhenUnanswered(t *testing.T) {
	cases := []struct {
		name  string
		state string
		want  bool
	}{
		{"unanswered", `{"terms_version":"2026-12","onboarded":false,"session_replay":null}`, true},
		{"declined", `{"terms_version":"2026-12","onboarded":false,"session_replay":false}`, false},
		{"accepted", `{"terms_version":"2026-12","onboarded":false,"session_replay":true}`, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t, "owner")
			g.AnswerState(t, c.state)
			g.Client.Get("/welcome").AssertInertia("Welcome").AssertProp("askReplay", c.want)
		})
	}
}
