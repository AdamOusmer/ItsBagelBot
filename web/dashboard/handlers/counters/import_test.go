// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package counters_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	outgressrpc "ItsBagelBot/internal/domain/rpc/outgress"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/tests"
)

func rewardRig(t *testing.T) *tests.Rig {
	t.Helper()
	return sourceRig(t, `{"commands":[]}`)
}

func sourceRig(t *testing.T, commands string) *tests.Rig {
	t.Helper()
	g := newRig(t)
	sub := g.Svc.Config.Subjects
	g.AnswerFunc(t, sub.Loyalty+".counter.get", func(raw []byte) string {
		var req loyaltyrpc.Request
		if codec.Unmarshal(raw, &req) != nil {
			return `{"found":false}`
		}
		return fmt.Sprintf(`{"found":true,"counter":{"name":%q,"scope":"viewer_command","value":"0"}}`, req.Name)
	})
	g.Answer(t, sub.Projector+".commands.get", commands)
	g.Answer(t, sub.Projector+".modules.get", `{"modules":[{"name":"channelpoints","configs":{"rewards":[{"id":"abc","title":"Check In","counter":"visits"},{"id":"def","title":"Other","counter":"wins"}]}}]}`)
	g.AnswerFunc(t, sub.OutgressRPC+".accountage.get", func(raw []byte) string {
		if strings.Contains(string(raw), "target_logins") {
			return `{"viewer_ids":{"alice":"7"}}`
		}
		if strings.Contains(string(raw), "alice") {
			return `{"user_found":true,"target_id":"7","login":"alice"}`
		}
		return `{"user_found":false}`
	})
	return g
}

func TestManualCounterUsesSavedReward(t *testing.T) {
	g := rewardRig(t)
	sub := g.Svc.Config.Subjects.Loyalty
	g.Answer(t, sub+".counter.set", `{"found":true}`)
	form := map[string]any{"name": "visits", "username": "@Alice", "value": "42", "source_id": "", "command": ""}
	g.Client.PostJSON("/counters?/addEntry", form).AssertOK()
	form["source_id"] = "def"
	g.Client.PostJSON("/counters?/addEntry", form).AssertStatus(404)
	form["source_id"], form["command"] = "abc", "Old title"
	g.Client.PostJSON("/counters?/addEntry", form).AssertStatus(404)
	seen := g.Seen(sub + ".counter.set")
	require.Len(t, seen, 1)
	var req loyaltyrpc.Request
	require.NoError(t, codec.Unmarshal([]byte(seen[0]), &req))
	require.Equal(t, loyaltyrpc.Request{UserID: g.UID, Name: "visits", ViewerID: "7", ViewerLogin: "alice", Command: "check in", CounterValue: "42", RequireTarget: true}, req)
}

func TestCounterPreviewAndImport(t *testing.T) {
	g := rewardRig(t)
	sub := g.Svc.Config.Subjects.Loyalty + ".counter.import"
	g.Answer(t, sub, `{"found":true}`)
	form := map[string]any{"name": "visits", "scope": "viewer_command", "source_id": "abc", "command": "Check In", "rows": "checkin_alice,9223372036854775807\ncheckin_missing,12\n@bob,-1"}
	res := g.Client.PostJSON("/counters?/previewEntries", form).AssertOK()
	require.Contains(t, res.Body, `"issue":"unknown"`)
	require.Contains(t, res.Body, `"issue":"invalid"`)
	form["rows"] = `[{"login":"alice","viewerId":"7","value":"9223372036854775807"}]`
	g.Client.PostJSON("/counters?/importEntries", form).AssertOK()
	form["rows"] = `[{"login":"alice","viewerId":"8","value":"4"}]`
	moved := g.Client.PostJSON("/counters?/importEntries", form).AssertOK()
	require.Contains(t, moved.Body, `"issue":"changed"`)
	require.Empty(t, g.Seen(g.Svc.Config.Subjects.Projector+".commands.get"))
	seen := g.Seen(sub)
	require.Len(t, seen, 2)
	for i, raw := range seen {
		var req loyaltyrpc.Request
		require.NoError(t, codec.Unmarshal([]byte(raw), &req))
		require.Equal(t, i == 1, req.Apply)
		require.Equal(t, []loyaltyrpc.CounterEntry{{ViewerID: "7", ViewerLogin: "alice", Value: 9223372036854775807}}, req.Entries)
	}
}

func TestDuplicateViewerNeverImported(t *testing.T) {
	g := rewardRig(t)
	res := g.Client.PostJSON("/counters?/previewEntries", map[string]any{"name": "visits", "scope": "viewer_command", "command": "Check In", "rows": "checkin_Alice,15\nalice_checkins,18"}).AssertOK()
	require.Equal(t, 2, strings.Count(res.Body, `"issue":"duplicate"`))
	require.Empty(t, g.Seen(g.Svc.Config.Subjects.Loyalty+".counter.import"))
}

func TestImportRequiresOwnerEvenWithModuleAccess(t *testing.T) {
	g := tests.NewDelegateRig(t, func(s *session.Session) { s.Sections = []string{"modules"} })
	g.AnswerState(t, `{"status":"free","active":true}`)
	for _, action := range []string{"previewEntries", "importEntries"} {
		g.Client.PostJSON("/counters?/"+action, map[string]any{"name": "visits", "scope": "viewer", "rows": "alice,1"}).AssertStatus(403)
	}
	require.Empty(t, g.Seen(g.Svc.Config.Subjects.Loyalty+".counter.get"))
}

const linkedCommands = `{"commands":[
	{"name":"hug","aliases":["hugs"],"response":"{counter:target:Hugs|0} {counter:hugs}"},
	{"name":"wave","bump_counter":"waves"},
	{"name":"other","bump_counter":"wins"},
	{"name":"visit","response":"{count:visits}"},
	{"name":"unrelated","response":"{counter:hugs2}"}
]}`

func TestCounterPageSources(t *testing.T) {
	g := sourceRig(t, linkedCommands)
	sub := g.Svc.Config.Subjects.Loyalty
	g.Answer(t, sub+".counter.list", `{"counters":[{"name":"visits","scope":"viewer_command","value":"0"},{"name":"hugs","scope":"viewer_command","value":"0"},{"name":"wins","scope":"command","value":"0"}]}`)
	g.Answer(t, sub+".counter.entries", `{"entries":[]}`)
	for _, tc := range []struct {
		query, selected string
		count           int
		unavailable     bool
	}{
		{"hugs", "!hug", 1, false},
		{"wins", "def", 1, false},
		{"visits", "", 2, false},
		{"visits&reward=abc", "abc", 2, false},
		{"visits&reward=def", "", 2, true},
	} {
		page := g.Client.Get("/counters?c=" + tc.query).AssertOK().AssertInertia("Counters")
		page.AssertProp("sourceID", tc.selected)
		page.AssertProp("sourcesUnavailable", tc.unavailable)
		require.Len(t, page.Prop[[]map[string]string]("sources"), tc.count)
	}
}

func TestEntryUsesCanonicalCommand(t *testing.T) {
	g := sourceRig(t, linkedCommands)
	sub := g.Svc.Config.Subjects.Loyalty + ".counter.set"
	g.Answer(t, sub, `{"found":true}`)
	form := map[string]any{"name": "visits", "username": "alice", "value": "9"}
	g.Client.PostJSON("/counters?/addEntry", form).AssertStatus(400)
	for i, tc := range []struct{ name, id, command string }{
		{"hugs", "", "hug"},
		{"waves", "", "wave"},
		{"visits", "!visit", "visit"},
		{"visits", "abc", "check in"},
	} {
		form["name"], form["source_id"] = tc.name, tc.id
		g.Client.PostJSON("/counters?/addEntry", form).AssertOK()
		seen := g.Seen(sub)
		require.Len(t, seen, i+1)
		var req loyaltyrpc.Request
		require.NoError(t, codec.Unmarshal([]byte(seen[i]), &req))
		require.Equal(t, tc.command, req.Command)
	}
}

func TestViewerImportBatchesUniqueLogins(t *testing.T) {
	g := rewardRig(t)
	var input strings.Builder
	for i := range outgressrpc.MaxUserLookup + 1 {
		fmt.Fprintf(&input, "viewer%d,4\n", i)
	}
	input.WriteString("viewer0,2")
	g.Client.PostJSON("/counters?/previewEntries", map[string]any{"name": "visits", "scope": "viewer_command", "command": "Check In", "rows": input.String()}).AssertOK()
	seen := g.Seen(g.Svc.Config.Subjects.OutgressRPC + ".accountage.get")
	require.Len(t, seen, 2)
	for i, want := range []int{outgressrpc.MaxUserLookup, 1} {
		var req outgressrpc.AccountAgeRequest
		require.NoError(t, codec.Unmarshal([]byte(seen[i]), &req))
		require.Len(t, req.TargetLogins, want)
	}
}
