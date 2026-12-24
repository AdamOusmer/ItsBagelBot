// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"encoding/base64"
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/dashboard/services"
	"ItsBagelBot/web/dashboard/tests"
)

const signInClientID = "dashboard-client"

func signInIDToken(t *testing.T, userID, nonce string) string {
	t.Helper()
	payload, err := json.Marshal(map[string]any{
		"sub": userID, "aud": signInClientID, "iss": "https://id.twitch.tv/oauth2", "nonce": nonce, "exp": time.Now().Add(time.Hour).Unix(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return "e30." + base64.RawURLEncoding.EncodeToString(payload) + ".sig"
}

func TestSignInStartsAStreamerSession(t *testing.T) {
	botID := consoletest.UniqueID()
	for _, account := range []struct{ login, userID string }{
		{"itsbagelbot", botID},
		{"streamer", consoletest.UniqueID()},
	} {
		t.Run(account.login, func(t *testing.T) {
			client, conn := tests.NewWithNATS(t, laraveltest.Env(map[string]string{
				"TWITCH_BOT_USER_ID": botID, "TWITCH_CLIENT_ID": signInClientID, "TWITCH_CLIENT_SECRET": "secret",
			}))
			client = client.WithoutRedirects()
			dashboard := services.From(client.Context()).Config.Subjects.Dashboard
			replies := consoletest.NewReplies(conn)
			replies.Answer(t, dashboard+".state_get", tests.WithConsent(t, `{"username":"`+account.login+`","status":"free","active":true}`))
			replies.Answer(t, dashboard+".upsert_user", `{"ok":true}`)
			replies.Answer(t, dashboard+".grant_save", `{"ok":true}`)
			replies.Answer(t, dashboard+".voice_get", `{"reason":"no_plan"}`)

			authorize, err := url.Parse(client.Get("/auth/login").Header.Get("Location"))
			if err != nil {
				t.Fatal(err)
			}
			sent := authorize.Query()
			twitch := httpclienttest.New(client)
			twitch.Respond("id.twitch.tv/oauth2/token", httpclienttest.JSON(map[string]any{
				"access_token": "access-token", "refresh_token": "refresh-token", "scope": kit.TwitchScopes(nil),
				"id_token": signInIDToken(t, account.userID, sent.Get("nonce")),
			}))
			twitch.Respond("api.twitch.tv/helix/users", httpclienttest.JSON(map[string]any{
				"data": []map[string]string{{"login": account.login, "display_name": account.login}},
			}))

			client.Get("/auth/callback?code=code&state=" + url.QueryEscape(sent.Get("state"))).AssertRedirect("/")
			client.Get("/voice").AssertOK().AssertInertia("Voice").
				AssertProp("board", account.userID).AssertProp("role", "streamer").AssertProp("delegateOf", nil)
			saved := strings.Join(replies.Seen(dashboard+".grant_save"), "")
			if !strings.Contains(saved, `"broadcaster_user_id":"`+account.userID+`"`) {
				t.Errorf("grant_save = %q, want the grant of %s", saved, account.userID)
			}
		})
	}
}
