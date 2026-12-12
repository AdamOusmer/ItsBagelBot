// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue_test

import (
	"encoding/json"
	"os"
	"testing"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/tests"
)

const (
	testClientID = "0123456789abcdef"
	testSecret   = "testTest1234Test"
)

func TestStaleBoardCannotReplaceSpotifyKeys(t *testing.T) {
	g := songRig(t)
	client := g.Client.WithHeader("X-Dashboard-Board", "previous-channel")
	body := map[string]string{"client_id": testClientID, "client_secret": testSecret}
	res := client.PostJSON("/songqueue?/saveApp", body)
	res.AssertStatus(409).AssertHeader(forms.ResultHeader, "failure").AssertExactJSON(map[string]any{
		"ok": false, "code": "board_changed", "error": "The active channel changed in another tab. Copy your edits before reloading.",
	})
	subjects := g.Svc.Config.Subjects
	if len(g.Seen(subjects.Gossip+".spotify.exchange"))+len(g.Seen(subjects.SpotifyKey+".app.set")) != 0 {
		t.Error("stale channel reached Spotify or storage")
	}
}

func TestSpotifyAppRequiresProviderAcceptance(t *testing.T) {
	const accepted = `{"app_accepted":true}`
	unavailable := map[string]any{"ok": false, "error": "We couldn’t verify your Spotify keys. Try again in a moment."}
	for _, tc := range []struct {
		name, check, save string
		status, writes    int
		header            string
		want              map[string]any
	}{
		{"valid", accepted, "{}", 200, 1, "success", map[string]any{"ok": true}},
		{"storage refused", accepted, `{"error":"refused"}`, 502, 1, "failure", map[string]any{"ok": false, "error": "We couldn’t save the Spotify keys. Try again in a moment."}},
		{"invalid client", `{"error":"invalid_client"}`, "{}", 400, 0, "failure", map[string]any{"ok": false, "code": "invalid_client", "error": "Spotify rejected these keys. Copy both keys from the same Spotify app."}},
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
			res := g.Client.WithHeader("X-Dashboard-Board", g.UID).PostJSON("/songqueue?/saveApp", body).AssertStatus(tc.status)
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

type credentialCase struct {
	Name, ID, Secret, Field, Key string
}

func TestSpotifyCredentialValidation(t *testing.T) {
	data, err := os.ReadFile("testdata/credentials.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []credentialCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			tc.submit(t, songRig(t))
		})
	}
}

func (tc credentialCase) submit(t *testing.T, g *tests.Rig) {
	t.Helper()
	check := g.Svc.Config.Subjects.Gossip + ".spotify.exchange"
	save := g.Svc.Config.Subjects.SpotifyKey + ".app.set"
	g.Answer(t, check, `{"app_accepted":true}`)
	g.Answer(t, save, "{}")
	body := map[string]string{"client_id": tc.ID, "client_secret": tc.Secret}
	res := g.Client.WithCookie("locale", "de").PostJSON("/songqueue?/saveApp", body)
	if tc.Field == "" {
		res.AssertOK().AssertExactJSON(map[string]any{"ok": true})
		return
	}
	label := map[string]string{"client_id": "Client-ID", "client_secret": "Client-Secret"}[tc.Field]
	message := g.Svc.Catalog.Translate("de", tc.Key, map[string]string{"field": label})
	res.AssertStatus(400).AssertHeader(forms.ResultHeader, "failure").
		AssertExactJSON(map[string]any{"ok": false, "field": tc.Field, "error": message})
	if len(g.Seen(check))+len(g.Seen(save)) != 0 {
		t.Error("invalid input reached Spotify or storage")
	}
}
