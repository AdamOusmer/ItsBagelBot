// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package lights_test

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/tests"
)

const (
	stateValue  = "state-token"
	stateCookie = "hue_oauth_state"
	callback    = "/hue/callback?code=c&state=" + stateValue
	granted     = `{"refresh_token":"r","app_key":"k"}`
)

func hueRig(t *testing.T) *tests.Rig {
	t.Helper()
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	return g
}

func TestHueCallback(t *testing.T) {
	cases := []struct {
		name, path, stored, exchange, store, want string
		writes                                    int
	}{
		{"connects", callback, stateValue, granted, `{}`, "/hue?connected=1", 1},
		{"sign-in refused by Hue", callback, stateValue, `{"error":"oauth"}`, `{}`, "/hue?e=oauth", 0},
		{"no bridge to register on", callback, stateValue, `{"error":"bridge"}`, `{}`, "/hue?e=bridge", 0},
		{"connection not stored", callback, stateValue, granted, `{"error":"down","code":"internal"}`, "/hue?e=store", 1},
		{"declined", "/hue/callback?error=access_denied&state=" + stateValue, stateValue, granted, `{}`, "/hue?e=declined", 0},
		{"provider error", "/hue/callback?error=server_error&state=" + stateValue, stateValue, granted, `{}`, "/hue?e=oauth", 0},
		{"no code", "/hue/callback?state=" + stateValue, stateValue, granted, `{}`, "/hue?e=state", 0},
		{"state mismatch", callback, "other", granted, `{}`, "/hue?e=state", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := hueRig(t)
			subjects := g.Svc.Config.Subjects
			g.Answer(t, subjects.Gossip+".hue.exchange", c.exchange)
			g.Answer(t, subjects.HueKey+".set", c.store)
			g.Client.WithCookie(stateCookie, c.stored+":"+g.UID).Get(c.path).AssertRedirect(c.want)
			stored := g.Seen(subjects.HueKey + ".set")
			require.Len(t, stored, c.writes)
			for _, body := range stored {
				assert.JSONEq(t, `{"user_id":"`+g.UID+`","refresh_token":"r","app_key":"k"}`, body)
			}
		})
	}
}

func TestHueCallbackForAnotherAccountLeavesTheAttemptAlone(t *testing.T) {
	g := hueRig(t)
	response := g.Client.WithCookie(stateCookie, stateValue+":other").Get(callback).AssertRedirect("/hue?e=state")
	response.AssertCookieMissing(stateCookie)
	assert.Empty(t, g.Seen(g.Svc.Config.Subjects.Gossip+".hue.exchange"))
}

func TestHueConnect(t *testing.T) {
	g := hueRig(t)
	g.Svc.Config.HueClientID = ""
	g.Client.Get("/hue/connect").AssertRedirect("/hue?e=unconfigured")

	g.Svc.Config.HueClientID = "client"
	target, err := url.Parse(g.Client.Get("/hue/connect").AssertStatus(302).Header.Get("Location"))
	require.NoError(t, err)
	query := target.Query()
	assert.Equal(t, "https://api.meethue.com/v2/oauth2/authorize", "https://"+target.Host+target.Path)
	assert.Equal(t, []string{"client", "code"}, []string{query.Get("client_id"), query.Get("response_type")})
	assert.GreaterOrEqual(t, len(query.Get("state")), 32)
}

func TestHueSignInRequiresOwnerAccess(t *testing.T) {
	g := tests.NewDelegateRig(t, func(s *session.Session) { s.Sections = []string{"modules"} })
	g.AnswerState(t, `{"status":"free","active":true}`)
	g.Client.Get("/hue/connect").AssertRedirect("/")
	g.Client.WithCookie(stateCookie, stateValue+":"+g.OwnerID).Get(callback).AssertRedirect("/")
	g.Client.Get("/hue").AssertOK().AssertInertia("Hue").AssertProp("handoffUrl", "http://example.com/hue")
}

func TestHuePageReportsTheConnection(t *testing.T) {
	cases := []struct {
		name, status, path string
		want               map[string]any
	}{
		{"connected", `{"present":true}`, "/hue?connected=1",
			map[string]any{"keyPresent": true, "keyUnknown": false, "needsReconnect": false, "justConnected": true, "problem": "", "handoffUrl": ""}},
		{"sign-in expired", `{"present":true,"needs_reconnect":true}`, "/hue", map[string]any{"keyPresent": true, "needsReconnect": true}},
		{"not connected", `{"present":false}`, "/hue?e=bridge", map[string]any{"keyPresent": false, "problem": "bridge"}},
		{"status unavailable", `{"error":"down","code":"internal"}`, "/hue?e=made-up", map[string]any{"keyPresent": false, "keyUnknown": true, "problem": ""}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := hueRig(t)
			subjects := g.Svc.Config.Subjects
			g.Answer(t, subjects.HueKey+".status", c.status)
			g.Answer(t, subjects.Projector+".modules.get", `{"modules":[{"name":"hue","is_enabled":true,"configs":{}}]}`)
			page := g.Client.Get(c.path).AssertOK().AssertInertia("Hue").AssertProp("enabled", true)
			for prop, want := range c.want {
				page.AssertProp(prop, want)
			}
		})
	}
}

func TestLightRewardsSaveToTheirOwnModule(t *testing.T) {
	form := map[string]string{"device": "d1", "sku": "room", "deviceName": "Studio", "title": "Colour it", "cost": "500", "color": "#9147ff", "cooldown": "0", "onRedeem": "fulfill"}
	for _, module := range []string{"govee", "hue"} {
		t.Run(module, func(t *testing.T) {
			g := hueRig(t)
			subjects := g.Svc.Config.Subjects
			g.Answer(t, subjects.Projector+".modules.get", `{"modules":[{"name":"`+module+`","is_enabled":true,"configs":{}}]}`)
			g.Answer(t, subjects.GoveeKey+".status", `{"present":true}`)
			g.Answer(t, subjects.HueKey+".status", `{"present":true}`)
			g.Answer(t, subjects.OutgressRPC+".channelpoints.create", `{"reward":{"id":"rw-1","title":"Colour it","cost":500}}`)
			g.Answer(t, subjects.Projector+".modules.replace", `{}`)
			g.Answer(t, subjects.Modules+".patch", `{"rev":1}`)
			g.Client.PostJSON("/"+module+"?/saveReward", form).AssertOK().AssertJSONPath("ok", true)
			writes := g.Seen(subjects.Modules + ".patch")
			require.Len(t, writes, 1)
			assert.Contains(t, writes[0], `"name":"`+module+`"`)
			assert.Contains(t, writes[0], `"rewardId":"rw-1"`)
		})
	}
}

func TestHueDisconnect(t *testing.T) {
	g := hueRig(t)
	clear := g.Svc.Config.Subjects.HueKey + ".clear"
	g.Answer(t, clear, `{}`)
	g.Client.PostJSON("/hue?/disconnect", map[string]string{}).AssertOK().AssertJSONPath("ok", true)
	assert.Equal(t, []string{`{"user_id":"` + g.UID + `"}`}, g.Seen(clear))
	g.Client.PostJSON("/govee?/disconnect", map[string]string{}).AssertNotFound()
}
