// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/internal/adminauth"
	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/pkg/bus"

	admintests "ItsBagelBot/web/admin/tests"
)

const (
	userSetStatus = "rpc.admin.user.set_status"
	userVoice     = "rpc.admin.user.voice_usage_set"
	userOverview  = "rpc.admin.user.overview"
	userList      = "rpc.admin.user.list"
	grantEmail    = "rpc.admin.premium.grant_email"
	liveList      = "rpc.broadcaster.live.list"
)

// Original: web/admin/test/users-grant-email.test.ts (paid grant email, Premium voice usage).
func TestUserGrantEmailOutcomes(t *testing.T) {
	end := time.Now().UTC().AddDate(0, 0, 30).Format(time.DateOnly)
	stored := time.Now().UTC().AddDate(0, 0, 31)
	granted := `{"user":{"id":21,"username":"crumbs","status":"paid","is_active":true,"subscription_expires_at":"` + stored.Format(time.RFC3339) + `"}}`
	until := "status set to paid until " + stored.Format(time.DateOnly)
	paid := url.Values{"user_id": {"21"}, "status": {"paid"}, "expires_at": {end}}
	notify := url.Values{"user_id": {"21"}, "status": {"paid"}, "expires_at": {end}, "notify_email": {"on"}}
	replies := func(email string) map[string]string {
		out := map[string]string{userSetStatus: granted}
		if email != "" {
			out[grantEmail] = email
		}
		return out
	}
	runExchanges(t, []exchange{
		{
			name: "stays silent unless asked", role: adminauth.Admin, path: "/users?/setStatus", form: paid, replies: replies(`{"outcome":"sent"}`),
			status: http.StatusOK, json: map[string]any{"action.notice": until}, unsent: []string{grantEmail},
		},
		{
			name: "sends with the stored end date", role: adminauth.Admin, path: "/users?/setStatus", form: notify, replies: replies(`{"outcome":"sent"}`),
			status: http.StatusOK, json: map[string]any{"action.notice": until + " · email sent"},
			sent: map[string]string{grantEmail: `"user_id":"21"`},
		},
		{
			name: "reports a missing contact email", role: adminauth.Admin, path: "/users?/setStatus", form: notify, replies: replies(`{"outcome":"no_email"}`),
			status: http.StatusOK, json: map[string]any{"action.notice": until + " · no contact email on file, nothing sent"},
		},
		{
			name: "keeps the grant when the email fails", role: adminauth.Admin, path: "/users?/setStatus", form: notify, replies: replies(""),
			status: http.StatusOK, json: map[string]any{"action.notice": until + " · email could not be sent"},
		},
	})
}

func TestUserRefusalsFollowTheStaffLocale(t *testing.T) {
	runExchanges(t, []exchange{
		{
			name: "a paid grant without an end date", role: adminauth.Admin, path: "/users?/setStatus&lang=fr", form: url.Values{"user_id": {"21"}, "status": {"paid"}},
			status: http.StatusOK, json: map[string]any{"action.notice": "un accès payant exige une date de fin"}, unsent: []string{userSetStatus},
		},
		{
			name: "an unknown status", role: adminauth.Admin, path: "/users?/setStatus&lang=fr", form: url.Values{"user_id": {"21"}, "status": {"nope"}},
			status: http.StatusBadRequest, json: map[string]any{"error": "statut invalide"}, unsent: []string{userSetStatus},
		},
	})
}

func TestUserVoiceUsage(t *testing.T) {
	voice := map[string]string{userVoice: `{"user":{"id":21,"username":"crumbs","status":"paid","is_active":true}}`}
	form := func(fields map[string]string) url.Values {
		values := url.Values{"user_id": {"21"}}
		for key, value := range fields {
			values.Set(key, value)
		}
		return values
	}
	valid := []struct {
		name   string
		fields map[string]string
		sent   string
	}{
		{"reset", map[string]string{"reset": "true"}, `"reset":true`},
		{"zero percent", map[string]string{"used_percent": "0"}, `"used_percent":0`},
		{"seventy five percent", map[string]string{"used_percent": "75"}, `"used_percent":75`},
		{"one hundred percent", map[string]string{"used_percent": "100"}, `"used_percent":100`},
	}
	accepted := make([]exchange, len(valid))
	for i, c := range valid {
		accepted[i] = exchange{
			name: c.name, role: adminauth.Admin, path: "/users?/setVoiceUsage", form: form(c.fields), replies: voice,
			status: http.StatusOK, json: map[string]any{"action.ok": true}, sent: map[string]string{userVoice: c.sent},
		}
	}
	rejected := map[string]map[string]string{
		"nothing chosen":    {},
		"below zero":        {"used_percent": "-1"},
		"above one hundred": {"used_percent": "101"},
		"fractional":        {"used_percent": "25.5"},
		"reset and percent": {"reset": "true", "used_percent": "25"},
	}
	for name, fields := range rejected {
		accepted = append(accepted, exchange{
			name: "rejects " + name, role: adminauth.Admin,
			path: "/users?/setVoiceUsage", form: form(fields), status: http.StatusBadRequest, unsent: []string{userVoice},
		})
	}
	accepted = append(accepted, exchange{
		name: "requires the Premium grant permission", role: adminauth.Moderator, path: "/users?/setVoiceUsage",
		form: form(map[string]string{"reset": "true"}), status: http.StatusForbidden, unsent: []string{userVoice},
	})
	runExchanges(t, accepted)
}

// A6-11: lookup limits count UTF-16 units, not code points.
func TestUserLookupLimitCountsUTF16(t *testing.T) {
	runExchanges(t, []exchange{
		{
			name: "64 emoji are 128 units and pass", role: adminauth.Moderator, path: "/users?/lookup",
			form: url.Values{"q": {strings.Repeat("😀", 64)}}, status: http.StatusOK,
		},
		{
			name: "65 emoji are 130 units and are refused", role: adminauth.Moderator, path: "/users?/lookup",
			form: url.Values{"q": {strings.Repeat("😀", 65)}}, status: http.StatusBadRequest, json: map[string]any{"error": "query too long"},
		},
	})
}

// Original: web/admin/test/user-directory.test.ts; A6-10 keeps a missing total as null.
func TestUserDirectoryRefresh(t *testing.T) {
	live := map[string]string{liveList: `{"ids":[10,20]}`, userList: `{"total":1}`}
	omitted := map[string]string{userOverview: `{"users":[{"id":1,"username":"crumbs","is_active":true,"status":"free"}],"stats":{},"page":1,"max_pages":25}`}
	present := map[string]string{userOverview: `{"stats":{},"page":26,"page_size":15,"max_pages":26,"total":381}`}
	merged := func(extra map[string]string) map[string]string {
		out := map[string]string{}
		for _, source := range []map[string]string{live, extra} {
			for key, value := range source {
				out[key] = value
			}
		}
		return out
	}
	runExchanges(t, []exchange{
		{
			name: "normal directory refresh retains search and returns rows with the count", role: adminauth.Moderator, path: "/users/directory?q=crumbs",
			replies: merged(omitted), status: http.StatusOK,
			json: map[string]any{"directory.recent.0.username": "crumbs", "directory.degraded": false, "liveCount": 1},
			sent: map[string]string{userOverview: `"search":"crumbs"`},
		},
		{
			name: "an older service that omits the total leaves it null", role: adminauth.Moderator, path: "/users/directory?live=1&q=crumbs",
			replies: merged(omitted), status: http.StatusOK,
			json: map[string]any{"directory.total": nil, "directory.degraded": false, "liveCount": 1},
		},
		{
			name: "pages past the old cap reach the service", role: adminauth.Moderator, path: "/users/directory?live=1&page=42",
			replies: merged(present), status: http.StatusOK, json: map[string]any{"directory.total": 381, "directory.maxPages": 26},
			sent: map[string]string{userOverview: `"page":42`},
		},
	})
}

func TestUserProjectionRefreshesCachedDirectory(t *testing.T) {
	g := admintests.NewRig(t, adminauth.Moderator, nil)
	g.Answer(t, liveList, `{"ids":[10]}`)
	g.Answer(t, userList, `{"total":0}`)
	var inactive atomic.Bool
	g.AnswerFunc(t, userOverview, func([]byte) string {
		if inactive.Load() {
			return `{"users":[{"id":10,"username":"crumbs","is_active":false}],"stats":{},"total":1}`
		}
		return `{"users":[],"stats":{},"total":0}`
	})
	updates, stop := g.Svc.WatchUsers()
	defer stop()
	read := func(want int) {
		g.Client.Get("/users/directory?state=inactive").AssertStatus(http.StatusOK).AssertJSONPath("directory.total", want)
	}
	read(0)
	inactive.Store(true)
	g.Svc.Fabric.Apply(bus.InvalidationMessage{Scope: invalidate.ScopeCommands, BroadcasterID: "10"})
	if len(updates) != 0 {
		t.Fatal("unrelated update reached admin")
	}
	read(0)
	g.Svc.Fabric.Apply(bus.InvalidationMessage{Scope: invalidate.ScopeUserProjection, BroadcasterID: "10"})
	g.Svc.Fabric.Apply(bus.InvalidationMessage{Scope: invalidate.ScopeLive, BroadcasterID: "10"})
	if len(updates) != 1 {
		t.Fatal("expected one pending directory refresh")
	}
	read(1)
	if got := len(g.Seen(userOverview)); got != 2 {
		t.Fatalf("directory reads=%d, want 2", got)
	}
}
