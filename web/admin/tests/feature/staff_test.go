// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"

	"ItsBagelBot/internal/adminauth"
	"ItsBagelBot/pkg/env/conf"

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

func TestSignOutEverywhereEndsTheConsoleSession(t *testing.T) {
	cases := []struct {
		name     string
		signedIn time.Duration
		status   int
		location string
	}{
		{"signed in before", -time.Minute, http.StatusSeeOther, "/login"},
		{"signed in since", time.Minute, http.StatusOK, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := admintests.NewRig(t, adminauth.Owner, func(s *session.Session) { s.IssuedAt += int64(c.signedIn / time.Second) })
			session.NewRevocations(g.Svc.Valkey, zap.NewNop()).RevokeAll(g.Client.Context(), g.UID, session.TTL)
			res := g.Client.Get("/analytics").AssertStatus(c.status)
			if got := res.Header.Get("Location"); got != c.location {
				t.Fatalf("location = %q, want %q", got, c.location)
			}
		})
	}
}

func TestRefusedOwnRoleChangeKeepsTheConsoleSession(t *testing.T) {
	g := admintests.NewRig(t, adminauth.Owner, func(s *session.Session) { s.IssuedAt -= 60 })
	g.Answer(t, conf.AdminAuthPrefix.Default()+".list", `{"admins":[{"id":`+g.UID+`,"role":"owner","active":true}]}`)
	g.Answer(t, conf.AdminAuthPrefix.Default()+".upsert", `{"error":"forbidden: cannot change your own role","code":"invalid"}`)
	form := url.Values{"user_id": {g.UID}, "login": {"staff"}, "role": {string(adminauth.Moderator)}}
	g.Client.WithHeader("Accept", "application/json").Post("/staff?/upsert", form).AssertStatus(http.StatusOK)
	assertSent(t, g, conf.AdminAuthPrefix.Default()+".upsert", g.UID)
	g.Client.Get("/analytics").AssertInertia("Admin/Analytics")
}

func TestEndedAccessRefusesEarlierSessions(t *testing.T) {
	var (
		removeStaff = conf.AdminAuthPrefix.Default() + ".remove"
		saveStaff   = conf.AdminAuthPrefix.Default() + ".upsert"
		listStaff   = conf.AdminAuthPrefix.Default() + ".list"
	)
	const (
		deleteUser   = "rpc.admin.user.delete"
		refused      = `{"error":"staff not found","code":"invalid"}`
		unread       = `{"error":"staff unavailable","code":"unavailable"}`
		notStaff     = `{"admins":[]}`
		moderator    = `{"admins":[{"id":USER,"role":"moderator","active":true}]}`
		admin        = `{"admins":[{"id":USER,"role":"admin","active":true}]}`
		removedAdmin = `{"admins":[{"id":USER,"role":"admin","active":false}]}`
	)
	savedAs := func(role adminauth.Role) url.Values { return url.Values{"login": {"crumbs"}, "role": {string(role)}} }
	cases := []struct {
		name, path, subject, reply, roster string
		form                               url.Values
		ended                              bool
	}{
		{"staff member removed", "/staff?/remove", removeStaff, `{}`, admin, url.Values{}, true},
		{"moderator removed", "/staff?/remove", removeStaff, `{}`, moderator, url.Values{}, false},
		{"staff member removed without a readable roster", "/staff?/remove", removeStaff, `{}`, unread, url.Values{}, true},
		{"staff removal refused", "/staff?/remove", removeStaff, refused, admin, url.Values{}, false},
		{"admin saved as moderator", "/staff?/upsert", saveStaff, `{}`, admin, savedAs(adminauth.Moderator), true},
		{"saved as moderator without a readable roster", "/staff?/upsert", saveStaff, `{}`, unread, savedAs(adminauth.Moderator), true},
		{"new moderator added", "/staff?/upsert", saveStaff, `{}`, notStaff, savedAs(adminauth.Moderator), false},
		{"moderator saved as moderator", "/staff?/upsert", saveStaff, `{}`, moderator, savedAs(adminauth.Moderator), false},
		{"removed admin restored as moderator", "/staff?/upsert", saveStaff, `{}`, removedAdmin, savedAs(adminauth.Moderator), false},
		{"moderator saved as admin", "/staff?/upsert", saveStaff, `{}`, moderator, savedAs(adminauth.Admin), false},
		{"admin saved as owner", "/staff?/upsert", saveStaff, `{}`, admin, savedAs(adminauth.Owner), false},
		{"account deleted", "/users?/delete", deleteUser, `{}`, notStaff, url.Values{}, true},
		{"account deletion refused", "/users?/delete", deleteUser, refused, notStaff, url.Values{}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := admintests.NewRig(t, adminauth.Owner, nil)
			g.Answer(t, c.subject, c.reply)
			earlier := staffSession(consoletest.UniqueID())
			earlier.IssuedAt -= 60
			g.Answer(t, listStaff, strings.ReplaceAll(c.roster, "USER", earlier.UserID))
			c.form.Set("user_id", earlier.UserID)
			g.Client.WithHeader("Accept", "application/json").Post(c.path, c.form).AssertStatus(http.StatusOK)
			assertSent(t, g, c.subject, earlier.UserID)
			dashboard := session.NewRevocations(g.Svc.Valkey, zap.NewNop())
			if ended := dashboard.IsRevoked(g.Client.Context(), earlier); ended != c.ended {
				t.Fatalf("earlier session ended = %t, want %t", ended, c.ended)
			}
		})
	}
}

func TestStaffSaveRestoresAccessOnlyOnRequest(t *testing.T) {
	saveStaff := conf.AdminAuthPrefix.Default() + ".upsert"
	replies := map[string]string{saveStaff: `{}`, conf.AdminAuthPrefix.Default() + ".list": `{"admins":[]}`}
	roleChange := url.Values{"user_id": {"21"}, "login": {"crumbs"}, "role": {"moderator"}}
	restore := url.Values{"user_id": {"21"}, "login": {"crumbs"}, "role": {"moderator"}, "restore": {"true"}}
	runExchanges(t, []exchange{
		{
			name: "a role change", role: adminauth.Owner, path: "/staff?/upsert", form: roleChange, replies: replies,
			status: http.StatusOK, sent: map[string]string{saveStaff: `"role":"moderator","actor_login"`},
		},
		{
			name: "a restore", role: adminauth.Owner, path: "/staff?/upsert", form: restore, replies: replies,
			status: http.StatusOK, sent: map[string]string{saveStaff: `"role":"moderator","restore":true`},
		},
	})
}

func TestPublicRoutesNeedNoSession(t *testing.T) {
	for _, path := range []string{"/login", "/healthz", "/auth/bot/done"} {
		t.Run(path, func(t *testing.T) {
			admintests.New(t).WithoutRedirects().Get(path).AssertStatus(http.StatusOK)
		})
	}
}
