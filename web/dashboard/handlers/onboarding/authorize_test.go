// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package onboarding_test

import (
	"fmt"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/tests"
)

const (
	goodChallenge = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
	goodRedirect  = "http://127.0.0.1:51123/callback"
	authorizePath = "/oauth/desktop/authorize"
)

var codeSeq atomic.Int64

func authorizeValues(overrides map[string]string) url.Values {
	values := url.Values{
		"response_type": {"code"}, "client_id": {"itsbagelbot-desktop"}, "redirect_uri": {goodRedirect},
		"code_challenge": {goodChallenge}, "code_challenge_method": {"S256"}, "state": {"xyz"},
		"device_name": {"Adam's MacBook"}, "platform": {"macos"},
	}
	for key, value := range overrides {
		if value == "" {
			values.Del(key)
			continue
		}
		values.Set(key, value)
	}
	return values
}

func TestAuthorizeRefusesFatalLinks(t *testing.T) {
	cases := map[string]map[string]string{
		"bad client":   {"client_id": "someone-else"},
		"bad redirect": {"redirect_uri": "https://evil.example/callback"},
	}
	for name, overrides := range cases {
		path := authorizePath + "?" + authorizeValues(overrides).Encode()
		t.Run(name, func(t *testing.T) { tests.New(t).WithoutRedirects().Get(path).AssertStatus(400) })
	}
}

func TestAuthorizeReturnsInvalidRequestToTheApp(t *testing.T) {
	cases := []struct {
		name      string
		overrides map[string]string
		want      string
	}{
		{"bad platform keeps state", map[string]string{"platform": "amiga", "state": "carry-me"}, goodRedirect + "?error=invalid_request&state=carry-me"},
		{"plain method", map[string]string{"code_challenge_method": "plain"}, goodRedirect + "?error=invalid_request&state=xyz"},
		{"short challenge", map[string]string{"code_challenge": goodChallenge[:42]}, goodRedirect + "?error=invalid_request&state=xyz"},
		{"missing state", map[string]string{"state": ""}, goodRedirect + "?error=invalid_request"},
		{"state over 512", map[string]string{"state": strings.Repeat("a", 513)}, goodRedirect + "?error=invalid_request&state=" + strings.Repeat("a", 513)},
	}
	for _, c := range cases {
		path := authorizePath + "?" + authorizeValues(c.overrides).Encode()
		res := tests.New(t).WithoutRedirects().Get(path)
		if got := res.Header.Get("Location"); got != c.want {
			t.Errorf("%s: location %q, want %q", c.name, got, c.want)
		}
	}
}

func TestAuthorizeSendsAGoodLinkThroughLogin(t *testing.T) {
	path := authorizePath + "?" + authorizeValues(nil).Encode()
	res := tests.New(t).WithoutRedirects().Get(path)
	if got := res.Header.Get("Location"); !strings.HasPrefix(got, "/login?next=") {
		t.Errorf("location %q", got)
	}
}

func TestAuthorizePageCleansTheDeviceName(t *testing.T) {
	cases := map[string]string{
		"A\x00B\x1fC\x7fD":       "ABCD",
		strings.Repeat("x", 100): strings.Repeat("x", 64),
		"Mac‮evil‬":              "Macevil",
		"Zero​width":             "Zerowidth",
		"Café 配信":                "Café 配信",
	}
	for in, want := range cases {
		g := tests.NewRig(t, nil)
		g.AnswerState(t, `{"status":"free","active":true}`)
		path := authorizePath + "?" + authorizeValues(map[string]string{"device_name": in}).Encode()
		g.Client.Get(path).AssertOK().AssertInertia("OauthDesktopAuthorize").AssertProp("request.deviceName", want)
	}
}

func TestDeviceApprovalUsesTheLocalizedRefusalForTheCurrentSession(t *testing.T) {
	for _, tc := range []struct {
		role, refusal, key string
		locale             kit.Locale
	}{
		{"delegate", "delegate", "oauthDesktop.refusalDelegate", "fr"},
		{"viewas", "impersonator", "oauthDesktop.refusalImpersonator", kit.DefaultLocale},
	} {
		t.Run(tc.role, func(t *testing.T) {
			g := newRig(t, tc.role)
			g.AnswerState(t, `{"status":"free","active":true}`)
			client := g.Client.WithCookie("locale", "fr")
			fields := authorizeValues(nil)
			client.Get(authorizePath+"?"+fields.Encode()).AssertProp("refusal", tc.refusal)
			res := client.WithHeader("Accept", "application/json").Post(authorizePath+"?/approve", fields)
			message := g.Svc.Catalog.Translate(tc.locale, tc.key, nil)
			res.AssertStatus(403).AssertJSONPath("ok", false).AssertJSONPath("error", message)
		})
	}
}

func TestCancelReturnsAccessDeniedWithTheEscapedState(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	body := map[string]string{
		"response_type": "code", "client_id": "itsbagelbot-desktop", "redirect_uri": goodRedirect, "code_challenge": goodChallenge,
		"code_challenge_method": "S256", "state": "a b~*", "platform": "macos",
	}
	g.Client.PostJSON(authorizePath+"?/cancel", body).AssertOK().
		AssertJSON(map[string]any{"ok": true, "action": "cancelled", "target": goodRedirect + "?error=access_denied&state=a+b%7E*"})
}

func TestTokenEndpointValidatesTheGrantShape(t *testing.T) {
	redirects := map[string]bool{
		"http://localhost:51123/callback":          false,
		"http://127.0.0.1.evil.com:51123/callback": false,
		"http://evil@127.0.0.1:51123/callback":     false,
		"http://[::1]:51123/callback":              false,
		"https://127.0.0.1:51123/callback":         false,
		"http://127.0.0.1:51123/callback?x=1":      false,
		"http://127.0.0.1:51123/callback#frag":     false,
		"http://127.0.0.1:51123/other":             false,
		"http://127.0.0.1:80/callback":             false,
		"http://127.0.0.1:1023/callback":           false,
		"http://127.0.0.1:65536/callback":          false,
		"http://127.0.0.1/callback":                false,
		"http://127.0.0.1:1024/callback":           true,
		"http://127.0.0.1:65535/callback":          true,
	}
	client := tests.New(t)
	for uri, valid := range redirects {
		form := url.Values{
			"grant_type": {"authorization_code"}, "client_id": {"itsbagelbot-desktop"}, "code": {fmt.Sprintf("code%d", codeSeq.Add(1))},
			"code_verifier": {goodVerif}, "redirect_uri": {uri},
		}
		res := client.PostBody(tokenPath, formType, []byte(form.Encode()))
		if refused := strings.TrimSpace(res.Body) == invalidBody; refused == valid {
			t.Errorf("redirect %q: valid=%v but body %s", uri, valid, res.Body)
		}
	}
}

func TestTokenEndpointRefusesMalformedCodesAndRefreshTokens(t *testing.T) {
	client := tests.New(t)
	cases := []string{
		"grant_type=authorization_code&client_id=itsbagelbot-desktop&code=has+space&code_verifier=" + goodVerif + "&redirect_uri=" + goodRedir,
		"grant_type=authorization_code&client_id=itsbagelbot-desktop&code=abc&code_verifier=" + strings.Repeat("a", 42) + "&redirect_uri=" + goodRedir,
		"grant_type=authorization_code&client_id=itsbagelbot-desktop&code=abc&code_verifier=" + strings.Repeat("a", 129) + "&redirect_uri=" + goodRedir,
		"grant_type=refresh_token&client_id=itsbagelbot-desktop&refresh_token=abc",
	}
	for _, body := range cases {
		res := client.PostBody(tokenPath, formType, []byte(body))
		if res.Status != 400 || strings.TrimSpace(res.Body) != invalidBody {
			t.Errorf("%s: %d %s", body, res.Status, res.Body)
		}
	}
}
