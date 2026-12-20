// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package mcsr_test

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/app/gossip/internal/providers/mcsr"
	"ItsBagelBot/app/gossip/internal/providertest"
	"ItsBagelBot/internal/domain/overlays/feed"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/internal/valkeytest"
	"ItsBagelBot/pkg/ratelimit"
	"ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/require"
)

func nextRankedFrame(t *testing.T, frames <-chan feed.RankedFrame) feed.RankedFrame {
	t.Helper()
	select {
	case frame := <-frames:
		return frame
	case <-time.After(8 * time.Second):
		t.Fatal("missing ranked frame")
		return feed.RankedFrame{}
	}
}

func rankedServer(t *testing.T, profiles, history *atomic.Int32) string {
	t.Helper()
	return providertest.Upstream(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/users/feinberg/matches":
			history.Add(1)
			_, _ = w.Write([]byte(`{"data":[{"date":4102444800,"players":[{"nickname":"Feinberg","uuid":"u1"},{"uuid":"u2"}],"result":{"uuid":"u1","time":754000},"changes":[{"uuid":"u1","change":17}]}]}`))
		case "/users/feinberg":
			n := int(profiles.Add(1)) - 1
			_, _ = w.Write([]byte(userBody(1650+17*n, 40+n, 20, 61+n)))
		default:
			t.Errorf("unexpected upstream path %v", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
}

func TestRankedWatch(t *testing.T) {
	client := valkeytest.Real(t)
	store := core.NewValkeyStore(client)
	var profiles, history atomic.Int32
	url := rankedServer(t, &profiles, &history)
	d := providertest.Deps(store)
	d.Limiter = ratelimit.New(client)
	p := mcsr.New(mcsr.Config{BaseURL: url}, d).(*mcsr.Ranked)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	req := gossiprpc.Request{ChannelID: "77", Account: "feinberg"}
	frames := make(chan feed.RankedFrame, 16)
	send := func(_ context.Context, id string, f feed.RankedFrame) error {
		if id != req.ChannelID {
			t.Errorf("unexpected channel %s", id)
		}
		frames <- f
		return nil
	}
	first := p.BindWatch(client, send)
	second := mcsr.New(mcsr.Config{BaseURL: url}, d).(*mcsr.Ranked).BindWatch(client, send)
	notice := func(w *mcsr.Watch, page string, state overlaysrpc.PresenceState) {
		t.Helper()
		require.NoError(t, w.Presence(ctx, 77, overlaysrpc.Presence{Template: "mcsr", Session: page, State: state}))
	}
	_ = providertest.Call[gossiprpc.McsrSessionReply](t, p, "session", req)
	index := valkey.DueIndex{Key: "mcsrwatch:due"}
	_, delay, err := index.Lapsed(ctx, client, 1)
	require.NoError(t, err)
	require.Negative(t, delay)
	notice(first, "a", overlaysrpc.PresenceOpen)
	require.False(t, nextRankedFrame(t, frames).Active)
	start := providertest.Call[gossiprpc.McsrSnapshotReply](t, p, "session_start", req)
	require.Empty(t, start.Error)
	require.Equal(t, start.Elo, nextRankedFrame(t, frames).Elo)
	notice(first, "a", overlaysrpc.PresenceClosed)
	_, delay, err = index.Lapsed(ctx, client, 1)
	require.NoError(t, err)
	require.Greater(t, delay, 55*time.Second)
	_, err = index.Renew(ctx, client, valkey.DueEntry{Member: req.ChannelID})
	require.NoError(t, err)
	require.NoError(t, d.Cache.DelJSON(ctx, core.Key("mcsr", "user", "feinberg")))
	go first.Run(ctx)
	go second.Run(ctx)
	f := nextRankedFrame(t, frames)
	require.Equal(t, 17, f.EloChange)
	require.Equal(t, int64(754000), f.Best)
	require.Len(t, f.Recent, 1)
	user := providertest.Call[gossiprpc.McsrUserReply](t, p, "user", req)
	for _, state := range []overlaysrpc.PresenceState{overlaysrpc.PresenceOpen, overlaysrpc.PresenceAlive} {
		notice(second, "b", state)
		require.Equal(t, user.Elo, nextRankedFrame(t, frames).Elo)
	}
	notice(second, "b", overlaysrpc.PresenceClosed)
	_, delay, err = index.Lapsed(ctx, client, 1)
	require.NoError(t, err)
	require.Positive(t, delay)
	require.EqualValues(t, 3, profiles.Load())
	require.EqualValues(t, 1, history.Load())

	_ = providertest.Call[gossiprpc.McsrSnapshotReply](t, p, "session_end", req)
	require.False(t, nextRankedFrame(t, frames).Active)
	notice(second, "b", overlaysrpc.PresenceAlive)
	_, delay, err = index.Lapsed(ctx, client, 1)
	require.NoError(t, err)
	require.Negative(t, delay)
}

func backoffServer(t *testing.T, hits *atomic.Int32, entered, release chan struct{}) string {
	t.Helper()
	return providertest.Upstream(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch hits.Add(1) {
		case 1:
			w.Header().Set("Retry-After", "120")
			w.WriteHeader(http.StatusTooManyRequests)
		case 2:
			close(entered)
			select {
			case <-release:
			case <-r.Context().Done():
				return
			case <-t.Context().Done():
				return
			}
			_, _ = w.Write([]byte(userBody(1650, 40, 20, 61)))
		default:
			t.Errorf("unexpected additional poll")
		}
	}))
}

func TestRankedWatchBackoffAndStreamEnd(t *testing.T) {
	client := valkeytest.Real(t)
	store := providertest.NewMemStore()
	d := providertest.Deps(store)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var hits atomic.Int32
	entered := make(chan struct{})
	release := make(chan struct{})
	url := backoffServer(t, &hits, entered, release)
	p := mcsr.New(mcsr.Config{BaseURL: url, RateLimit: 3000}, d).(*mcsr.Ranked)
	var sends atomic.Int32
	watch := p.BindWatch(client, func(context.Context, string, feed.RankedFrame) error { sends.Add(1); return nil })
	index := valkey.DueIndex{Key: "mcsrwatch:due"}
	for _, id := range []string{"91", "92"} {
		require.NoError(t, d.Cache.SetJSON(ctx, core.Key("mcsr", "session", id), map[string]any{"stream": id, "account": "runner" + id, "elo": 1650, "played": 61}, time.Hour))
		_, err := (valkey.WatchedDue{DueIndex: index}).Track(ctx, client, valkey.PageLease{Channel: id, Session: "one", Lifetime: time.Minute})
		require.NoError(t, err)
	}
	done := make(chan struct{})
	go func() { defer close(done); watch.Run(ctx) }()
	const hold = "gossip:mcsr:overlay:hold"
	require.Eventually(t, func() bool { return store.Retention(hold) == 120*time.Second }, 7*time.Second, 10*time.Millisecond)
	require.Never(t, func() bool { return hits.Load() > 1 }, time.Second, 10*time.Millisecond)
	require.NoError(t, d.Cache.DelJSON(ctx, hold))
	select {
	case <-entered:
	case <-time.After(4 * time.Second):
		t.Fatal("polling failed to resume")
	}
	for _, id := range []string{"91", "92"} {
		req := gossiprpc.Request{ChannelID: id}
		require.Empty(t, providertest.Call[gossiprpc.McsrSnapshotReply](t, p, "session_end", req).Error)
	}
	close(release)
	require.Eventually(t, func() bool {
		return store.Retention(core.Key("mcsr", "user", "runner92")) > 0 || store.Retention(core.Key("mcsr", "user", "runner91")) > 0
	}, time.Second, 10*time.Millisecond)
	cancel()
	<-done
	require.EqualValues(t, 2, sends.Load(), "only the two offline frames should be published")
}

func cursorServer(t *testing.T, calls *atomic.Int32) string {
	t.Helper()
	return providertest.Upstream(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/users/runner/matches" || r.URL.Query().Get("excludedecay") != "true" {
			t.Errorf("unexpected query %v", r.URL)
		}
		switch r.URL.Query().Get("after") {
		case "100":
			_, _ = w.Write([]byte(`{"data":[
   {"id":102,"players":[{"uuid":"u2"},{"nickname":"runner","uuid":"u1"}],"result":{"uuid":"u1","time":630000},"changes":[{"uuid":"u1","eloRate":1490,"change":17}]},
   {"id":101,"players":[{"nickname":"runner","uuid":"u1"},{"uuid":"u2"}],"result":{"uuid":"u2"},"changes":[{"uuid":"u1","eloRate":1500,"change":-10}]},
   {"id":100}]}`))
		case "102":
			_, _ = w.Write([]byte(`{"data":[]}`))
		case "103":
			_, _ = w.Write([]byte(`{"data":[{"id":104,"players":[{"nickname":"runner","uuid":"u1"},{"uuid":"u2"}],"changes":[{"uuid":"u1","eloRate":1300,"change":15}]}]}`))
		default:
			t.Errorf("unexpected cursor %v", r.URL)
		}
	}))
}

func TestRankedWatchCursor(t *testing.T) {
	client := valkeytest.Real(t)
	store := core.NewValkeyStore(client)
	d := providertest.Deps(store)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var calls atomic.Int32
	upstream := cursorServer(t, &calls)
	p := mcsr.New(mcsr.Config{BaseURL: upstream, RateLimit: 300000}, d).(*mcsr.Ranked)
	frames := make(chan feed.RankedFrame, 8)
	w := p.BindWatch(client, func(_ context.Context, _ string, f feed.RankedFrame) error { frames <- f; return nil })
	go w.Run(ctx)
	for _, tc := range []struct {
		id           string
		cursor, want int
		idle         bool
	}{{"401", 100, 102, false}, {"402", 102, 102, true}, {"403", 103, 0, false}} {
		key := core.Key("mcsr", "frame", tc.id)
		require.NoError(t, d.Cache.SetJSON(ctx, core.Key("mcsr", "session", tc.id), map[string]any{"stream": tc.id, "account": "runner", "elo": 1500}, time.Hour))
		require.NoError(t, d.Cache.SetJSON(ctx, key, map[string]any{"elo": 1500, "active": true, "cursor": tc.cursor, "checked": time.Now().Unix(), "quiet_since": time.Now().Add(-time.Hour).Unix()}, time.Hour))
		index := valkey.DueIndex{Key: "mcsrwatch:due"}
		_, err := (valkey.WatchedDue{DueIndex: index}).Track(ctx, client, valkey.PageLease{Channel: tc.id, Session: "one", Lifetime: time.Minute})
		require.NoError(t, err)
		f := nextRankedFrame(t, frames)
		if tc.cursor == 100 {
			require.Equal(t, feed.RankedFrame{Active: true, Elo: 1507, EloChange: 7, Played: 2, Wins: 1, Loses: 1, Best: 630000, Recent: []feed.RankedResult{{Outcome: "loss", Change: -10}, {Outcome: "win", Change: 17}}}, f)
		} else {
			require.Equal(t, 1500, f.Elo)
		}
		var state struct {
			Cursor int `json:"cursor"`
		}
		_, err = d.Cache.GetJSON(ctx, key, &state)
		require.NoError(t, err)
		require.Equal(t, tc.want, state.Cursor)
		_, delay, err := index.Lapsed(ctx, client, 1)
		require.NoError(t, err)
		require.Equal(t, tc.idle, delay > 4*time.Minute)
		require.NoError(t, index.Remove(ctx, client, tc.id))
	}
	require.EqualValues(t, 3, calls.Load())
}

func TestRankedWatchBeforeStream(t *testing.T) {
	client := valkeytest.Real(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var requests atomic.Int32
	upstream := providertest.Upstream(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != "/users/linked-id" {
			t.Errorf("wrong account %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(userBody(1700, 40, 20, 60)))
	}))
	settings := projection.NewStore(client)
	require.NoError(t, settings.SetModule(ctx, 970045, projection.ModuleView{Name: "mcsr", IsEnabled: true, Configs: []byte(`{"account":"name","accountUuid":"linked-id"}`)}))
	p := mcsr.New(mcsr.Config{BaseURL: upstream, RateLimit: 3000}, providertest.Deps(core.NewValkeyStore(client))).(*mcsr.Ranked)
	frames := make(chan feed.RankedFrame, 12)
	watch := p.BindWatch(client, func(_ context.Context, _ string, f feed.RankedFrame) error { frames <- f; return nil })
	notice := func(page string, state overlaysrpc.PresenceState) {
		t.Helper()
		require.NoError(t, watch.Presence(ctx, 970045, overlaysrpc.Presence{Template: "mcsr", Session: page, State: state}))
	}
	notice("a", overlaysrpc.PresenceOpen)
	notice("b", overlaysrpc.PresenceOpen)
	go watch.Run(ctx)
	require.Eventually(t, func() bool {
		select {
		case f := <-frames:
			return f.Active && f.Elo == 1700
		default:
			return false
		}
	}, 7*time.Second, 10*time.Millisecond)
	index := valkey.DueIndex{Key: "mcsrwatch:due"}
	notice("a", overlaysrpc.PresenceClosed)
	_, delay, err := index.Lapsed(ctx, client, 1)
	require.NoError(t, err)
	require.Positive(t, delay)
	notice("b", overlaysrpc.PresenceClosed)
	notice("b", overlaysrpc.PresenceAlive)
	_, delay, err = index.Lapsed(ctx, client, 1)
	require.NoError(t, err)
	require.Negative(t, delay)
	require.EqualValues(t, 1, requests.Load())
}
