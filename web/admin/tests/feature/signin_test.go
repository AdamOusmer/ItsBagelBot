// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"ItsBagelBot/internal/adminauth"

	admintests "ItsBagelBot/web/admin/tests"
	"ItsBagelBot/web/console/consoletest"
)

const signInClientID = "admin-client"

func TestSignInStartsANewPageHistory(t *testing.T) {
	client := admintests.NewRig(t, adminauth.Owner, nil, laraveltest.Env(map[string]string{
		"TWITCH_CLIENT_ID": signInClientID, "TWITCH_CLIENT_SECRET": "secret",
	})).Client
	authorize, err := url.Parse(client.Get("/auth/login").Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	sent := authorize.Query()
	twitch := httpclienttest.New(client)
	twitch.Respond("id.twitch.tv/oauth2/token", httpclienttest.JSON(map[string]any{
		"access_token": "access-token",
		"id_token":     idToken(tokenClaims(sent.Get("nonce"), map[string]any{"sub": consoletest.UniqueID(), "aud": signInClientID})),
	}))
	twitch.Respond("api.twitch.tv/helix/users", httpclienttest.JSON(map[string]any{
		"data": []map[string]string{{"login": "crumbs", "display_name": "Crumbs"}},
	}))

	client.Get("/auth/callback?code=code&state=" + url.QueryEscape(sent.Get("state"))).AssertRedirect("/")
	client.Get("/analytics").AssertInertia("Admin/Analytics").AssertSee(`"clearHistory":true`).AssertSee(`"encryptHistory":true`)
	client.Get("/analytics").AssertInertia("Admin/Analytics").AssertDontSee("clearHistory").AssertSee(`"encryptHistory":true`)
}

func TestPagesCarryTheSignedInAccount(t *testing.T) {
	g := admintests.NewRig(t, adminauth.Owner, nil)
	g.Client.Get("/analytics").AssertInertia("Admin/Analytics").AssertProp("accountId", g.UID)
	g.Client.Get("/missing/page/here").AssertInertia("Error").AssertProp("accountId", g.UID)
	admintests.New(t).Get("/login").AssertInertia("Auth/Login").AssertProp("accountId", "")
}
