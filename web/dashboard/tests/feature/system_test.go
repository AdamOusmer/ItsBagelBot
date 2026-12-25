// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"bytes"
	"cmp"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/tests"
)

func TestHealthzReturnsPlainOKNoStore(t *testing.T) {
	res := tests.New(t).Get("/healthz").AssertOK()
	if res.Body != "ok" {
		t.Fatalf("/healthz body = %q, want ok", res.Body)
	}
	if got := res.Header.Get("Cache-Control"); !strings.Contains(got, "no-store") {
		t.Fatalf("/healthz Cache-Control = %q, want no-store", got)
	}
}

func TestErrorAndNotFoundPagesRenderErrorComponent(t *testing.T) {
	cases := []struct {
		path    string
		status  int
		message string
	}{
		{"/error?code=502", http.StatusBadGateway, "Internal Error"},
		{"/not-found", http.StatusNotFound, "Not Found"},
	}
	client := tests.New(t)
	version := inertiaVersion(client)
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			client.Get(tc.path).
				AssertStatus(tc.status).
				AssertInertia("Error").
				AssertProp("error.status", tc.status).
				AssertProp("error.message", tc.message)

			client.WithHeader("X-Inertia", "true").
				WithHeader("X-Inertia-Version", version).
				Get(tc.path).
				AssertStatus(tc.status).
				AssertInertia("Error").
				AssertProp("error.status", tc.status).
				AssertProp("error.message", tc.message)
		})
	}
}

func TestStatusChecksTheLimiterStore(t *testing.T) {
	res := tests.New(t).Get("/status").AssertOK()
	if !strings.Contains(res.Body, `"name":"rate_limiter","ok":true`) {
		t.Fatalf("rate_limiter not reported ok: %s", res.Body)
	}
}

func TestLangRefusesAnUnknownLocaleAndKeepsTheCookie(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ORIGIN": "https://dashboard.test"})).
		WithoutRedirects().WithHeader("Origin", "https://dashboard.test")
	res := client.Post("/lang", url.Values{"to": {"xx"}, "next": {"/pricing"}}).AssertRedirect("/pricing")
	if res.Cookie("locale") != nil {
		t.Fatal("an unknown locale must not set the cookie")
	}
}

func TestLangStoresAKnownLocaleAndRefusesAnOffsiteReturn(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ORIGIN": "https://dashboard.test"})).
		WithoutRedirects().WithHeader("Origin", "https://dashboard.test")
	res := client.Post("/lang", url.Values{"to": {"fr"}, "next": {"https://evil.example/"}}).AssertRedirect("/")
	if res.Cookie("locale") == nil {
		t.Fatal("a known locale must set the cookie")
	}
}

func TestLangSavesTheAccountLocaleForCurrentSessionsOnly(t *testing.T) {
	cases := []struct {
		name   string
		newRig func(*testing.T, func(*session.Session)) *tests.Rig
		ended  bool
		saves  int
	}{
		{"current staff", tests.NewViewAsRig, false, 1},
		{"former staff", tests.NewViewAsRig, true, 0},
		{"signed in before the account was deleted", tests.NewRig, true, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var signedInID string
			g := c.newRig(t, func(s *session.Session) {
				s.IssuedAt -= 60
				signedInID = cmp.Or(s.ImpersonatorID, s.UserID)
			})
			g.Svc.Config.Origin = "https://dashboard.test"
			g.AnswerState(t, `{"status":"paid","active":true}`)
			save := g.Svc.Config.Subjects.Dashboard + ".locale_set"
			g.Answer(t, save, `{"ok":true}`)
			if c.ended {
				endSessions(g.Client, signedInID)
			}
			g.Client.WithHeader("Origin", "https://dashboard.test").Post("/lang", url.Values{"to": {"fr"}}).AssertRedirect("/")
			if got := len(g.Seen(save)); got != c.saves {
				t.Fatalf("locale saves = %d, want %d", got, c.saves)
			}
		})
	}
}

func TestEventsRejectsAnonymousAndDelegate(t *testing.T) {
	tests.New(t).Get("/events").AssertStatus(http.StatusUnauthorized)
	d := tests.NewDelegateRig(t, nil)
	d.AnswerState(t, `{"status":"free","active":true}`)
	d.Client.Get("/events").AssertStatus(http.StatusUnauthorized)
}

func TestOneClickUnsubscribeCapsChunkedBody(t *testing.T) {
	client := tests.New(t)
	oversized := "List-Unsubscribe=One-Click&pad=" + strings.Repeat("a", 1025)
	req := httptest.NewRequest(http.MethodPost, "/u/tok123", bytes.NewBufferString(oversized))
	req.ContentLength = -1
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client.Do(req).AssertStatus(http.StatusBadRequest)
}

func TestUnsubscribePageWorksWithoutSiteStorage(t *testing.T) {
	tests.New(t).Get("/u/tok123").AssertOK().AssertInertia("Public/Unsubscribe").AssertDontSee("encryptHistory")
}

func TestResendWebhookRejectsInvalidSignature(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"RESEND_WEBHOOK_SECRET": "whsec_dGVzdGtleQ=="}))
	client.PostJSON("/webhooks/resend", map[string]any{"type": "email.bounced"}).AssertStatus(http.StatusUnauthorized)
}

func TestSignedOutVisitorsAreSentToLogin(t *testing.T) {
	tests.New(t).WithoutRedirects().Get("/consent").AssertRedirectContains("/login")
}

func TestErrorsBeforeInertiaSendTheVisitorToOurPages(t *testing.T) {
	cases := []struct {
		name, method, path, referer, want string
	}{
		{"expired token, same site", http.MethodPost, "/settings", "http://example.com/commands?x=1", "/commands?x=1"},
		{"expired token, other site", http.MethodPost, "/settings", "https://elsewhere.example/x", "/"},
		{"get on a post-only route", http.MethodGet, "/auth/logout", "", "/not-found"},
	}
	client := tests.New(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := client.WithHeader("Sec-Fetch-Site", "cross-site").
				WithHeader("Referer", tc.referer).
				WithHeader("X-Inertia", "true").
				Do(httptest.NewRequest(tc.method, tc.path, nil)).
				AssertStatus(http.StatusConflict)
			if got := res.Header.Get("X-Inertia-Location"); got != tc.want {
				t.Fatalf("X-Inertia-Location = %q, want %q", got, tc.want)
			}
		})
	}
}
