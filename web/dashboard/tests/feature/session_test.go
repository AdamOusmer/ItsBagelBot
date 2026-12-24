// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.uber.org/zap"

	"ItsBagelBot/pkg/valkey"
	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/platform/cookies"
	"ItsBagelBot/web/console/platform/impersonation"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/services"
	"ItsBagelBot/web/dashboard/tests"
)

var sharedRoutes = []string{"/login", "/someone", "/user/someone", "/stats", "/queue/someone", "/sr/someone"}

func TestSharedRoutesServeASignedInVisitor(t *testing.T) {
	for _, path := range sharedRoutes {
		t.Run(path, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, `{"status":"free","active":true}`)
			if status := g.Client.Get(path).Status; status >= http.StatusInternalServerError {
				t.Fatalf("status = %d", status)
			}
		})
	}
}

func TestSharedRoutesBounceABannedVisitor(t *testing.T) {
	for _, path := range []string{"/someone", "/user/someone", "/queue/someone", "/sr/someone"} {
		t.Run(path, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, `{"status":"free","active":true}`)
			g.Answer(t, g.Svc.Config.Subjects.Broadcaster, `{"banned":true}`)
			g.Client.Get(path).AssertRedirect("/login?e=banned")
		})
	}
}

func TestSignedOutActionsAnswerTheirOwnRefusal(t *testing.T) {
	client := tests.New(t).WithoutRedirects().WithHeader("Sec-Fetch-Site", "same-origin").WithHeader("Accept", "application/json")
	client.Post("/modules?/toggle", url.Values{"id": {"loyalty"}}).AssertStatus(http.StatusUnauthorized)
	tests.New(t).WithoutRedirects().Get("/modules").AssertRedirectContains("/login")
}

func TestSignedOutFormFailureReturnsToTheSignInPage(t *testing.T) {
	client := tests.New(t).WithHeader("Sec-Fetch-Site", "same-origin").WithHeader("Referer", "/login")
	client.Post("/modules?/toggle", url.Values{"id": {"loyalty"}}).AssertOK().AssertViewIs("public.login")
}

func TestAnonymousVisitsStoreNoSession(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	ctx := client.Context()
	kv := valkey.NewKV(services.From(ctx).Valkey)
	for _, path := range []string{"/no/such/page", "/not-found", "/error?code=500"} {
		sent := client.Get(path).Cookie("bagel_session")
		if sent == nil {
			continue
		}
		if _, stored, _ := kv.ReadBytes(ctx, "laravel:session:"+sent.Value); stored {
			t.Errorf("an anonymous visit to %s stored a session", path)
		}
	}
}

func TestProbesAnswerAnyHost(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production", "APP_URL": "https://dashboard.itsbagelbot.com"}))
	for _, path := range []string{"/healthz", "/readyz", "/status"} {
		res := client.Get("http://10.42.1.7:3000" + path)
		if trusted := path != "/status"; trusted == (res.Status == http.StatusBadRequest) {
			t.Fatalf("%s status = %d", path, res.Status)
		}
	}
}

func sealLegacyDashboardCookie(t *testing.T, keyB64 string, s session.Session) string {
	t.Helper()
	key, err := session.DecodeKey(keyB64)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	iv := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	ct := gcm.Seal(nil, iv, raw, []byte(session.DashboardAAD))
	return base64.RawURLEncoding.EncodeToString(append(iv, ct...))
}

func TestLegacySessionCookieConvertsToLaravelSession(t *testing.T) {
	keyB64 := "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA="
	client, conn := tests.NewWithNATS(t, laraveltest.Env(map[string]string{"SESSION_KEY": keyB64}))
	client = client.WithoutRedirects()
	replies := consoletest.NewReplies(conn)
	svc := services.From(client.Context())
	replies.Answer(t, svc.Config.Subjects.Dashboard+".state_get", tests.WithConsent(t, `{"status":"free","active":true}`))

	now := time.Now().Unix()
	sealed := sealLegacyDashboardCookie(t, keyB64, session.Session{
		UserID: "42", Login: "bagel", DisplayName: "Bagel", Role: session.RoleStreamer,
		SID: "legacy-sid", IssuedAt: now - 30, ExpiresAt: now + 3600,
	})
	client.Client.SetCookie("bagel_session", sealed)

	res := client.Get("/consent").AssertStatus(http.StatusSeeOther)
	converted := res.Cookie("bagel_session")
	if converted == nil || converted.Value == sealed {
		t.Fatalf("expected Laravel-encrypted bagel_session cookie, got %+v", converted)
	}
	client.Get("/consent").AssertStatus(http.StatusSeeOther)
}

func TestAppLayoutScopeGapUsesInertiaLocation(t *testing.T) {
	g := tests.NewRig(t, func(s *session.Session) { s.Scopes = []string{"openid"} })
	g.Svc.Config.LoginScopes = []string{"user:read:email"}
	g.AnswerState(t, `{"status":"free","active":true}`)

	version := inertiaVersion(g.Client)
	for _, path := range []string{"/modules", "/commands"} {
		g.Client.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", version).
			Get(path).AssertStatus(http.StatusConflict).
			AssertHeader("X-Inertia-Location", "/auth/login?reauth=1&next="+url.QueryEscape(path))
	}
}

func TestAppLayoutSkipsViewCountOnPartialReload(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	g.Client.WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Partial-Component", "Modules").
		WithHeader("X-Inertia-Partial-Data", "bell").
		Get("/modules")
	if seen := g.Seen(g.Svc.Config.Subjects.Outgress); len(seen) != 0 {
		t.Fatalf("partial reload counted view: %v", seen)
	}
}

func TestLogoutRevokesSIDAndRedirects(t *testing.T) {
	client, _ := tests.NewWithNATS(t, laraveltest.Env(map[string]string{"ORIGIN": "https://dashboard.test"}))
	client = client.WithoutRedirects().WithHeader("Origin", "https://dashboard.test")
	now := time.Now().Unix()
	s := session.Session{
		UserID: "1", Login: "u", DisplayName: "U", Role: session.RoleStreamer,
		SID: "sid-logout", IssuedAt: now, ExpiresAt: now + 3600,
	}
	client = client.WithSession(map[string]any{session.Key: s})
	client.Post("/auth/logout", nil).AssertRedirect("/login")
	if !services.From(client.Context()).Revocations.IsRevoked(client.Context(), s) {
		t.Fatal("expected SID to be revoked after logout")
	}
}

type viewAsLink func(staffID string, issued time.Time) string

func newViewAsClient(t *testing.T) (*laraveltest.Client, viewAsLink) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	privDER, _ := x509.MarshalPKCS8PrivateKey(priv)
	pubDER, _ := x509.MarshalPKIXPublicKey(pub)
	client := tests.New(t, laraveltest.Env(map[string]string{
		"IMPERSONATION_PUBLIC_KEY": base64.StdEncoding.EncodeToString(pubDER),
	})).WithoutRedirects()
	return client, func(staffID string, issued time.Time) string {
		t.Helper()
		token, err := impersonation.Sign(impersonation.Claims{
			Sub: consoletest.UniqueID(), Login: "target", DisplayName: "Target", ByID: staffID, ByLogin: "staff",
		}, base64.StdEncoding.EncodeToString(privDER), issued)
		if err != nil {
			t.Fatal(err)
		}
		return "/auth/impersonate?t=" + url.QueryEscape(token)
	}
}

func endSessions(client *laraveltest.Client, userID string) {
	ctx := client.Context()
	session.NewRevocations(services.From(ctx).Valkey, zap.NewNop()).RevokeAll(ctx, userID, session.TTL)
}

func TestImpersonateRejectsReplayedJTI(t *testing.T) {
	client, link := newViewAsClient(t)
	opened := link(consoletest.UniqueID(), time.Now())
	client.Get(opened).AssertRedirect("/")
	client.Get(opened).AssertRedirect("/login?e=imp")
}

func TestViewAsLinkNeedsStaffAccessSinceItWasIssued(t *testing.T) {
	cases := []struct {
		name  string
		age   time.Duration
		ended bool
		want  string
	}{
		{"current staff", time.Minute, false, "/"},
		{"issued before staff access ended", time.Minute, true, "/login?e=imp"},
		{"issued after staff access was given back", 0, true, "/"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client, link := newViewAsClient(t)
			staffID := consoletest.UniqueID()
			if c.ended {
				endSessions(client, staffID)
			}
			client.Get(link(staffID, time.Now().Add(-c.age))).AssertRedirect(c.want)
		})
	}
}

func TestViewAsSessionEndsWithStaffAccess(t *testing.T) {
	cases := []struct {
		name     string
		ended    bool
		status   int
		location string
	}{
		{"current staff keep the board", false, http.StatusOK, ""},
		{"former staff are signed out", true, http.StatusSeeOther, "/login?e=revoked"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var staffID string
			g := tests.NewViewAsRig(t, func(s *session.Session) {
				s.IssuedAt -= 60
				staffID = s.ImpersonatorID
			})
			g.AnswerState(t, `{"status":"paid","active":true}`)
			g.Answer(t, g.Svc.Config.Subjects.Dashboard+".voice_get", `{"reason":"no_plan"}`)
			if c.ended {
				endSessions(g.Client, staffID)
			}
			res := g.Client.Get("/voice").AssertStatus(c.status)
			if got := res.Header.Get("Location"); got != c.location {
				t.Fatalf("location = %q, want %q", got, c.location)
			}
		})
	}
}

func TestStaleBoardRefusesActionsAndReloads(t *testing.T) {
	for _, delegated := range []bool{false, true} {
		g := tests.NewRig(t, func(s *session.Session) {
			if delegated {
				s.DelegateOf = "owner"
				s.Sections = []string{"commands"}
			}
		})
		old := "owner"
		if delegated {
			old = g.UID
		}
		client := g.Client.WithHeader("X-Dashboard-Board", old).WithHeader("Sec-Fetch-Site", "same-origin")
		client.PostJSON("/commands?/save", map[string]string{}).AssertStatus(http.StatusConflict)
		client.WithHeader("X-Inertia", "true").Get("/commands").AssertStatus(http.StatusConflict)
	}
}

func TestDelegateAcceptAndEnterExit(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	g.Answer(t, g.Svc.Config.Subjects.Delegation+".get", `{"owner_user_id":"owner-1","owner_login":"owner","sections":["commands"]}`)
	g.Answer(t, g.Svc.Config.Subjects.Delegation+".access", `{"grants":[{"owner_user_id":"owner-1","owner_login":"owner","sections":["commands"]}]}`)

	accept := g.Client.Get("/delegate/accept?t=tok1").AssertRedirect("/auth/login")
	if accept.Cookie(cookies.PendingDelegation) == nil {
		t.Fatal("expected pending delegation cookie")
	}
	g.Client.Get("/delegate/enter?owner=owner-1").AssertRedirect("/commands")
	g.Client.Get("/delegate/exit").AssertRedirect("/")
	g.Svc.Config.LoginScopes = []string{"missing:scope"}
	g.Client.WithHeader("X-Inertia", "true").Get("/modules").AssertStatus(http.StatusConflict)
}

func TestLeavingSharedDashboardPreservesViewAs(t *testing.T) {
	g := tests.NewViewAsRig(t, func(s *session.Session) {
		s.DelegateOf, s.DelegateLogin = "123", "owner"
		s.Sections = []string{"commands"}
	})
	g.AnswerState(t, `{"status":"paid","active":true}`)
	g.Answer(t, g.Svc.Config.Subjects.Dashboard+".voice_get", `{"reason":"no_plan"}`)
	g.Client.Get("/delegate/exit").AssertRedirect("/")
	page := g.Client.Get("/voice").AssertOK().AssertInertia("Voice")
	page.AssertProp("board", g.UID).AssertProp("delegateOf", nil).AssertProp("impersonatorLogin", "staff")
}

func TestDelegateAcceptPropagatesRPCError(t *testing.T) {
	client, conn := tests.NewWithNATS(t)
	_ = conn
	client.WithoutRedirects().Get("/delegate/accept?t=tok-err").AssertRedirect("/error?code=500")
}

func TestGuardBouncesRevokedAndGhostSessions(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.Svc.Revocations.Revoke(g.Client.Context(), "sid-"+g.UID, time.Minute)
	g.Client.Get("/modules").AssertRedirect("/login?e=revoked")

	g2 := tests.NewRig(t, nil)
	g2.Answer(t, g2.Svc.Config.Subjects.Dashboard+".state_get", `{"error":"not found","code":"not_found"}`)
	g2.Client.Get("/modules").AssertRedirect("/login?e=signedout")
}

func TestConsentShowAndSubmit(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.Answer(t, g.Svc.Config.Subjects.Dashboard+".state_get", `{"terms_version":"","onboarded":false}`)
	version := inertiaVersion(g.Client)
	g.Client.WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", version).
		Get("/consent").
		AssertOK().
		AssertInertia("Consent")

	g.Client.WithHeader("Sec-Fetch-Site", "same-origin").
		PostJSON("/consent?/terms", map[string]string{"consent": "no"}).
		AssertStatus(http.StatusBadRequest)
}
