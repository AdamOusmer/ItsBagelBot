// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package auth_test

import (
	"net/url"
	"strings"
	"testing"

	"ItsBagelBot/web/dashboard/platform/cookies"
	"ItsBagelBot/web/dashboard/platform/oauth"
	"ItsBagelBot/web/dashboard/tests"
)

func TestLoginCarriesTheViaMarkerInTheState(t *testing.T) {
	cases := []struct{ query, suffix string }{
		{"?via=claude", ".claude"},
		{"?via=unknownvia", ".none"},
		{"", ".none"},
	}
	for _, c := range cases {
		res := tests.New(t).WithoutRedirects().Get("/auth/login" + c.query)
		location, err := url.Parse(res.Header.Get("Location"))
		if err != nil || !strings.HasSuffix(location.Query().Get("state"), c.suffix) {
			t.Errorf("%q: location %q, want state ending %s", c.query, res.Header.Get("Location"), c.suffix)
		}
	}
}

func TestLoginKeepsOnlySameSiteReturnPaths(t *testing.T) {
	cases := []struct {
		next string
		kept bool
	}{
		{"/commands", true},
		{"/modules?x=1", true},
		{"/login", false},
		{"/auth/login", false},
		{"/auth/callback?code=1", false},
		{"//evil", false},
		{"https://evil", false},
	}
	for _, c := range cases {
		res := tests.New(t).WithoutRedirects().Get("/auth/login?next=" + url.QueryEscape(c.next))
		var set string
		for _, line := range res.Header.Values("Set-Cookie") {
			if strings.HasPrefix(line, cookies.LoginNext+"=") {
				set = line
			}
		}
		live := set != "" && !strings.Contains(set, "Max-Age=0") && !strings.Contains(set, "Max-Age=-1")
		if live != c.kept {
			t.Errorf("next %q: cookie %q, kept = %v, want %v", c.next, set, live, c.kept)
		}
	}
}

func TestCallbackWithoutMatchingStateIsRefused(t *testing.T) {
	tests.New(t).WithoutRedirects().Get("/auth/callback?code=c&state=abc.claude").AssertRedirect("/login?e=state")
}

func TestAuthorizeURL(t *testing.T) {
	client := oauth.Client{ID: "cid", Secret: "s", RedirectURI: "https://dash.example/auth/callback"}
	raw := client.AuthorizeURL("state.none", "nonce1", []string{"openid", "user:read:email"})
	parsed, err := url.Parse(raw)
	if err != nil || !strings.HasPrefix(raw, "https://id.twitch.tv/oauth2/authorize?") {
		t.Fatalf("bad url %q: %v", raw, err)
	}
	want := map[string]string{
		"response_type": "code", "client_id": "cid", "state": "state.none", "scope": "openid user:read:email",
		"redirect_uri": "https://dash.example/auth/callback", "nonce": "nonce1",
	}
	for key, value := range want {
		if got := parsed.Query().Get(key); got != value {
			t.Errorf("%s = %q, want %q", key, got, value)
		}
	}
}

func TestRandomTokensDiffer(t *testing.T) {
	if a, b := oauth.RandomToken(16), oauth.RandomToken(16); a == b || len(a) != 22 {
		t.Errorf("tokens %q %q", a, b)
	}
}
