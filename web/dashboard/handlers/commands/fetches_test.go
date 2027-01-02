// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package commands_test

import (
	"testing"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/tests"
)

const (
	savedSources = `{"fetches":[{"name":"weather","url":"https://api.example.com/data","key_label":"forecast"}],"keys":[{"label":"forecast"},{"label":"other"}]}`
	savedURL     = "https://api.example.com/data"
	newURL       = "https://elsewhere.example.com/data"
)

func ownerFetchRig(t *testing.T) *tests.Rig {
	t.Helper()
	return newRig(t)
}

func helperFetchRig(t *testing.T) *tests.Rig {
	t.Helper()
	g := tests.NewDelegateRig(t, func(s *session.Session) { s.Sections = []string{"commands"} })
	g.AnswerState(t, `{"status":"free","active":true}`)
	return g
}

func TestStoredKeysFollowSavedAddressesForHelpers(t *testing.T) {
	cases := []struct {
		name   string
		rig    func(*testing.T) *tests.Rig
		list   string
		url    string
		key    string
		status int
		sent   int
	}{
		{"helper, new address with a key", helperFetchRig, savedSources, newURL, "forecast", 403, 0},
		{"helper, saved address with another key", helperFetchRig, savedSources, savedURL, "other", 403, 0},
		{"helper, saved sources unreadable", helperFetchRig, "{", savedURL, "forecast", 403, 0},
		{"helper, saved address and key", helperFetchRig, savedSources, savedURL, "forecast", 200, 1},
		{"helper, new address without a key", helperFetchRig, savedSources, newURL, "", 200, 1},
		{"owner, new address with a key", ownerFetchRig, savedSources, newURL, "forecast", 200, 1},
	}
	for _, action := range []string{"/commands?/savefetch", "/commands?/testfetch"} {
		for _, c := range cases {
			t.Run(action+" "+c.name, func(t *testing.T) {
				g := c.rig(t)
				rehearse := gossiprpc.Subject(g.Svc.Config.Subjects.Gossip, "custom", "fetch")
				upsert := g.Svc.Config.Subjects.Commands + ".fetch_set_def"
				g.Answer(t, g.Svc.Config.Subjects.Commands+".fetch_list", c.list)
				g.Answer(t, rehearse, `{"status":"ok","values":["ok"],"ms":5,"sample":"ok"}`)
				g.Answer(t, upsert, `{}`)
				g.Client.PostJSON(action, map[string]any{"name": "tides", "url": c.url, "kind": "plain", "key_label": c.key}).AssertStatus(c.status)
				if sent := len(g.Seen(rehearse)) + len(g.Seen(upsert)); sent != c.sent {
					t.Fatalf("outbound requests = %d, want %d", sent, c.sent)
				}
			})
		}
	}
}
