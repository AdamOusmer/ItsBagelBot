// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package session_test

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"

	"ItsBagelBot/web/dashboard/platform/session"
)

func sealLegacyVector(t *testing.T, key []byte, aad session.LegacyAAD, payload session.Session) string {
	t.Helper()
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
	iv := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	ct := gcm.Seal(nil, iv, raw, []byte(aad))
	return base64.RawURLEncoding.EncodeToString(append(iv, ct...))
}

func legacySessionAt(now time.Time, iatOffset, expOffset int64, impersonator string) session.Session {
	return session.Session{
		UserID: "42", Login: "bagel", DisplayName: "Bagel", Role: session.RoleStreamer,
		SID: "sid-vec", ImpersonatorID: impersonator,
		IssuedAt: now.Unix() + iatOffset, ExpiresAt: now.Unix() + expOffset,
	}
}

func preservedFieldsEqual(got, want session.Session) bool {
	if got.SID != want.SID {
		return false
	}
	return got.IssuedAt == want.IssuedAt && got.ExpiresAt == want.ExpiresAt
}

func TestOpenLegacyGoldenVectors(t *testing.T) {
	key, err := session.DecodeKey("AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA=")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_700_000_000, 0)
	over7d := -int64(session.TTL/time.Second) - 1
	over1h := -int64(session.ImpersonationTTL/time.Second) - 1

	cases := []struct {
		name           string
		aad, openAAD   session.LegacyAAD
		iatOff, expOff int64
		impersonator   string
		tamper, wantOK bool
	}{
		{"valid dashboard session", session.DashboardAAD, session.DashboardAAD, -60, 3600, "", false, true},
		{"valid admin session", session.AdminAAD, session.AdminAAD, -10, 3600, "", false, true},
		{"within 30s clock skew", session.DashboardAAD, session.DashboardAAD, 20, 3600, "", false, true},
		{"wrong aad rejected", session.DashboardAAD, session.AdminAAD, -10, 3600, "", false, false},
		{"clock skew over 30s rejected", session.DashboardAAD, session.DashboardAAD, 31, 3600, "", false, false},
		{"expires_at <= iat rejected", session.DashboardAAD, session.DashboardAAD, 0, 0, "", false, false},
		{"expired rejected", session.DashboardAAD, session.DashboardAAD, -120, -1, "", false, false},
		{"over 7d cap rejected", session.DashboardAAD, session.DashboardAAD, over7d, 3600, "", false, false},
		{"view-as over 1h cap rejected", session.DashboardAAD, session.DashboardAAD, over1h, 3600, "99", false, false},
		{"tampered ciphertext rejected", session.DashboardAAD, session.DashboardAAD, -10, 3600, "", true, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			payload := legacySessionAt(now, tc.iatOff, tc.expOff, tc.impersonator)
			token := sealLegacyVector(t, key, tc.aad, payload)
			if tc.tamper {
				token = token[:len(token)-2] + "AA"
			}
			got, ok := session.OpenLegacy(token, tc.openAAD, key, now)
			if ok != tc.wantOK {
				t.Fatalf("OpenLegacy ok = %v, want %v", ok, tc.wantOK)
			}
			if tc.wantOK && !preservedFieldsEqual(got, payload) {
				t.Fatalf("preserved fields mismatch: got %+v, want %+v", got, payload)
			}
		})
	}
}
