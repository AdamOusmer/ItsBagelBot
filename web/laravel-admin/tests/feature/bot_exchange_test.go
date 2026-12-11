// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/laravel-admin/services"
	admintests "ItsBagelBot/web/laravel-admin/tests"
	"ItsBagelBot/web/laravel/tests"
)

const (
	botID       = "configured-bot"
	botClientID = "bot-client"
	twitchIss   = "https://id.twitch.tv/oauth2"
)

type botExchange struct {
	name      string
	botConfig string
	claims    map[string]any
	scopes    []string
	state     string
	saveDown  bool
	want      string
	exchanged bool
}

var botExchanges = []botExchange{
	{name: "stores the bot token", want: "/auth/bot/done?ok=1", exchanged: true},
	{name: "stores the bot token with trimmed configuration", botConfig: " configured-bot ", want: "/auth/bot/done?ok=1", exchanged: true},
	{name: "stores the bot token with a matching audience list", claims: map[string]any{"aud": []string{"other-client", botClientID}}, want: "/auth/bot/done?ok=1", exchanged: true},
	{name: "rejects a different Twitch account", claims: map[string]any{"sub": "other-account"}, want: "/auth/bot/done?e=account", exchanged: true},
	{name: "refuses a token without chatter access", scopes: []string{"openid"}, want: "/auth/bot/done?e=scope", exchanged: true},
	{name: "rejects mismatched OAuth state", state: "other-state", want: "/auth/bot/done?e=state"},
	{name: "rejects a mismatched audience", claims: map[string]any{"aud": "mismatch"}, want: "/auth/bot/done?e=state", exchanged: true},
	{name: "rejects a mismatched issuer", claims: map[string]any{"iss": "mismatch"}, want: "/auth/bot/done?e=state", exchanged: true},
	{name: "rejects a mismatched nonce", claims: map[string]any{"nonce": "mismatch"}, want: "/auth/bot/done?e=state", exchanged: true},
	{name: "rejects an audience list missing the bot client", claims: map[string]any{"aud": []string{"other-client"}}, want: "/auth/bot/done?e=state", exchanged: true},
	{name: "reports a users service outage as a save failure", saveDown: true, want: "/auth/bot/done?e=save", exchanged: true},
}

func idToken(claims map[string]any) string {
	payload, _ := codec.Marshal(claims)
	return "e30." + base64.RawURLEncoding.EncodeToString(payload) + ".sig"
}

func botEnv(c botExchange) laraveltest.Option {
	configured := botID
	if c.botConfig != "" {
		configured = c.botConfig
	}
	return laraveltest.Env(map[string]string{
		"TWITCH_BOT_USER_ID": configured, "DASHBOARD_TWITCH_CLIENT_ID": botClientID, "DASHBOARD_TWITCH_CLIENT_SECRET": "bot-secret",
	})
}

func tokenClaims(nonce string, override map[string]any) map[string]any {
	claims := map[string]any{"sub": botID, "aud": botClientID, "iss": twitchIss, "nonce": nonce, "exp": time.Now().Add(time.Hour).Unix()}
	for key, value := range override {
		claims[key] = value
	}
	return claims
}

// Original: web/admin/test/bot-callback.test.ts (account pinning, claims, scopes and save failure).
func TestBotOAuthExchange(t *testing.T) {
	for _, c := range botExchanges {
		t.Run(c.name, func(t *testing.T) {
			client, conn := admintests.NewWithNATS(t, botEnv(c))
			client = client.WithoutRedirects()
			twitch := httpclienttest.New(client)
			login := client.Get("/auth/bot/login").AssertStatus(http.StatusFound)
			authorize, err := url.Parse(login.Header.Get("Location"))
			if err != nil {
				t.Fatal(err)
			}
			scopes := c.scopes
			if scopes == nil {
				scopes = services.BotScopes
			}
			twitch.Respond("id.twitch.tv/oauth2/token", httpclienttest.JSON(map[string]any{
				"access_token": "access-token", "refresh_token": "refresh-token", "scope": scopes,
				"id_token": idToken(tokenClaims(authorize.Query().Get("nonce"), c.claims)),
			}))
			saved := tests.NewReplies(conn)
			if !c.saveDown {
				saved.Answer(t, "rpc.admin.user.bot_token_set", `{}`)
			}
			state := authorize.Query().Get("state")
			if c.state != "" {
				state = c.state
			}
			client.Get("/auth/bot/callback?code=code&state=" + url.QueryEscape(state)).AssertStatus(http.StatusFound).AssertRedirect(c.want)
			if got := len(twitch.Sent()) > 0; got != c.exchanged {
				t.Errorf("exchanged = %t, want %t", got, c.exchanged)
			}
			if wantSaved := c.want == "/auth/bot/done?ok=1"; wantSaved != strings.Contains(strings.Join(saved.Seen("rpc.admin.user.bot_token_set"), ""), `"access_token":"access-token"`) {
				t.Errorf("token saved = %t, want %t", !wantSaved, wantSaved)
			}
		})
	}
}
