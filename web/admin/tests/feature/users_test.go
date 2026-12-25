// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"ItsBagelBot/internal/adminauth"
	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/web/console/platform/rpc"

	admintests "ItsBagelBot/web/admin/tests"
)

const (
	userGet       = "rpc.admin.user.get"
	userSetStatus = "rpc.admin.user.set_status"
	userSetActive = "rpc.admin.user.set_active"
	userUnban     = "rpc.admin.user.unban"
	userDelete    = "rpc.admin.user.delete"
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
		{
			name: "an activation before the terms", role: adminauth.Admin, path: "/users?/setActive&lang=fr", form: url.Values{"user_id": {"21"}, "active": {"true"}},
			replies: map[string]string{userGet: unfinishedUser}, status: http.StatusOK,
			json: map[string]any{"action.notice": "les conditions n'ont pas encore été acceptées par ce compte"}, unsent: []string{userSetActive},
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

func viewAsEnv(t *testing.T) map[string]string {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{
		"TWITCH_BOT_USER_ID": "5150", "IMPERSONATION_PRIVATE_KEY": base64.StdEncoding.EncodeToString(der),
	}
}

func TestUserViewAsRoles(t *testing.T) {
	env := viewAsEnv(t)
	bot := `{"user":{"id":5150,"username":"itsbagelbot"}}`
	ordinary := `{"user":{"id":21,"username":"crumbs"}}`
	cases := []struct {
		name    string
		role    adminauth.Role
		target  string
		user    string
		refused bool
	}{
		{"admin on an ordinary account", adminauth.Admin, "21", ordinary, false},
		{"admin on the bot account", adminauth.Admin, "5150", bot, true},
		{"admin on the bot account by padded id", adminauth.Admin, "05150", bot, true},
		{"admin on the bot account by login", adminauth.Admin, "ItsBagelBot", bot, true},
		{"owner on the bot account", adminauth.Owner, "5150", bot, false},
	}
	exchanges := make([]exchange, len(cases))
	for i, c := range cases {
		exchanges[i] = exchange{
			name: c.name, role: c.role, env: env, path: "/users?/impersonate", form: url.Values{"user_id": {c.target}},
			replies: map[string]string{userGet: c.user}, status: http.StatusOK, json: map[string]any{"action.ok": true},
		}
		if c.refused {
			exchanges[i].status = http.StatusForbidden
			exchanges[i].json = map[string]any{"error": "forbidden: owner role or higher required"}
			exchanges[i].absent = []string{"viewAsUrl"}
		}
	}
	runExchanges(t, exchanges)
}

func TestUserDirectoryNamesTheBotAccount(t *testing.T) {
	g := admintests.NewRig(t, adminauth.Moderator, nil, laraveltest.Env(map[string]string{"TWITCH_BOT_USER_ID": "5150"}))
	g.Client.Get("/users").AssertInertia("Admin/Users").AssertProp("botUserId", "5150")
}

func eventSubPayloads(t *testing.T, g *admintests.Rig) string {
	t.Helper()
	subject := g.Svc.Config.Subjects.Outgress
	drain := rpc.Call{Subject: subject, Timeout: rpc.WriteTimeout}
	if _, err := rpc.Request[map[string]any](t.Context(), g.Svc.RPC, drain); err != nil {
		t.Fatal(err)
	}
	var payloads strings.Builder
	for _, body := range g.Seen(subject) {
		var job outgress.Message
		if err := json.Unmarshal([]byte(body), &job); err != nil {
			t.Fatal(err)
		}
		payloads.Write(job.Payload)
	}
	return payloads.String()
}

const (
	onboardedUser  = `{"user":{"id":21,"username":"crumbs","is_active":true,"onboarded":true}}`
	unfinishedUser = `{"user":{"id":21,"username":"crumbs","is_active":true,"onboarded":false}}`
)

func TestUserLookupChecksOnboardedChannels(t *testing.T) {
	cases := []struct{ name, user, request string }{
		{"onboarded account is checked", onboardedUser, `{"broadcaster_id":"21","verify":true}`},
		{"unfinished account shows the stored state", unfinishedUser, `{"broadcaster_id":"21"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := admintests.NewRig(t, adminauth.Moderator, nil)
			channel := g.Svc.Config.Subjects.OutgressRPC + ".channel.get"
			g.Answer(t, userGet, c.user)
			g.Answer(t, channel, `{"found":false}`)
			client := g.Client.WithHeader("Accept", "application/json")
			client.Post("/users?/lookup", url.Values{"q": {"21"}}).AssertStatus(http.StatusOK)
			if got := strings.Join(g.Seen(channel), "\n"); got != c.request {
				t.Errorf("channel requests = %s, want %s", got, c.request)
			}
		})
	}
}

func TestUserEnrollmentFollowsTheTerms(t *testing.T) {
	cases := []struct {
		name    string
		action  string
		user    string
		ok      bool
		payload string
	}{
		{"unban enrolls an onboarded account", "unban", onboardedUser, true, `{"enabled":true}`},
		{"unban leaves an unfinished account out", "unban", unfinishedUser, true, ""},
		{"activation enrolls an onboarded account", "setActive", onboardedUser, true, `{"enabled":true}`},
		{"activation waits for the terms", "setActive", unfinishedUser, false, ""},
		{"restart reconnects an onboarded account", "restart", onboardedUser, true, `{"enabled":false,"mode":"reconnect"}`},
		{"restart waits for the terms", "restart", unfinishedUser, false, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := admintests.NewRig(t, adminauth.Admin, nil)
			for _, subject := range []string{userGet, userSetActive, userUnban} {
				g.Answer(t, subject, c.user)
			}
			g.Answer(t, g.Svc.Config.Subjects.Outgress, `{}`)
			client := g.Client.WithHeader("Accept", "application/json")
			client.Post("/users?/"+c.action, url.Values{"user_id": {"21"}, "active": {"true"}}).AssertStatus(http.StatusOK).AssertJSONPath("action.ok", c.ok)
			if got := eventSubPayloads(t, g); got != c.payload {
				t.Errorf("eventsub payloads = %q, want %q", got, c.payload)
			}
			if !c.ok {
				assertUnsent(t, g, userSetActive)
			}
		})
	}
}

func TestUserChannelRemoval(t *testing.T) {
	cases := []struct {
		name    string
		action  string
		subject string
		reply   string
		ok      bool
		payload string
	}{
		{"deactivation needs no terms", "setActive", userSetActive, `{"user":{"id":21,"username":"crumbs","is_active":false,"onboarded":false}}`, true, `{"enabled":false}`},
		{"a refused deletion keeps the channel connected", "delete", userDelete, `{"error":"account cannot be deleted","code":"invalid"}`, false, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := admintests.NewRig(t, adminauth.Owner, nil)
			g.Answer(t, c.subject, c.reply)
			g.Answer(t, g.Svc.Config.Subjects.Outgress, `{}`)
			client := g.Client.WithHeader("Accept", "application/json")
			client.Post("/users?/"+c.action, url.Values{"user_id": {"21"}, "active": {"false"}}).AssertStatus(http.StatusOK).AssertJSONPath("action.ok", c.ok)
			if got := eventSubPayloads(t, g); got != c.payload {
				t.Errorf("eventsub payloads = %q, want %q", got, c.payload)
			}
		})
	}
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
