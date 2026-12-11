// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"ItsBagelBot/web/laravel/platform/session"
	"ItsBagelBot/web/laravel/tests"

	"ItsBagelBot/web/laravel-admin/services"
	admintests "ItsBagelBot/web/laravel-admin/tests"
)

const legacyKeyBase64 = "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA="

func sealLegacyAdmin(t *testing.T, aad session.LegacyAAD, payload session.Session) string {
	t.Helper()
	key, err := base64.StdEncoding.DecodeString(legacyKeyBase64)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(payload)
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
	iv := []byte{9, 8, 7, 6, 5, 4, 3, 2, 1, 0, 11, 12}
	return base64.RawURLEncoding.EncodeToString(append(iv, gcm.Seal(nil, iv, raw, []byte(aad))...))
}

// Plan D4: a staff cookie sealed by the SvelteKit admin keeps its owner signed in.
func TestLegacyAdminCookieSignsStaffIn(t *testing.T) {
	now := time.Now().Unix()
	legacy := session.Session{UserID: "77", Login: "staff", DisplayName: "Staff", SID: "legacy-sid", IssuedAt: now - 60, ExpiresAt: now + 3600}
	cases := []struct {
		name   string
		aad    session.LegacyAAD
		signed bool
	}{
		{"sealed for the admin app", session.AdminAAD, true},
		{"sealed for the dashboard app", session.DashboardAAD, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, conn := admintests.NewWithNATS(t, laraveltest.Env(map[string]string{"SESSION_KEY": legacyKeyBase64}))
			replies := tests.NewReplies(conn)
			replies.Answer(t, services.From(client.Context()).Config.Subjects.Auth+".check", `{"admin":true,"role":"owner"}`)
			client = client.WithoutRedirects()
			tests.SetRawCookie(client, "bagel_session", sealLegacyAdmin(t, tc.aad, legacy))
			res := client.Get("/analytics")
			if tc.signed {
				res.AssertInertia("Admin/Analytics")
				return
			}
			res.AssertStatus(http.StatusSeeOther).AssertRedirect("/login")
		})
	}
}
