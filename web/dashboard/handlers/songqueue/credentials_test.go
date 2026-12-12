// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue_test

import (
	"encoding/json"
	"testing"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/web/dashboard/platform/forms"
)

const (
	testClientID = "0123456789abcdef"
	testSecret   = "fedcba9876543210"
)

func TestSpotifyAppRequiresProviderAcceptance(t *testing.T) {
	const accepted = `{"app_accepted":true}`
	unavailable := map[string]any{"ok": false, "error": "Could not update. Try again in a moment."}
	for _, tc := range []struct {
		name, check, save string
		status, writes    int
		header            string
		want              map[string]any
	}{
		{"valid", accepted, "{}", 200, 1, "success", map[string]any{"ok": true}},
		{"storage refused", accepted, `{"error":"refused"}`, 400, 1, "failure", map[string]any{"ok": false, "error": "refused"}},
		{"invalid client", `{"error":"invalid_client"}`, "{}", 400, 0, "failure", map[string]any{"ok": false, "code": "invalid_client"}},
		{"provider unavailable", `{"error":"unavailable"}`, "{}", 502, 0, "failure", unavailable},
		{"incomplete reply", "{}", "{}", 502, 0, "failure", unavailable},
		{"inconsistent reply", `{"error":"unavailable","app_accepted":true}`, "{}", 502, 0, "failure", unavailable},
		{"old provider", `{"error":"missing authorization code"}`, "{}", 502, 0, "failure", unavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := songRig(t)
			check := g.Svc.Config.Subjects.Gossip + ".spotify.exchange"
			save := g.Svc.Config.Subjects.SpotifyKey + ".app.set"
			g.Answer(t, check, tc.check)
			g.Answer(t, save, tc.save)
			body := map[string]string{"client_id": " " + testClientID, "client_secret": testSecret + " "}
			res := g.Client.PostJSON("/songqueue?/saveApp", body).AssertStatus(tc.status)
			res.AssertExactJSON(tc.want)
			res.AssertHeader(forms.ResultHeader, tc.header)
			assertAppCheck(t, g.Seen(check), g.UID)
			if got := len(g.Seen(save)); got != tc.writes {
				t.Errorf("credential writes = %d, want %d", got, tc.writes)
			}
		})
	}
}

func assertAppCheck(t *testing.T, requests []string, userID string) {
	t.Helper()
	if len(requests) != 1 {
		t.Fatalf("expected one app check, got %d", len(requests))
	}
	var check gossiprpc.Request
	if err := json.Unmarshal([]byte(requests[0]), &check); err != nil {
		t.Fatal(err)
	}
	want := gossiprpc.SpotifyApp{ClientID: testClientID, ClientSecret: testSecret}
	if check.SpotifyApp == nil || *check.SpotifyApp != want {
		t.Fatal("did not check the submitted app")
	}
	if check.ChannelID != userID || check.Code+check.RedirectURI != "" {
		t.Error("app check sent the wrong account or authorization grant")
	}
}
