// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/url"
	"testing"

	"ItsBagelBot/internal/adminauth"

	admintests "ItsBagelBot/web/laravel-admin/tests"
)

const shardReply = `{"desired_count":3,"autoscale":true,"shards":[]}`

func shardReplies(g *admintests.Rig) map[string]string {
	subjects := g.Svc.Config.Subjects
	return map[string]string{subjects.Shards: shardReply, subjects.Scale: shardReply, subjects.Autoscale: shardReply}
}

func TestShardRoutes(t *testing.T) {
	runRoutes(t, []route{
		{name: "snapshot", role: adminauth.Moderator, path: "/shards/snapshot", answers: shardReplies, status: 200, headers: map[string]string{"Cache-Control": "no-store"}, json: map[string]any{"snapshot.autoscale": true}},
		{name: "snapshot unavailable", role: adminauth.Moderator, path: "/shards/snapshot", status: 503, headers: map[string]string{"Cache-Control": "no-store"}},
		{name: "scale", role: adminauth.Admin, path: "/shards?/scale", form: url.Values{"count": {"3"}}, answers: shardReplies, status: 200, json: map[string]any{"action.ok": true}},
		{name: "scale zero", role: adminauth.Admin, path: "/shards?/scale", form: url.Values{"count": {"0"}}, answers: shardReplies, status: 400},
		{name: "scale text", role: adminauth.Admin, path: "/shards?/scale", form: url.Values{"count": {"3x"}}, answers: shardReplies, status: 400},
		{name: "scale refused for moderator", role: adminauth.Moderator, path: "/shards?/scale", form: url.Values{"count": {"3"}}, answers: shardReplies, status: 403},
		{name: "scale backend down", role: adminauth.Admin, path: "/shards?/scale", form: url.Values{"count": {"3"}}, status: 500},
		{name: "autoscale", role: adminauth.Admin, path: "/shards?/autoscale", form: url.Values{"enabled": {"true"}}, answers: shardReplies, status: 200, json: map[string]any{"action.ok": true}},
		{name: "autoscale invalid", role: adminauth.Admin, path: "/shards?/autoscale", form: url.Values{"enabled": {"maybe"}}, answers: shardReplies, status: 400},
		{name: "unknown action", role: adminauth.Admin, path: "/shards?/nope", form: url.Values{}, status: 404},
	})
}
