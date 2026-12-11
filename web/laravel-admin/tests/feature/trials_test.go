// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/url"
	"testing"

	"ItsBagelBot/internal/adminauth"

	admintests "ItsBagelBot/web/laravel-admin/tests"
)

func trialReplies(reply string) func(g *admintests.Rig) map[string]string {
	return func(g *admintests.Rig) map[string]string {
		prefix := g.Svc.Config.Subjects.Trials
		return map[string]string{
			prefix + ".list":        `{"version":1,"trials":[]}`,
			prefix + ".add":         reply,
			prefix + ".remove":      reply,
			prefix + ".set_enabled": reply,
		}
	}
}

const trialOK = `{"broadcaster_id":"123","state":"active"}`

func TestTrialRoutes(t *testing.T) {
	runRoutes(t, []route{
		{name: "snapshot", role: adminauth.Admin, path: "/trials/snapshot", answers: trialReplies(trialOK), status: 200, headers: map[string]string{"Cache-Control": "no-store"}},
		{name: "snapshot refused for moderator", role: adminauth.Moderator, path: "/trials/snapshot", status: 403},
		{name: "snapshot unavailable", role: adminauth.Admin, path: "/trials/snapshot", status: 503, json: map[string]any{"message": "Trial state is unavailable."}},
		{name: "page redirects moderator", role: adminauth.Moderator, path: "/trials", status: 302, location: "/"},
		{name: "add", role: adminauth.Admin, path: "/trials?/add", form: url.Values{"broadcaster_id": {" 123 "}}, answers: trialReplies(trialOK), status: 200, json: map[string]any{"ok": true}},
		{name: "add without id", role: adminauth.Admin, path: "/trials?/add", form: url.Values{"broadcaster_id": {"abc"}}, answers: trialReplies(trialOK), status: 400},
		{name: "remove with bad id", role: adminauth.Admin, path: "/trials?/remove", form: url.Values{"broadcaster_id": {"0"}}, answers: trialReplies(trialOK), status: 400},
		{name: "add full", role: adminauth.Admin, path: "/trials?/add", form: url.Values{"broadcaster_id": {"123"}}, answers: trialReplies(`{"error":"full"}`), status: 400},
		{name: "set enabled", role: adminauth.Admin, path: "/trials?/set_enabled", form: url.Values{"broadcaster_id": {"123"}, "enabled": {"false"}}, answers: trialReplies(trialOK), status: 200, json: map[string]any{"ok": true}},
		{name: "set enabled invalid", role: adminauth.Admin, path: "/trials?/set_enabled", form: url.Values{"broadcaster_id": {"123"}, "enabled": {"x"}}, answers: trialReplies(trialOK), status: 400},
		{name: "action refused for moderator", role: adminauth.Moderator, path: "/trials?/add", form: url.Values{"broadcaster_id": {"123"}}, answers: trialReplies(trialOK), status: 403},
		{name: "unknown action", role: adminauth.Admin, path: "/trials?/nope", form: url.Values{}, status: 404},
	})
}
