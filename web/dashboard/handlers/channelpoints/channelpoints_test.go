// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package channelpoints_test

import (
	"strings"
	"testing"

	"ItsBagelBot/web/dashboard/handlers/channelpoints"
	"ItsBagelBot/web/dashboard/tests"
)

func TestHidingRewardKeepsSavedCost(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	subjects := g.Svc.Config.Subjects
	g.Answer(t, subjects.Modules+".list",
		`{"modules":[{"name":"channelpoints","is_enabled":true,"configs":{"rewards":[{"id":"rw-1","title":"Hydrate","cost":500,"isEnabled":true}]}}]}`)
	update, patch := subjects.OutgressRPC+".channelpoints.update", subjects.Modules+".patch"
	g.Answer(t, update, `{}`)
	g.Answer(t, subjects.Projector+".modules.replace", `{}`)
	g.Answer(t, patch, `{}`)
	g.Client.PostJSON("/channelpoints?/visibility", map[string]string{"id": "rw-1", "is_enabled": "false"}).AssertOK()
	wire := strings.Join(g.Seen(update), "")
	if !strings.Contains(wire, `"is_enabled":false`) || strings.Contains(wire, `"reward":`) {
		t.Fatalf("visibility sent a whole reward or lost false: %s", wire)
	}
	saved := strings.Join(g.Seen(patch), "")
	if !strings.Contains(saved, `"cost":500`) || !strings.Contains(saved, `"isEnabled":false`) {
		t.Fatalf("wrong stored reward: %s", saved)
	}
}

func TestRewardVisibilityRefusals(t *testing.T) {
	cases := []struct {
		name   string
		form   map[string]string
		status int
		key    string
		want   any
	}{
		{"deleted reward", map[string]string{"id": "gone", "is_enabled": "false"}, 400, "code", "not_found"},
		{"showing a stored speak reward needs premium", map[string]string{"id": "rw-1", "is_enabled": "true"}, 403, "code", "premium_required"},
		{"a cached reward edit is refused", map[string]string{"id": "rw-1", "is_enabled": "false", "reward": `{"id":"rw-1","title":"Speak","cost":1}`}, 400, "error", "Invalid reward."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, `{"status":"free","active":true}`)
			g.Answer(t, g.Svc.Config.Subjects.Modules+".list",
				`{"modules":[{"name":"channelpoints","is_enabled":true,"configs":{"rewards":[{"id":"rw-1","title":"Speak","cost":500,"isEnabled":false,"action":"speak"}]}}]}`)
			update := g.Svc.Config.Subjects.OutgressRPC + ".channelpoints.update"
			g.Answer(t, update, `{"error":"unexpected","code":"internal"}`)
			g.Client.PostJSON("/channelpoints?/visibility", c.form).AssertStatus(c.status).AssertJSONPath(c.key, c.want)
			if seen := g.Seen(update); len(seen) != 0 {
				t.Fatalf("twitch update sent %v", seen)
			}
		})
	}
}

func TestParseRewardCore(t *testing.T) {
	cases := []struct {
		name   string
		values map[string]string
		want   string
	}{
		{"valid", map[string]string{"title": "Hydrate", "cost": "100"}, ""},
		{"blank title", map[string]string{"title": " ", "cost": "100"}, "Title is required (max 45 characters)."},
		{"zero cost", map[string]string{"title": "a", "cost": "0"}, "Enter a valid point cost."},
		{"bad colour", map[string]string{"title": "a", "cost": "5", "color": "red"}, "Pick a valid colour."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, refusal := channelpoints.ParseRewardCore(func(name string) string { return c.values[name] })
			if refusal != c.want {
				t.Fatalf("refusal = %q, want %q", refusal, c.want)
			}
		})
	}
}
