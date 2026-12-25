// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package playqueue_test

import (
	"encoding/json"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"

	drawrpc "ItsBagelBot/internal/domain/rpc/draw"
	"ItsBagelBot/internal/domain/rpc/manage"
	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"
	"ItsBagelBot/pkg/playqueue"

	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/tests"
)

const queueRow = `[{"name":"queue","is_enabled":true,"revision":4,"configs":{"partySize":"2","gameMinutes":"10","access":"sub","rewardId":"rw-1","blocked":[{"id":"9","n":"Otter"}]}}]`

type rig struct {
	*tests.Rig
	t *testing.T
}

func newRig(t *testing.T, rows string) rig {
	t.Helper()
	g := rig{Rig: tests.NewRig(t, nil), t: t}
	return g.withModules(rows)
}

func (g rig) withModules(rows string) rig {
	g.AnswerState(g.t, `{"status":"free","active":true}`)
	g.Answer(g.t, g.Svc.Config.Subjects.Projector+".modules.get", `{"modules":`+rows+`}`)
	g.Answer(g.t, g.Svc.Config.Subjects.Modules+".list", `{"modules":`+rows+`}`)
	return g
}

func (g rig) answerQueue(verb, reply string) string {
	subject := drawrpc.QueuePrefix + "." + verb
	g.Answer(g.t, subject, reply)
	return subject
}

func (g rig) join(entry playqueue.Entry) {
	g.t.Helper()
	channel, err := strconv.ParseUint(g.UID, 10, 64)
	if err != nil {
		g.t.Fatal(err)
	}
	store := playqueue.NewStore(g.Svc.Valkey)
	if err := store.Open(g.t.Context(), channel, playqueue.Opening{}); err != nil {
		g.t.Fatal(err)
	}
	if _, err := store.Join(g.t.Context(), channel, playqueue.JoinRequest{Entry: entry, Force: true, Now: time.Now()}); err != nil {
		g.t.Fatal(err)
	}
}

func lastRequest[T any](g rig, subject string) T {
	g.t.Helper()
	var sent T
	seen := g.Seen(subject)
	if len(seen) == 0 {
		g.t.Fatalf("no request on %s", subject)
	}
	if err := json.Unmarshal([]byte(seen[len(seen)-1]), &sent); err != nil {
		g.t.Fatal(err)
	}
	return sent
}

func TestPageShowsTheLineAndSettings(t *testing.T) {
	g := newRig(t, queueRow)
	g.Answer(t, g.Svc.Config.Subjects.OutgressRPC+".channelpoints.list", `{"rewards":[{"id":"rw-1","title":"Move up","cost":900}]}`)
	g.join(playqueue.Entry{ID: "42", Login: "alice", Name: "Alice", Note: "Diamond 2", Standing: playqueue.VIP})
	page := g.Client.Get("/playqueue").AssertOK().AssertInertia("PlayQueue")
	for path, want := range map[string]any{
		"enabled": true, "revision": 4, "config.partySize": "2", "blocked.0.n": "Otter", "reward.title": "Move up",
		"line.open": true, "line.access": "sub", "line.waiting.0.name": "Alice", "line.waiting.0.note": "Diamond 2",
		"line.waiting.0.role": "vip", "line.waiting.0.wait": 0, "degraded": false,
	} {
		page.AssertProp(path, want)
	}
}

func TestLiveLineIsNeverCached(t *testing.T) {
	g := newRig(t, `[]`)
	res := g.Client.Get("/playqueue/live").AssertOK().AssertJSONPath("open", false).AssertJSONPath("access", "everyone")
	if got := res.Header.Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
}

func TestQueueActionsReachTheBot(t *testing.T) {
	cases := []struct {
		action string
		fields map[string]any
		want   drawrpc.QueueRequest
	}{
		{"open", map[string]any{"access": "vip"}, drawrpc.QueueRequest{Access: "vip"}},
		{"close", map[string]any{"seconds": "60"}, drawrpc.QueueRequest{Seconds: 60}},
		{"next", map[string]any{"count": "3"}, drawrpc.QueueRequest{Count: 3}},
		{"rotate", nil, drawrpc.QueueRequest{}},
		{"pick", map[string]any{"player": "42"}, drawrpc.QueueRequest{Players: []string{"42"}}},
		{"move", map[string]any{"player": "42", "spot": "1"}, drawrpc.QueueRequest{Players: []string{"42"}, Spot: 1}},
		{"remove", map[string]any{"player": "guest:sam"}, drawrpc.QueueRequest{Players: []string{"guest:sam"}}},
		{"add", map[string]any{"name": "Sam"}, drawrpc.QueueRequest{Name: "Sam"}},
		{"shuffle", nil, drawrpc.QueueRequest{}},
		{"clear", nil, drawrpc.QueueRequest{}},
	}
	for _, c := range cases {
		t.Run(c.action, func(t *testing.T) {
			g := newRig(t, queueRow)
			subject := g.answerQueue(c.action, `{"done":true}`)
			g.Client.PostJSON("/playqueue?/"+c.action, c.fields).AssertOK().AssertJSONPath("line.access", "sub")
			c.want.UserID, c.want.ActorID, c.want.ActorName, c.want.Source = g.UID, g.UID, "Streamer", "dashboard"
			if got := lastRequest[drawrpc.QueueRequest](g, subject); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("sent %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestSeveralTickedViewersReachTheBot(t *testing.T) {
	for _, action := range []string{"pick", "move", "remove"} {
		t.Run(action, func(t *testing.T) {
			g := newRig(t, queueRow)
			subject := g.answerQueue(action, `{"done":true}`)
			g.Client.WithHeader("Accept", "application/json").Upload("/playqueue?/"+action, url.Values{"player[]": {"42", "43"}}).AssertOK()
			if got := lastRequest[drawrpc.QueueRequest](g, subject).Players; !slices.Equal(got, []string{"42", "43"}) {
				t.Fatalf("sent %v", got)
			}
		})
	}
}

func TestRefusedActionsExplainAndRefreshTheLine(t *testing.T) {
	g := newRig(t, queueRow)
	g.answerQueue("pick", `{"reason":"gone","error":"queue action no longer applies","code":"conflict"}`)
	g.Client.PostJSON("/playqueue?/pick", map[string]any{"player": "42"}).
		AssertStatus(409).AssertJSONPath("reason", "gone").AssertJSONPath("line.access", "sub")
	g.Client.PostJSON("/playqueue?/move", map[string]any{"player": "42", "spot": "-1"}).AssertStatus(400)
	g.Client.PostJSON("/playqueue?/block", map[string]any{"entries": `[{"id":"guest:sam","n":"Sam"}]`}).
		AssertStatus(409).AssertJSONPath("reason", "invalid")
}

func TestBlockingKeepsTheListAndClearsTheSpot(t *testing.T) {
	cases := []struct {
		action string
		fields map[string]any
		want   string
	}{
		{"block", map[string]any{"entries": `[{"id":"42","n":"Alice"},{"id":"43","n":"Bob"}]`}, `[{"id":"9","n":"Otter"},{"id":"42","n":"Alice"},{"id":"43","n":"Bob"}]`},
		{"block", map[string]any{"entries": `[{"id":"9","n":"Otter"}]`}, `[{"id":"9","n":"Otter"}]`},
		{"unblock", map[string]any{"player": "9"}, `[]`},
	}
	for _, c := range cases {
		g := newRig(t, queueRow)
		patch := g.Svc.Config.Subjects.Modules + ".patch"
		g.Answer(t, patch, `{"rev":5,"modules":[]}`)
		g.answerQueue("remove", `{"reason":"gone","error":"late","code":"conflict"}`)
		g.Client.PostJSON("/playqueue?/"+c.action, c.fields).AssertOK()
		sent := lastRequest[modulesrpc.DashboardRequest](g, patch)
		var stored struct {
			Blocked json.RawMessage `json:"blocked"`
		}
		if err := json.Unmarshal(sent.Configs, &stored); err != nil || string(stored.Blocked) != c.want {
			t.Fatalf("%s stored %s (%v), want %s", c.action, stored.Blocked, err, c.want)
		}
		kept := sent.ExpectedRev != nil && *sent.ExpectedRev == 4 && sent.IsEnabled
		if !kept {
			t.Fatalf("%s sent %+v, want revision 4 with the module left on", c.action, sent)
		}
	}
}

func TestRewardIsStoredByID(t *testing.T) {
	g := newRig(t, `[{"name":"queue","is_enabled":true,"revision":4}]`)
	create, patch := g.Svc.Config.Subjects.OutgressRPC+".channelpoints.create", g.Svc.Config.Subjects.Modules+".patch"
	g.Answer(t, create, `{"reward":{"id":"rw-9","title":"Move up","cost":900}}`)
	g.Answer(t, patch, `{"rev":5,"modules":[]}`)
	g.Client.PostJSON("/playqueue?/saveReward", map[string]any{"title": "", "cost": "900"}).AssertStatus(400)
	g.Client.PostJSON("/playqueue?/saveReward", map[string]any{"title": "Move up", "cost": "900"}).AssertOK()
	if got := string(lastRequest[modulesrpc.DashboardRequest](g, patch).Configs); got != `{"rewardId":"rw-9"}` {
		t.Fatalf("stored %s", got)
	}
}

func TestRewardChangesApplyToTheShownReward(t *testing.T) {
	done, missing := map[string]any{"ok": true}, map[string]any{"ok": false, "code": "not_found"}
	for _, c := range []struct {
		name   string
		action string
		shown  string
		stored string
		status int
		reply  map[string]any
		sent   []int
	}{
		{"saving the stored reward", "saveReward", "rw-1", "rw-1", 200, done, []int{0, 1, 0, 1}},
		{"saving a removed reward", "saveReward", "rw-1", "", 400, missing, []int{0, 0, 0, 0}},
		{"saving a reward replaced since", "saveReward", "rw-1", "rw-2", 400, missing, []int{0, 0, 0, 0}},
		{"deleting the stored reward", "deleteReward", "rw-1", "rw-1", 200, done, []int{0, 0, 1, 1}},
		{"deleting a removed reward", "deleteReward", "rw-1", "", 200, done, []int{0, 0, 0, 0}},
		{"deleting a reward replaced since", "deleteReward", "rw-1", "rw-2", 400, missing, []int{0, 0, 0, 0}},
		{"deleting from a page that names no reward", "deleteReward", "", "rw-2", 200, done, []int{0, 0, 1, 1}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t, `[{"name":"queue","is_enabled":true,"revision":4,"configs":{"rewardId":"`+c.stored+`"}}]`)
			rewards, patch := g.Svc.Config.Subjects.OutgressRPC+".channelpoints", g.Svc.Config.Subjects.Modules+".patch"
			g.Answer(t, rewards+".list", `{"rewards":[]}`)
			g.Answer(t, rewards+".create", `{"reward":{"id":"rw-9","title":"Move up","cost":900}}`)
			g.Answer(t, rewards+".update", `{"reward":{"id":"rw-1","title":"Move up","cost":900}}`)
			g.Answer(t, rewards+".delete", `{}`)
			g.Answer(t, patch, `{"rev":5,"modules":[]}`)

			g.Client.PostJSON("/playqueue?/"+c.action, map[string]any{"reward_id": c.shown, "title": "Move up", "cost": "900"}).
				AssertStatus(c.status).AssertJSON(c.reply)

			sent := []int{len(g.Seen(rewards + ".create")), len(g.Seen(rewards + ".update")), len(g.Seen(rewards + ".delete")), len(g.Seen(patch))}
			if !slices.Equal(sent, c.sent) {
				t.Fatalf("create, update, delete and patch requests %v, want %v", sent, c.sent)
			}
		})
	}
}

func TestSavingTheRewardKeepsItsVisibility(t *testing.T) {
	for _, c := range []struct {
		name, stored, live, verb string
		shown                    bool
	}{
		{"a hidden reward", "rw-1", `{"id":"rw-1","is_enabled":false}`, "update", false},
		{"a visible reward", "rw-1", `{"id":"rw-1","is_enabled":true}`, "update", true},
		{"a new reward starts visible", "", "", "create", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t, `[{"name":"queue","is_enabled":true,"revision":4,"configs":{"rewardId":"`+c.stored+`"}}]`)
			rewards := g.Svc.Config.Subjects.OutgressRPC + ".channelpoints."
			g.Answer(t, rewards+"list", `{"rewards":[`+c.live+`]}`)
			g.Answer(t, rewards+c.verb, `{"reward":{"id":"rw-1","title":"Move up","cost":900}}`)
			g.Answer(t, g.Svc.Config.Subjects.Modules+".patch", `{"rev":5,"modules":[]}`)

			g.Client.PostJSON("/playqueue?/saveReward", map[string]any{"title": "Move up", "cost": "900"}).AssertOK()

			if sent := lastRequest[manage.RewardRequest](g, rewards+c.verb).Reward; sent.IsEnabled != c.shown {
				t.Fatalf("sent %+v, want visible %t", sent, c.shown)
			}
		})
	}
}

func TestSettingsSaveOnlyWhatChanged(t *testing.T) {
	g := newRig(t, queueRow)
	patch := g.Svc.Config.Subjects.Modules + ".patch"
	g.Answer(t, patch, `{"rev":5,"modules":[]}`)
	body := map[string]any{"partial": `{"maxSize":"30"}`, "is_enabled": "on", "expected_rev": "4"}
	g.Client.PostJSON("/playqueue?/patch", body).AssertOK().AssertJSONPath("rev", 5)
	if got := string(lastRequest[modulesrpc.DashboardRequest](g, patch).Configs); got != `{"maxSize":"30"}` {
		t.Fatalf("stored %s", got)
	}
	for _, refused := range []string{`{"access":"friends"}`, `{"maxSize":"30","rewardId":"stolen"}`} {
		g.Client.PostJSON("/playqueue?/patch", map[string]any{"partial": refused}).AssertStatus(400)
	}
}

func TestDelegatesActForTheBroadcaster(t *testing.T) {
	delegate := func(sections ...string) rig {
		return rig{Rig: tests.NewDelegateRig(t, func(s *session.Session) { s.Sections = sections }), t: t}.withModules(queueRow)
	}
	g := delegate("modules")
	subject := g.answerQueue("next", `{"done":true}`)
	g.Client.PostJSON("/playqueue?/next", nil).AssertOK()
	if got := lastRequest[drawrpc.QueueRequest](g, subject); got.UserID != g.OwnerID || got.ActorID != g.UID {
		t.Fatalf("sent %+v, want broadcaster %s and actor %s", got, g.OwnerID, g.UID)
	}
	delegate("commands").Client.PostJSON("/playqueue?/next", nil).AssertRedirect("/commands")
}
