// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/http"
	"testing"
	"time"

	"ItsBagelBot/internal/adminauth"

	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/platform/session"

	admintests "ItsBagelBot/web/admin/tests"
)

func staffSession(uid string) session.Session {
	now := time.Now().Unix()
	return session.Session{UserID: uid, Login: "staff", DisplayName: "Staff", SID: "sid-" + uid, IssuedAt: now, ExpiresAt: now + 3600}
}

// Original: web/admin/test/hooks-admission.test.ts, public-routes.test.ts.
func TestStaffGateAdmission(t *testing.T) {
	cases := []struct {
		name, path string
		role       adminauth.Role
		signedIn   bool
		want       string
	}{
		{"signed out is sent to login", "/analytics", "", false, "/login"},
		{"a non-staff account is denied", "/analytics", "", true, "/login?e=denied"},
		{"staff pass the gate", "/analytics", adminauth.Owner, true, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := admintests.New(t).WithoutRedirects()
			if tc.signedIn {
				client = admintests.NewRig(t, tc.role, nil).Client
			}
			res := client.Get(tc.path)
			if tc.want == "" {
				res.AssertInertia("Admin/Analytics")
				return
			}
			res.AssertStatus(http.StatusSeeOther).AssertRedirect(tc.want)
		})
	}
}

func TestStaffGateDeniesWhenTheLookupFails(t *testing.T) {
	client, _ := admintests.NewWithNATS(t)
	signed := client.WithoutRedirects().WithSession(map[string]any{session.Key: staffSession(consoletest.UniqueID())})
	signed.Get("/analytics").AssertStatus(http.StatusSeeOther).AssertRedirect("/login?e=denied")
}

func TestPublicRoutesNeedNoSession(t *testing.T) {
	for _, path := range []string{"/login", "/healthz", "/auth/bot/done"} {
		t.Run(path, func(t *testing.T) {
			admintests.New(t).WithoutRedirects().Get(path).AssertStatus(http.StatusOK)
		})
	}
}
