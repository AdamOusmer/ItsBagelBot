// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue_test

import (
	"testing"

	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/tests"
)

const paidState = `{"status":"paid","active":true}`

func songRig(t *testing.T) *tests.Rig {
	t.Helper()
	g := tests.NewRig(t, nil)
	g.AnswerState(t, paidState)
	return g
}

func TestSongqueueGateSendsDelegatesWithoutTheSectionHome(t *testing.T) {
	g := tests.NewDelegateRig(t, func(s *session.Session) { s.Sections = []string{"commands"} })
	g.AnswerState(t, paidState)
	g.Client.Get("/songqueue").AssertRedirect("/commands")
	g.Client.PostJSON("/songqueue?/toggle", map[string]string{}).AssertRedirect("/commands")
	g.Client.GetJSON("/songqueue/queue").AssertRedirect("/commands")
}

func TestSongqueuePageDegradesWhenTheModuleReadFails(t *testing.T) {
	g := songRig(t)
	g.Client.Get("/songqueue").AssertOK().AssertInertia("Songqueue").
		AssertProp("degraded", true).AssertProp("connected", false).AssertProp("redirectUri", "")
}

func TestSongqueueQueueRequiresASession(t *testing.T) {
	tests.New(t).WithoutRedirects().GetJSON("/songqueue/queue").AssertUnauthorized().AssertExactJSON(map[string]any{"queue": nil})
}

func TestSongqueueQueueIsNotCached(t *testing.T) {
	g := songRig(t)
	g.Client.GetJSON("/songqueue/queue").AssertOK().AssertHeader("Cache-Control", "no-store").AssertJSONPath("queue.up", []any{})
}

func TestSongqueueActionResults(t *testing.T) {
	cases := []struct {
		name, action string
		form         map[string]string
		status       int
		want         map[string]any
	}{
		{"malformed credentials", "saveApp", map[string]string{"client_id": "short", "client_secret": "x"}, 400,
			map[string]any{"ok": false, "error": "That does not look like a Client ID and Client Secret. Copy both again from your app's Settings page in the Spotify Developer Dashboard, with no spaces."}},
		{"backend failure", "skip", map[string]string{}, 502, map[string]any{"ok": false, "error": "Could not update. Try again in a moment."}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := songRig(t)
			g.Client.PostJSON("/songqueue?/"+c.action, c.form).AssertStatus(c.status).
				AssertHeader(forms.ResultHeader, "failure").AssertExactJSON(c.want)
		})
	}
}

func TestSongqueueUnknownActionIsNotFound(t *testing.T) {
	songRig(t).Client.PostJSON("/songqueue?/nope", map[string]string{}).AssertNotFound()
}

func TestTwitchReconnectRequiresTheAccountHolder(t *testing.T) {
	for _, tc := range []struct {
		name   string
		newRig func(*testing.T, func(*session.Session)) *tests.Rig
		self   bool
	}{
		{"owner", tests.NewRig, true},
		{"delegate", tests.NewDelegateRig, false},
		{"staff view-as", tests.NewViewAsRig, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := tc.newRig(t, func(s *session.Session) { s.Sections = []string{"songqueue"} })
			g.AnswerState(t, paidState)
			page := g.Client.Get("/songqueue").AssertOK().AssertInertia("Songqueue")
			if tc.self {
				page.AssertProp("twitchReconnectHref", "/auth/login?next=%2Fsongqueue&reauth=1")
			} else {
				page.AssertPropMissing("twitchReconnectHref")
			}
		})
	}
}
