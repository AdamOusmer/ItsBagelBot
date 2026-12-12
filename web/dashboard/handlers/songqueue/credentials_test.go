// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue_test

import (
	"encoding/base64"
	"testing"

	"go.laravel.com/httpclienttest"

	"ItsBagelBot/web/dashboard/platform/forms"
)

const (
	spotifyTokenURL = "https://accounts.spotify.com/api/token"
	testClientID    = "0123456789abcdef"
	testSecret      = "fedcba9876543210"
)

func TestSpotifyAppRequiresProviderAcceptance(t *testing.T) {
	token := httpclienttest.JSON(map[string]string{"access_token": "app-token"})
	for _, tc := range []struct {
		name           string
		response       httpclienttest.Response
		save           string
		status, writes int
	}{
		{"valid", token, "{}", 200, 1},
		{"storage refused", token, `{"error":"refused"}`, 400, 1},
		{"invalid client", httpclienttest.Status(400), "{}", 400, 0},
		{"wrong secret", httpclienttest.Status(401), "{}", 400, 0},
		{"app blocked", httpclienttest.Status(403), "{}", 400, 0},
		{"provider unavailable", httpclienttest.Status(503), "{}", 502, 0},
		{"provider throttled", httpclienttest.Status(429), "{}", 502, 0},
		{"empty token", httpclienttest.JSON(map[string]string{}), "{}", 502, 0},
		{"redirect", httpclienttest.Status(302).WithHeader("Location", "https://example.invalid"), "{}", 502, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := songRig(t)
			api := httpclienttest.New(g.Client).PreventStrayRequests().Respond(spotifyTokenURL, tc.response)
			subject := g.Svc.Config.Subjects.SpotifyKey + ".app.set"
			g.Answer(t, subject, tc.save)
			body := map[string]string{"client_id": " " + testClientID, "client_secret": testSecret + " "}
			res := g.Client.PostJSON("/songqueue?/saveApp", body).AssertStatus(tc.status)
			if tc.status == 200 {
				res.AssertHeader(forms.ResultHeader, "success").AssertExactJSON(map[string]any{"ok": true})
			} else {
				res.AssertHeader(forms.ResultHeader, "failure").AssertJSONPath("ok", false)
			}
			api.AssertSentCount(1)
			api.AssertSent(spotifyClientGrant)
			if got := len(g.Seen(subject)); got != tc.writes {
				t.Errorf("credential writes = %d, want %d", got, tc.writes)
			}
		})
	}
}

func spotifyClientGrant(r *httpclienttest.Request) bool {
	auth := "Basic " + base64.StdEncoding.EncodeToString([]byte(testClientID+":"+testSecret))
	return r.Method == "POST" && r.URL == spotifyTokenURL &&
		r.HasHeader("Authorization", auth) && string(r.Body) == "grant_type=client_credentials"
}
