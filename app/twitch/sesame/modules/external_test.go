// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"errors"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/lane"
	"ItsBagelBot/internal/domain/outgress"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const testUUID = "deadbeefdeadbeefdeadbeefdeadbeef"

var gossipModules = map[string]func(engine.Deps) module.Module{
	"urchin":      Urchin,
	"valorant":    Valorant,
	"codm":        CODM,
	"clashroyale": ClashRoyale,
	"fortnite":    Fortnite,
	"mcsr":        Mcsr,
}

func gossipDeps(gw engine.GossipCaller) engine.Deps {
	return engine.Deps{Gossip: gw, Log: zap.NewNop()}
}

func gameCtx(config string) *module.Context {
	c := &module.Context{
		Env: lane.Envelope{
			Type:                 "channel.chat.message",
			BroadcasterUserID:    "2",
			BroadcasterUserLogin: "streamer",
			ChatterUserID:        "9",
			ChatterUserLogin:     "viewer",
		},
		BroadcasterID: 2,
		Log:           zap.NewNop(),
	}
	return withConfig(c, config)
}

type gossipChat struct {
	module string
	text   string
	config string
}

type gossipCall struct {
	route string
	req   gossiprpc.Request
}

type gossipCase struct {
	name     string
	chat     gossipChat
	replies  map[string]any
	err      error
	exact    string
	contains []string
	call     *gossipCall
	route    string
	silent   bool
	noCall   bool
	wantErr  bool
}

func (tc gossipCase) fakeGossip() *fakeGossip {
	return &fakeGossip{replies: tc.replies, err: tc.err}
}

func runGossipCase(t *testing.T, tc gossipCase) {
	t.Helper()
	gw := tc.fakeGossip()
	m := gossipModules[tc.chat.module](gossipDeps(gw))
	out, err := runChatErr(t, m, gameCtx(tc.chat.config), tc.chat.text)
	assert.Equal(t, tc.wantErr, err != nil)
	assertGossipOutput(t, tc, out)
	assertGossipCalls(t, tc, gw)
}

func assertGossipOutput(t *testing.T, tc gossipCase, out []module.Output) {
	t.Helper()
	if tc.silent {
		assert.Empty(t, out)
		return
	}
	require.Len(t, out, 1)
	assert.Equal(t, outgress.TypeChat, out[0].Type)
	assert.Equal(t, "2", out[0].BroadcasterID)
	assertText(t, out[0].Text, textWant{tc.exact, tc.contains, nil})
}

func assertGossipCalls(t *testing.T, tc gossipCase, gw *fakeGossip) {
	t.Helper()
	gw.mu.Lock()
	defer gw.mu.Unlock()
	if tc.silent || tc.noCall {
		assert.Empty(t, gw.calls, "no upstream call may be made")
		return
	}
	if tc.call == nil && tc.route == "" {
		return
	}
	require.NotEmpty(t, gw.calls)
	last := gw.calls[len(gw.calls)-1]
	got := gossipCall{last.provider + "." + last.endpoint, last.req}
	if tc.route != "" {
		assert.Equal(t, tc.route, got.route)
	}
	if tc.call != nil {
		assert.Equal(t, *tc.call, got)
	}
}

func runGossipCases(t *testing.T, cases []gossipCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { runGossipCase(t, tc) })
	}
}

type snapshotCase struct {
	name    string
	module  string
	event   string
	config  string
	replies map[string]any
	call    *gossipCall
}

func runSnapshotCases(t *testing.T, cases []snapshotCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			done := make(chan struct{})
			gw := &fakeGossip{replies: tc.replies, done: done}
			c := eventCtx(eventInput{tc.event, "", tc.config})
			c.Env.BroadcasterUserID, c.Env.BroadcasterUserLogin = "2", "streamer"
			assert.Empty(t, runEvent(t, gossipModules[tc.module](gossipDeps(gw)), c), "snapshot handlers must not chat")
			if tc.call == nil {
				gw.mu.Lock()
				defer gw.mu.Unlock()
				assert.Empty(t, gw.calls)
				return
			}
			select {
			case <-done:
			case <-time.After(2 * time.Second):
				t.Fatalf("%s never called gossip", tc.event)
			}
			last := gw.lastCall(t)
			assert.Equal(t, *tc.call, gossipCall{last.provider + "." + last.endpoint, last.req})
		})
	}
}

func gossipText(t *testing.T, tc gossipCase) string {
	t.Helper()
	m := gossipModules[tc.chat.module](gossipDeps(tc.fakeGossip()))
	out := runChat(t, m, gameCtx(tc.chat.config), tc.chat.text)
	require.Len(t, out, 1)
	return out[0].Text
}

func TestSessionReadsCarryTheStreamStart(t *testing.T) {
	const account = `{"account":"Linked"}`
	type read func(*testing.T, engine.Deps)
	command := func(name, text string) read {
		return func(t *testing.T, d engine.Deps) { runChat(t, gossipModules[name](d), gameCtx(account), text) }
	}
	variables := func(name, group string) read {
		return func(t *testing.T, d engine.Deps) {
			_, err := variableGroupReader(t, d, name, group)(t.Context(), gameCtx(account))
			require.NoError(t, err)
		}
	}
	started := time.Now().Add(-time.Hour)
	live := &fakeUptime{result: engine.UptimeResult{Live: true, StartedAt: started}}
	for _, tc := range []struct {
		name   string
		read   read
		uptime *fakeUptime
		want   time.Time
	}{
		{"mcsr command", command("mcsr", "!session"), live, started},
		{"mcsr variables", variables("mcsr", "session"), live, started},
		{"fortnite command", command("fortnite", "!fnsession"), live, started},
		{"fortnite variables", variables("fortnite", "session"), live, started},
		{"an unknown start is left out", command("mcsr", "!session"), &fakeUptime{err: errors.New("boom")}, time.Time{}},
		{"season stats need no start", command("mcsr", "!elo"), live, time.Time{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gw := &fakeGossip{replies: variableGameReplyFixtures()}
			d := gossipDeps(gw)
			d.Uptime = tc.uptime
			tc.read(t, d)
			assert.Equal(t, tc.want, gw.lastCall(t).req.StreamStartedAt)
		})
	}
	assert.Equal(t, "2", live.got)
}

func TestAutomaticSnapshotsSkipInvalidAccountsButStillClearSessions(t *testing.T) {
	for _, tc := range []struct {
		name, provider, event, config string
		clear                         bool
	}{
		{"fortnite missing account", "fortnite", "stream.online", `{}`, false},
		{"mcsr missing account", "mcsr", "stream.online", `{}`, false},
		{"fortnite unsupported account type", "fortnite", "stream.online", `{"account":"Ninja","accountType":"psn"}`, false},
		{"fortnite invalid config", "fortnite", "stream.online", `{"account":`, false},
		{"mcsr invalid config", "mcsr", "stream.online", `{"account":`, false},
		{"fortnite invalid enabled type", "fortnite", "stream.online", `{"account":"Ninja","sessionEnabled":true}`, false},
		{"fortnite invalid account type field", "fortnite", "stream.online", `{"account":"Ninja","accountType":true}`, false},
		{"mcsr invalid account field", "mcsr", "stream.online", `{"account":true}`, false},
		{"fortnite clearing needs no account", "fortnite", "stream.offline", `{}`, true},
		{"mcsr clearing needs no account", "mcsr", "stream.offline", `{}`, true},
		{"fortnite clearing ignores account type", "fortnite", "stream.offline", `{"account":"Ninja","accountType":"psn"}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gw := &fakeGossip{replies: map[string]any{
				"fortnite.session_end": gossiprpc.FortniteSnapshotReply{},
				"mcsr.session_end":     gossiprpc.McsrSnapshotReply{},
			}}
			d := gossipDeps(gw)
			d.Seq = engine.NewSequencer()
			c := eventCtx(eventInput{tc.event, "", tc.config})
			assert.Empty(t, runEvent(t, gossipModules[tc.provider](d), c))
			drained := make(chan struct{})
			d.Seq.Do(c.BroadcasterID, func() { close(drained) })
			select {
			case <-drained:
			case <-time.After(time.Second):
				t.Fatal("snapshot work did not drain")
			}
			gw.mu.Lock()
			defer gw.mu.Unlock()
			if !tc.clear {
				assert.Empty(t, gw.calls, "invalid automatic snapshots must not reach Gossip")
				return
			}
			require.Len(t, gw.calls, 1)
			assert.Equal(t, "session_end", gw.calls[0].endpoint)
			assert.Equal(t, gossiprpc.Request{ChannelID: "2"}, gw.calls[0].req)
		})
	}
}
