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

	"ItsBagelBot/pkg/valkey"
	"ItsBagelBot/web/dashboard/platform/cookies"
	"ItsBagelBot/web/dashboard/platform/impersonation"
	"ItsBagelBot/web/dashboard/platform/session"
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
	res := client.Get("/no/such/page")
	sent := res.Cookie("bagel_session")
	if sent == nil {
		return
	}
	ctx := client.Context()
	if _, stored, _ := valkey.NewKV(services.From(ctx).Valkey).ReadBytes(ctx, "laravel:session:"+sent.Value); stored {
		t.Fatal("an anonymous visit stored a session")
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
	replies := tests.NewReplies(conn)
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
	g := tests.NewRig(t, func(s *session.Session) { s.Scopes = nil })
	g.Svc.Config.LoginScopes = []string{"user:read:email"}
	g.AnswerState(t, `{"status":"free","active":true}`)

	res := g.Client.WithHeader("X-Inertia", "true").Get("/modules").AssertStatus(http.StatusConflict)
	if loc := res.Header.Get("X-Inertia-Location"); loc == "" {
		t.Fatal("expected X-Inertia-Location on scope-gap Inertia visit")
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

func TestImpersonateRejectsReplayedJTI(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	privDER, _ := x509.MarshalPKCS8PrivateKey(priv)
	pubDER, _ := x509.MarshalPKIXPublicKey(pub)
	token, err := impersonation.Sign(impersonation.Claims{
		Sub: "42", Login: "target", DisplayName: "Target", ByID: "1", ByLogin: "staff",
	}, base64.StdEncoding.EncodeToString(privDER), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	client := tests.New(t, laraveltest.Env(map[string]string{
		"IMPERSONATION_PUBLIC_KEY": base64.StdEncoding.EncodeToString(pubDER),
	})).WithoutRedirects()
	client.Get("/auth/impersonate?t=" + url.QueryEscape(token)).AssertRedirect("/")
	client.Get("/auth/impersonate?t=" + url.QueryEscape(token)).AssertRedirect("/login?e=imp")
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

func TestTwitchReconnectRequiresTheAccountHolder(t *testing.T) {
	const paid = `{"status":"paid","active":true}`
	owner := tests.NewRig(t, nil)
	owner.AnswerState(t, paid)
	owner.Client.Get("/songqueue").AssertOK().AssertProp("twitchReconnectHref", "/auth/login?next=%2Fsongqueue&reauth=1")

	for _, tc := range []struct {
		name   string
		newRig func(*testing.T, func(*session.Session)) *tests.Rig
	}{
		{"delegate", tests.NewDelegateRig},
		{"staff view-as", tests.NewViewAsRig},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := tc.newRig(t, func(s *session.Session) { s.Sections = []string{"modules"} })
			g.AnswerState(t, paid)
			g.Client.Get("/songqueue").AssertOK().AssertInertia("Songqueue").AssertPropMissing("twitchReconnectHref")
			g.Client.Get("/auth/login?next=/songqueue&reauth=1").AssertRedirect("/songqueue")
		})
	}
}
