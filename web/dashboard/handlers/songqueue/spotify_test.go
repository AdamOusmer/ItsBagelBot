// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/tests"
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
	back        string
	saved       string
	partial     string
}

const overlayBack = "/overlays/browse/spotify?style=pulse"

var callbackCases = []callbackCase{
	{name: "first overlay connection keeps requests off", path: callback, stored: stateValue, exchange: `{"refresh_token":"r"}`, want: overlayBack + "&connected=1", back: overlayBack, enables: 1, partial: `"configs":{"sr":{"allowOffline":false,"enabled":false,"perm":"everyone"}}`},
	{name: "existing overlay connection leaves request settings alone", path: callback, stored: stateValue, present: true, exchange: `{"refresh_token":"r"}`, want: overlayBack + "&connected=1", back: overlayBack},
	{name: "failed overlay connection keeps selection", path: callback, stored: stateValue, exchange: `{"error":"invalid_grant"}`, want: overlayBack + "&e=oauth", back: overlayBack},
	{name: "reject injected return parameters", path: callback, stored: stateValue, exchange: `{"error":"invalid_grant"}`, want: "/overlays/browse/spotify?e=oauth", back: overlayBack + "&next=bad"},
	{name: "first connect turns song requests on", path: callback, stored: stateValue, exchange: `{"refresh_token":"r","scopes":[]}`, want: "/songqueue?connected=1", enables: 1,
		partial: `"configs":{"sr":{"allowOffline":false,"enabled":true,"perm":"everyone"}}`},
	{name: "first connect keeps saved song request settings", path: callback, stored: stateValue, exchange: `{"refresh_token":"r","scopes":[]}`, want: "/songqueue?connected=1", enables: 1,
		saved: `{"sr":{"enabled":false,"perm":"mod","allowOffline":true}}`, partial: `"configs":{},"expected_rev":6`},
	{name: "connect started in onboarding returns to welcome", path: callback, stored: stateValue, present: true, exchange: `{"refresh_token":"r"}`, want: "/welcome?connected=1", back: "/welcome"},
	{name: "unknown return falls back to song requests", path: callback, stored: stateValue, present: true, exchange: `{"refresh_token":"r"}`, want: "/songqueue?connected=1", back: "https://evil.test"},
	{name: "failure in onboarding returns to welcome", path: callback, stored: stateValue, exchange: `{"error":"invalid_grant"}`, want: "/welcome?e=oauth", back: "/welcome"},
	{name: "reconnect keeps the switch", path: callback, stored: stateValue, present: true, exchange: `{"refresh_token":"r","scopes":[]}`, want: "/songqueue?connected=1"},
	{name: "free account is refused", path: callback, stored: stateValue, exchange: `{"error":"premium"}`, want: "/songqueue?e=premium"},
	{name: "unregistered account is refused", path: callback, stored: stateValue, present: true, exchange: `{"error":"not_registered"}`, want: "/songqueue?e=not_registered"},
	{name: "app owner without Premium is refused", path: callback, stored: stateValue, exchange: `{"error":"owner_premium"}`, want: "/welcome?e=owner_premium", back: "/welcome"},
	{name: "no new token but one stored", path: callback, stored: stateValue, present: true, exchange: `{}`, want: "/songqueue?connected=1"},
	{name: "no new token and none stored", path: callback, stored: stateValue, exchange: `{}`, want: "/songqueue?e=notoken"},
	{name: "keys rejected at token exchange", path: callback, stored: stateValue, exchange: `{"error":"invalid_client"}`, want: "/songqueue?e=invalid_client"},
	{name: "keys rejected in onboarding", path: callback, stored: stateValue, exchange: `{"error":"invalid_client"}`, want: "/welcome?e=invalid_client", back: "/welcome"},
	{name: "keys rejected at consent", path: "/spotify/callback?error=invalid_client&state=" + stateValue, stored: stateValue, want: "/songqueue?e=invalid_client"},
	{name: "exchange refused", path: callback, stored: stateValue, exchange: `{"error":"invalid_grant"}`, want: "/songqueue?e=oauth"},
	{name: "status unreachable", path: callback, stored: stateValue, statusReply: `{"error":"down","code":"internal"}`, exchange: `{}`, want: "/songqueue?e=store"},
	{name: "old decline", path: "/spotify/callback?error=access_denied&state=old", stored: stateValue, exchange: `{}`, want: "/songqueue?e=state"},
	{name: "state mismatch", path: callback, stored: "other", exchange: `{}`, want: "/songqueue?e=state"},
	{name: "state cookie missing", path: callback, exchange: `{}`, want: "/songqueue?e=state"},
	{name: "no code", path: "/spotify/callback?state=" + stateValue, stored: stateValue, exchange: `{}`, want: "/songqueue?e=state"},
	{name: "user declined", path: "/spotify/callback?error=access_denied&state=" + stateValue, stored: stateValue, exchange: `{}`, want: "/songqueue?e=declined"},
	{name: "provider error", path: "/spotify/callback?error=server_error&state=" + stateValue, stored: stateValue, exchange: `{}`, want: "/songqueue?e=oauth"},
}

func (c callbackCase) answer(t *testing.T, g *tests.Rig) {
	subjects := g.Svc.Config.Subjects
	status := c.statusReply
	if status == "" {
		status = fmt.Sprintf(`{"present":%t}`, c.present)
	}
	g.Answer(t, subjects.SpotifyKey+".status", status)
	g.Answer(t, subjects.SpotifyKey+".set", `{}`)
	g.Answer(t, subjects.Gossip+".spotify.exchange", c.exchange)
	g.Answer(t, subjects.Modules+".patch", `{"rev":1}`)
	rows := `{"modules":[]}`
	if c.saved != "" {
		rows = `{"modules":[{"name":"songqueue","is_enabled":false,"revision":6,"configs":` + c.saved + `}]}`
	}
	g.Answer(t, subjects.Modules+".list", rows)
}

func (c callbackCase) client(g *tests.Rig) *laraveltest.Client {
	client := g.Client
	if c.stored != "" {
		client = client.WithCookie("spotify_oauth_state", c.stored+":"+g.UID)
	}
	if c.back != "" {
		client = client.WithCookie("spotify_oauth_return", c.back)
	}
	return client
}

func (c callbackCase) checkWrites(t *testing.T, writes []string) {
	if len(writes) != c.enables {
		t.Fatalf("module writes = %d, want %d", len(writes), c.enables)
	}
	if len(writes) == 0 {
		return
	}
	if c.back == overlayBack && !strings.Contains(writes[0], `"is_enabled":false`) {
		t.Errorf("requests should be off: %s", writes[0])
	}
	if c.partial != "" && !strings.Contains(writes[0], c.partial) {
		t.Errorf("write %s lacks %s", writes[0], c.partial)
	}
}

func TestSpotifyCallback(t *testing.T) {
	for _, c := range callbackCases {
		t.Run(c.name, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, `{"status":"paid","active":true}`)
			c.answer(t, g)
			c.client(g).Get(c.path).AssertStatus(302).AssertRedirect(c.want)
			c.checkWrites(t, g.Seen(g.Svc.Config.Subjects.Modules+".patch"))
		})
	}
}

func TestSpotifyConsentRequiresOwnerAccess(t *testing.T) {
	for _, section := range []string{"commands", "modules"} {
		t.Run(section, func(t *testing.T) {
			g := tests.NewDelegateRig(t, func(s *session.Session) { s.Sections = []string{section} })
			g.AnswerState(t, paidState)
			g.Client.Get("/spotify/connect").AssertRedirect("/")
			g.Client.WithCookie("spotify_oauth_state", stateValue+":"+g.OwnerID).Get(callback).AssertRedirect("/")
		})
	}
}

func TestSpotifyCallbackAfterSwitchingAccountsLeavesTheNewAttemptAlone(t *testing.T) {
	g := songRig(t)
	client := g.Client.WithCookie("spotify_oauth_state", stateValue+":other")
	response := client.Get(callback).AssertRedirect("/songqueue?e=state")
	response.AssertCookieMissing("spotify_oauth_state").AssertCookieMissing("spotify_oauth_return")
	if got := g.Seen(g.Svc.Config.Subjects.Gossip + ".spotify.exchange"); len(got) != 0 {
		t.Fatal("exchanged a code for the wrong account")
	}
}
