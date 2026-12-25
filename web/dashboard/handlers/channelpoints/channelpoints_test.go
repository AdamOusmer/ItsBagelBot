// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package channelpoints_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/handlers/channelpoints"
	"ItsBagelBot/web/dashboard/tests"
)

func TestPagesShowRewardsAsTwitchHasThem(t *testing.T) {
	const remote = `{"rewards":[{"id":"rw-1","title":"Renamed","cost":900,"is_enabled":true,"max_per_stream":1,"max_per_user_per_stream_enabled":true,"max_per_user_per_stream":1}]}`
	const refused = `{"error":"twitch request failed","code":"internal"}`
	const limits = `"rewards":[{"id":"rw-1","title":"Check In","cost":5,"maxPerStreamEnabled":true,"message":"hi"}]`
	const light = `"bindings":[{"device":"d1","sku":"H1","rewardId":"rw-1","reward":{"rewardId":"rw-1","title":"Check In","cost":5}}]`
	cases := []struct {
		name, path, module, configs, reply string
		want                               map[string]any
	}{
		{"channel points follow Twitch", "/channelpoints", "channelpoints", limits, remote,
			map[string]any{"rewards.0.title": "Renamed", "rewards.0.maxPerStreamEnabled": false, "rewards.0.maxPerUserPerStreamEnabled": true, "rewards.0.message": "hi"}},
		{"channel points fall back to the saved copy", "/channelpoints", "channelpoints", limits, refused,
			map[string]any{"rewards.0.title": "Check In", "rewards.0.maxPerStreamEnabled": true}},
		{"lights follow Twitch", "/govee", "govee", light, remote, map[string]any{"bindings.0.reward.title": "Renamed", "bindings.0.reward.cost": 900}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, `{"status":"paid","active":true}`)
			subjects := g.Svc.Config.Subjects
			g.Answer(t, subjects.Projector+".modules.get", `{"modules":[{"name":"`+c.module+`","is_enabled":true,"configs":{`+c.configs+`}}]}`)
			g.Answer(t, subjects.OutgressRPC+".channelpoints.list", c.reply)
			res := g.Client.Get(c.path).AssertOK()
			for path, want := range c.want {
				res.AssertProp(path, want)
			}
		})
	}
}

func TestHidingRewardKeepsSavedCost(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	subjects := g.Svc.Config.Subjects
	g.Answer(t, subjects.Modules+".list",
		`{"modules":[{"name":"channelpoints","is_enabled":true,"revision":7,"configs":{"rewards":[{"id":"rw-1","title":"Hydrate","cost":500,"isEnabled":true,"extension":{"x":1}},{"id":"rw-2","prefixName":false,"custom":"kept"}]}}]}`)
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
	if len(g.Seen(subjects.Modules+".list")) != 1 || !strings.Contains(saved, `"expected_rev":7`) {
		t.Fatalf("visibility must reuse the checked reward revision: %s", saved)
	}
	var patchBody struct {
		Configs codec.RawMessage `json:"configs"`
	}
	require.NoError(t, codec.Unmarshal([]byte(saved), &patchBody))
	require.JSONEq(t, `{"rewards":[{"id":"rw-1","title":"Hydrate","cost":500,"isEnabled":false,"extension":{"x":1}},{"id":"rw-2","prefixName":false,"custom":"kept"}]}`, string(patchBody.Configs))
}

func TestRewardVisibilityConflictPreservesConcurrentEdits(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	subjects := g.Svc.Config.Subjects
	g.Answer(t, subjects.Modules+".list", `{"modules":[{"name":"channelpoints","is_enabled":true,"revision":7,"configs":{"rewards":[{"id":"rw-1","title":"Drink","isEnabled":true}]}}]}`)
	g.Answer(t, subjects.OutgressRPC+".channelpoints.update", `{}`)
	g.Answer(t, subjects.Modules+".patch", `{"conflict":true,"rev":8}`)
	g.Client.PostJSON("/channelpoints?/visibility", map[string]string{"id": "rw-1", "is_enabled": "false"}).AssertStatus(409).AssertJSONPath("code", "conflict")
	if patches := g.Seen(subjects.Modules + ".patch"); len(patches) != 1 {
		t.Fatalf("stale visibility must never overwrite a newer reward: %v", patches)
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

type savedReward struct {
	ID     string `json:"id"`
	Cost   int    `json:"cost"`
	Custom string `json:"custom"`
}

func savedRewards(t *testing.T, patches []string) []savedReward {
	t.Helper()
	var saved []savedReward
	for _, patch := range patches {
		var body struct {
			Configs struct {
				Rewards []savedReward `json:"rewards"`
			} `json:"configs"`
		}
		require.NoError(t, codec.Unmarshal([]byte(patch), &body))
		saved = append(saved, body.Configs.Rewards...)
	}
	return saved
}

func TestHelpersEditOnlyTheRewardsOnThePage(t *testing.T) {
	const stored = `{"modules":[{"name":"channelpoints","is_enabled":true,"configs":{"rewards":[{"id":"rw-1","title":"Hydrate","cost":500,"custom":"kept"},{"id":"rw-2","title":"Stretch","cost":50}]}}]}`
	accepted, refused := map[string]any{"ok": true}, map[string]any{"ok": false, "code": "not_found"}
	stretch := savedReward{ID: "rw-2", Cost: 50}
	cases := []struct {
		name, verb, id string
		status, sent   int
		answer         map[string]any
		saved          []savedReward
	}{
		{"saving a listed reward", "update", "rw-1", 200, 1, accepted, []savedReward{{ID: "rw-1", Cost: 900, Custom: "kept"}, stretch}},
		{"saving a reward from another page", "update", "lights-1", 400, 0, refused, nil},
		{"deleting a listed reward", "delete", "rw-1", 200, 1, accepted, []savedReward{stretch}},
		{"deleting a reward from another page", "delete", "lights-1", 400, 0, refused, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := tests.NewDelegateRig(t, func(s *session.Session) { s.Sections = []string{"channelpoints"} })
			g.AnswerState(t, `{"status":"free","active":true}`)
			subjects := g.Svc.Config.Subjects
			twitch, patch := subjects.OutgressRPC+".channelpoints."+c.verb, subjects.Modules+".patch"
			draft := `{"id":"` + c.id + `","title":"Hydrate","cost":900}`
			g.Answer(t, subjects.Modules+".list", stored)
			g.Answer(t, twitch, `{"reward":`+draft+`}`)
			g.Answer(t, patch, `{}`)
			g.Answer(t, subjects.Projector+".modules.replace", `{}`)

			g.Client.PostJSON("/channelpoints?/"+c.verb, map[string]string{"id": c.id, "reward": draft}).AssertStatus(c.status).AssertExactJSON(c.answer)

			require.Len(t, g.Seen(twitch), c.sent)
			require.Equal(t, c.saved, savedRewards(t, g.Seen(patch)))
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

func TestRewardVisibilityReconcilesConcurrentEdits(t *testing.T) {
	for _, tc := range []struct {
		name, latest, remote string
		status               int
	}{
		{"unrelated edit", `{"id":"rw-1","isEnabled":true},{"id":"other","cost":777}`, `{}`, 200},
		{"concurrent cost edit", `{"id":"rw-1","isEnabled":true,"cost":777}`, `{"rewards":[{"id":"rw-1","is_enabled":false}]}`, 200},
		{"newer Twitch update", `{"id":"rw-1","isEnabled":true,"cost":777}`, `{"rewards":[{"id":"rw-1","is_enabled":true}]}`, 409},
		{"target removed", `{"id":"other","cost":777}`, `{}`, 409},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, `{"status":"free","active":true}`)
			s := g.Svc.Config.Subjects
			list, patch, update := s.Modules+".list", s.Modules+".patch", s.OutgressRPC+".channelpoints.update"
			g.AnswerFunc(t, list, func([]byte) string {
				if len(g.Seen(list)) == 1 {
					return `{"modules":[{"name":"channelpoints","revision":7,"configs":{"rewards":[{"id":"rw-1","isEnabled":true}]}}]}`
				}
				return `{"modules":[{"name":"channelpoints","revision":8,"configs":{"rewards":[` + tc.latest + `]}}]}`
			})
			g.AnswerFunc(t, patch, func([]byte) string {
				if len(g.Seen(patch)) == 1 {
					return `{"conflict":true,"rev":8}`
				}
				return `{}`
			})
			g.Answer(t, update, `{}`)
			g.Answer(t, s.OutgressRPC+".channelpoints.list", tc.remote)
			g.Answer(t, s.Projector+".modules.replace", `{}`)
			g.Client.PostJSON("/channelpoints?/visibility", map[string]string{"id": "rw-1", "is_enabled": "false"}).AssertStatus(tc.status)
			if len(g.Seen(update)) != 1 {
				t.Fatal("replayed Twitch mutation")
			}
			assertVisibilityWrites(t, g.Seen(patch), tc.status)
		})
	}
}

func assertVisibilityWrites(t *testing.T, writes []string, status int) {
	t.Helper()
	expected := 1
	if status == 200 {
		expected = 2
	}
	if len(writes) != expected {
		t.Fatalf("expected %d patches, got %v", expected, writes)
	}
	if status != 200 {
		return
	}
	for _, field := range []string{`"expected_rev":8`, `"cost":777`, `"isEnabled":false`} {
		if !strings.Contains(writes[1], field) {
			t.Fatalf("missing %s in %s", field, writes[1])
		}
	}
}
