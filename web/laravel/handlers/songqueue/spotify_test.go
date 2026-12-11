// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue_test

import (
	"fmt"
	"testing"

	"ItsBagelBot/web/laravel/platform/session"
	"ItsBagelBot/web/laravel/tests"
)

const (
	stateValue = "state-token"
	callback   = "/spotify/callback?code=c&state=" + stateValue
)

type callbackCase struct {
	name        string
	path        string
	stored      string
	present     bool
	statusReply string
	exchange    string
	want        string
	enables     int
}

var callbackCases = []callbackCase{
	{name: "first connect turns song requests on", path: callback, stored: stateValue, exchange: `{"refresh_token":"r","scopes":[]}`, want: "/songqueue?connected=1", enables: 1},
	{name: "reconnect keeps the switch", path: callback, stored: stateValue, present: true, exchange: `{"refresh_token":"r","scopes":[]}`, want: "/songqueue?connected=1"},
	{name: "warning is passed on", path: callback, stored: stateValue, present: true, exchange: `{"refresh_token":"r","warning":"owner_premium"}`, want: "/songqueue?connected=1&w=owner_premium"},
	{name: "no new token but one stored", path: callback, stored: stateValue, present: true, exchange: `{}`, want: "/songqueue?connected=1"},
	{name: "no new token and none stored", path: callback, stored: stateValue, exchange: `{}`, want: "/songqueue?e=notoken"},
	{name: "exchange refused", path: callback, stored: stateValue, exchange: `{"error":"invalid_grant"}`, want: "/songqueue?e=oauth"},
	{name: "status unreachable", path: callback, stored: stateValue, statusReply: `{"error":"down","code":"internal"}`, exchange: `{}`, want: "/songqueue?e=store"},
	{name: "state mismatch", path: callback, stored: "other", exchange: `{}`, want: "/songqueue?e=state"},
	{name: "state cookie missing", path: callback, exchange: `{}`, want: "/songqueue?e=state"},
	{name: "no code", path: "/spotify/callback?state=" + stateValue, stored: stateValue, exchange: `{}`, want: "/songqueue?e=state"},
	{name: "user declined", path: "/spotify/callback?error=access_denied", stored: stateValue, exchange: `{}`, want: "/songqueue?e=declined"},
	{name: "provider error", path: "/spotify/callback?error=server_error", stored: stateValue, exchange: `{}`, want: "/songqueue?e=oauth"},
}

func TestSpotifyCallback(t *testing.T) {
	for _, c := range callbackCases {
		t.Run(c.name, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, `{"status":"paid","active":true}`)
			subjects := g.Svc.Config.Subjects
			status := c.statusReply
			if status == "" {
				status = fmt.Sprintf(`{"present":%t}`, c.present)
			}
			g.Answer(t, subjects.SpotifyKey+".status", status)
			g.Answer(t, subjects.SpotifyKey+".set", `{}`)
			g.Answer(t, subjects.Gossip+".spotify.exchange", c.exchange)
			g.Answer(t, subjects.Modules+".patch", `{"rev":1}`)
			client := g.Client
			if c.stored != "" {
				client = client.WithCookie("spotify_oauth_state", c.stored)
			}
			client.Get(c.path).AssertStatus(302).AssertRedirect(c.want)
			if got := len(g.Seen(subjects.Modules + ".patch")); got != c.enables {
				t.Errorf("module writes = %d, want %d", got, c.enables)
			}
		})
	}
}

func TestSpotifyCallbackFollowsTheModuleGateForDelegates(t *testing.T) {
	g := tests.NewDelegateRig(t, func(s *session.Session) { s.Sections = []string{"commands"} })
	g.AnswerState(t, `{"status":"paid","active":true}`)
	g.Client.WithCookie("spotify_oauth_state", stateValue).Get(callback).AssertRedirect("/")
}
