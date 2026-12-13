// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/event/lane"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/internal/testnats"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type checkinStore struct {
	autoLoyalty
	scope  string
	writes []CounterAssignment
	err    error
}

func (s *checkinStore) CounterPeek(_ context.Context, target CounterTarget) (loyaltyrpc.Counter, bool, error) {
	return loyaltyrpc.Counter{Name: target.Name, Scope: s.scope, Value: 99}, s.scope != "", nil
}

func (s *checkinStore) CounterSet(_ context.Context, set CounterAssignment) (bool, error) {
	s.writes = append(s.writes, set)
	return s.err == nil, s.err
}

type checkinFixture struct {
	views   map[string]projection.ModuleView
	store   checkinStore
	pub     fakePublisher
	lookups []string
}

func (f *checkinFixture) ResolveLogin(ctx context.Context, login string) (string, bool, error) {
	f.lookups = append(f.lookups, login)
	return autoAccounts{"alice": "7", "bob": "8"}.ResolveLogin(ctx, login)
}

func (f *checkinFixture) pipeline(t *testing.T, channel string) *Pipeline {
	t.Helper()
	f.store.scope = data.CounterScopeViewerCommand
	f.views = map[string]projection.ModuleView{
		catalog.ModChannelpoints: {IsEnabled: true, Configs: []byte(`{"checkinSync":true,"rewards":[
			{"title":"Another reward","counter":"other"},
			{"title":"Check In","counter":"checkin","counterScope":"viewer_command","isEnabled":false,"action":"chat"}
		]}`)},
	}
	log := zap.NewNop()
	d := Deps{
		Log: log, Pub: &f.pub, Proj: fakeReader{modules: f.views}, Loyalty: &f.store,
		TwitchAccounts: f,
		Dedup:          NewEventDedup(newRecordingStore(), "checkin:", time.Minute, log),
	}
	registry := NewRegistry(log, emitModule("echo", module.KindDefault, "ordinary chat"))
	p := NewPipeline(d, registry, Config{CheckinChannelID: channel, OutgressStandard: standardSubj})
	t.Cleanup(p.Close)
	return p
}

func checkinChat(text string) lane.Envelope {
	env := chatEnv(text, "")
	env.ChatterUserID, env.ChatterUserLogin = env.BroadcasterUserID, "owner"
	return env
}

func TestProcessCheckinSyncSetsAbsoluteTotalsSilently(t *testing.T) {
	var f checkinFixture
	p := f.pipeline(t, "123")
	for _, tc := range []struct {
		msgID, text string
		mentions    []lane.Mention
	}{
		{"first", "welcome cs_u Alice cs_b 42 today", nil},
		{"next", "cs_b 0!  cs_u @Bob,", []lane.Mention{{UserID: "7", UserLogin: "alice"}, {UserID: "28", UserLogin: "bob"}}},
		{"correct", "cs_b 5\tcs_u alice", nil},
		{"first", "welcome cs_u Alice cs_b 42 today", nil},
	} {
		env := checkinChat(tc.text)
		env.MsgID, env.Mentions = tc.msgID, tc.mentions
		msg := bus.NewMessage(tc.msgID, rawJSON(env))
		require.NoError(t, p.Process(msg))
		awaitCompletion(t, msg, true)
	}
	assert.Equal(t, []CounterAssignment{
		{BroadcasterID: 123, Name: "checkin", ViewerID: 7, ViewerLogin: "alice", Command: "check in", Value: 42, RequireTarget: true},
		{BroadcasterID: 123, Name: "checkin", ViewerID: 28, ViewerLogin: "bob", Command: "check in", Value: 0, RequireTarget: true},
		{BroadcasterID: 123, Name: "checkin", ViewerID: 7, ViewerLogin: "alice", Command: "check in", Value: 5, RequireTarget: true},
	}, f.store.writes)
	assert.Empty(t, f.store.bumps)
	assert.Empty(t, f.pub.snapshot())

	assert.Equal(t, []string{"alice", "alice"}, f.lookups)
}

func TestProcessCheckinSyncChannelAndSwitch(t *testing.T) {
	const text = "cs_u alice cs_b 17"
	var f checkinFixture
	p := f.pipeline(t, "123")
	require.Empty(t, replies(t, p, checkinChat(text)))
	trial := checkinChat(text)
	trial.Origin = "trial"
	replies(t, p, trial)
	for _, tc := range []struct {
		name          string
		owner, sender string
	}{
		{"viewer in channel", "123", "7"},
		{"owner in another channel", "456", "123"},
		{"other broadcaster", "456", "456"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := checkinChat(text)
			env.BroadcasterUserID, env.ChatterUserID = tc.owner, tc.sender
			require.Len(t, replies(t, p, env), 1)
		})
	}
	for _, config := range []string{
		`{"checkinSync":false,"rewards":[{"counter":"checkin","title":"Check In"}]}`,
		`{"rewards":[{"counter":"checkin","title":"Check In"}]}`,
		`{"checkinSync":true,"rewards":[{"counter":"other","title":"Check In"}]}`,
		`{"checkinSync":true,"rewards":[{"counter":"checkin","title":"one"},{"counter":"checkin","title":"two"}]}`,
	} {
		f.views[catalog.ModChannelpoints] = projection.ModuleView{IsEnabled: true, Configs: []byte(config)}
		assert.Len(t, replies(t, p, checkinChat(text)), 1)
	}
	assert.Len(t, f.store.writes, 1)
	assert.Equal(t, []string{"alice"}, f.lookups)
}

func TestProcessCheckinSyncIgnoresUnsafeInput(t *testing.T) {
	for _, text := range []string{
		"cs_u alice", "cs_b 1", "cs_u cs_b 2", "cs_b 1 cs_u", "cs_u alice cs_b",
		"cs_u alice cs_b 1.5", "cs_u alice cs_b -2", "cs_u alice cs_b 9223372036854775808",
		"cs_u alice cs_b 1 cs_b 2", "cs_u alice cs_u bob cs_b 1", "xcs_u alice cs_b 1",
		"cs_u alice cs_bad 1", "cs_u @alice cs_b 5", "cs_u unknown cs_b 4", "cs_u a/b cs_b 4",
	} {
		t.Run(text, func(t *testing.T) {
			var f checkinFixture
			p := f.pipeline(t, "123")
			replies(t, p, checkinChat(text))
			assert.Empty(t, f.store.writes)
		})
	}
}

func TestProcessCheckinSyncRequiresConfiguredDestination(t *testing.T) {
	for _, tc := range []struct{ channel, scope string }{
		{"", data.CounterScopeViewerCommand}, {"123", ""}, {"123", data.CounterScopeChannel},
		{"123", data.CounterScopeCommand}, {"123", data.CounterScopeViewer},
	} {
		t.Run(tc.channel+"/"+tc.scope, func(t *testing.T) {
			var f checkinFixture
			p := f.pipeline(t, tc.channel)
			f.store.scope = tc.scope
			replies(t, p, checkinChat("cs_u alice cs_b 2"))
			assert.Empty(t, f.store.writes)
		})
	}
}

func TestProcessCheckinSyncRetriesFailedWrites(t *testing.T) {
	var f checkinFixture
	p := f.pipeline(t, "123")
	env := checkinChat("cs_u alice cs_b 7")
	env.MsgID = "retry"
	f.store.err = context.DeadlineExceeded
	first := bus.NewMessage("first", rawJSON(env))
	require.ErrorIs(t, p.Process(first), context.DeadlineExceeded)
	awaitCompletion(t, first, false)

	f.store.err = nil
	retry := bus.NewMessage("retry", rawJSON(env))
	require.NoError(t, p.Process(retry))
	awaitCompletion(t, retry, true)
	assert.Len(t, f.store.writes, 2)
	assert.Empty(t, f.pub.snapshot())
}

func TestCounterSetForwardsViewerIdentity(t *testing.T) {
	nc := testnats.Connect(t)
	requests := make(chan []byte, 1)
	_, err := nc.Subscribe(counterRPCPrefix+".counter.set", func(msg *nats.Msg) {
		requests <- msg.Data
		_ = msg.Respond([]byte(`{"found":true}`))
	})
	require.NoError(t, err)
	require.NoError(t, nc.Flush())
	rpc := NewLoyaltyRPC(nc, counterRPCPrefix)
	found, err := rpc.CounterSet(t.Context(), CounterAssignment{
		BroadcasterID: 123, Name: "checkin", ViewerID: 7, ViewerLogin: "alice", Command: "daily", Value: 42, RequireTarget: true,
	})
	require.NoError(t, err)
	require.True(t, found)
	var req loyaltyrpc.Request
	require.NoError(t, codec.Unmarshal(<-requests, &req))
	assert.Equal(t, loyaltyrpc.Request{
		UserID: "123", Name: "checkin", ViewerID: "7", ViewerLogin: "alice", Command: "daily", Value: 42, RequireTarget: true,
	}, req)
}
