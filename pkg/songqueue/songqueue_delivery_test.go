// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue_test

import (
	"context"
	"strconv"
	"sync"
	"testing"
	"time"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"ItsBagelBot/internal/valkeytest"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/songqueue"
	"ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/require"
)

type handoffPlayer struct {
	mu          sync.Mutex
	state       gossiprpc.SpotifyQueueReply
	failure     error
	duringWrite func()
	writes      []string
}

func (p *handoffPlayer) ReadQueue(context.Context, gossiprpc.Request) (gossiprpc.SpotifyQueueReply, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state, nil
}

func (p *handoffPlayer) Submit(_ context.Context, req gossiprpc.Request) (gossiprpc.SpotifyPlayerReply, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.writes = append(p.writes, req.TrackID)
	if p.duringWrite != nil {
		p.duringWrite()
	}
	return gossiprpc.SpotifyPlayerReply{}, p.failure
}

type handoffRig struct {
	channel  uint64
	store    *songqueue.ValkeySongQueueStore
	player   *handoffPlayer
	observer songqueue.SpotifyQueueObserver
	remove   func([]string) (int, error)
}

func newHandoff(t *testing.T) handoffRig {
	t.Helper()
	client := valkeytest.Spawn(t)
	channel := uint64(time.Now().UnixNano())
	store := songqueue.NewValkeySongQueueStore(client, time.Hour, nil)
	p := &handoffPlayer{state: gossiprpc.SpotifyQueueReply{Current: &gossiprpc.SpotifyTrack{ID: "playlist"}, Playing: true, DurationMS: 180000, ProgressMS: 170000}}
	o := songqueue.SpotifyQueueObserver{Policy: (&requestSettings{enabled: true, chat: true}).policy, Gossip: p, Songs: store, Valkey: client, Pages: &shownPages{}, Now: time.Now}
	id := strconv.FormatUint(channel, 10)
	for _, track := range []string{"one", "two"} {
		entry := songqueue.SongEntry{TrackID: track, RequestID: track, RequesterID: "viewer", RequesterName: "viewer"}
		_, err := store.Add(t.Context(), channel, entry, songqueue.SongQueueLimits{})
		require.NoError(t, err)
	}
	due, _, err := (valkey.DueIndex{Key: valkey.SongWatchDue}).Lapsed(t.Context(), client, 10)
	require.NoError(t, err)
	require.Contains(t, due, id)
	remove := func(ids []string) (int, error) {
		return valkey.RemoveSongRequests(t.Context(), client, id, valkey.SongQueueSelection{IDs: ids})
	}
	return handoffRig{channel, store, p, o, remove}
}

func TestSongHandoffWindow(t *testing.T) {
	for _, overlay := range []bool{true, false} {
		t.Run(strconv.FormatBool(overlay), func(t *testing.T) {
			r := newHandoff(t)
			ctx := t.Context()
			r.player.state.ProgressMS = 50000
			timing, err := r.observer.Observe(ctx, r.channel, overlay)
			require.NoError(t, err)
			require.InDelta(t, 10, timing.HandoffIn.Seconds(), 0.5)
			require.Empty(t, r.player.writes)
			count, err := r.remove([]string{"one"})
			require.NoError(t, err)
			require.Equal(t, 1, count)
			r.player.state.ProgressMS = 166000
			_, err = r.observer.Observe(ctx, r.channel, overlay)
			require.NoError(t, err)
			require.Equal(t, []string{"two"}, r.player.writes)
			count, err = r.remove([]string{"two"})
			require.NoError(t, err)
			require.Zero(t, count)
			r.player.state.Current = &gossiprpc.SpotifyTrack{ID: "two"}
			r.player.state.ProgressMS = 50
			_, err = r.observer.Observe(ctx, r.channel, overlay)
			require.NoError(t, err)
			snap, err := r.store.Snapshot(ctx, r.channel, 1)
			require.NoError(t, err)
			require.Equal(t, "two", snap.Current.TrackID)
			require.Empty(t, snap.UpNext)
		})
	}
}

func TestSongHandoffRetriesOnlyRefusals(t *testing.T) {
	for _, tc := range []struct {
		name    string
		failure error
		calls   int
	}{
		{"lost reply", context.DeadlineExceeded, 1},
		{"no device", bus.RPCReplyError{Code: gossiprpc.SpotifyCodeNoDevice, Message: "no device"}, 2},
		{"throttle", bus.RPCReplyError{Code: gossiprpc.SpotifyCodeThrottled, Message: "busy"}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newHandoff(t)
			ctx := t.Context()
			r.player.failure = tc.failure
			_, err := r.observer.Observe(ctx, r.channel, false)
			require.Error(t, err)
			r.player.failure = nil
			restarted := r.observer
			_, err = restarted.Observe(ctx, r.channel, false)
			require.NoError(t, err)
			require.Len(t, r.player.writes, tc.calls)
			r.player.state.UpNext = []gossiprpc.SpotifyTrack{{ID: "one"}}
			_, err = restarted.Observe(ctx, r.channel, false)
			require.NoError(t, err)
			snap, err := r.store.Snapshot(ctx, r.channel, -1)
			require.NoError(t, err)
			require.Len(t, snap.UpNext, 2)
			require.False(t, snap.UpNext[0].Unverified)
		})
	}
}

func TestSongHandoffConcurrentObservers(t *testing.T) {
	r := newHandoff(t)
	ctx := t.Context()
	group := sync.WaitGroup{}
	for range 8 {
		group.Go(func() {
			_, err := r.observer.Observe(ctx, r.channel, false)
			if err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	require.Equal(t, []string{"one"}, r.player.writes)
	require.NoError(t, r.store.Clear(ctx, r.channel))
	snap, err := r.store.Snapshot(ctx, r.channel, -1)
	require.NoError(t, err)
	require.Len(t, snap.UpNext, 1)
	require.Equal(t, "one", snap.UpNext[0].TrackID)
}

func TestSongHandoffPausedAndCanceled(t *testing.T) {
	r := newHandoff(t)
	ctx := t.Context()
	r.player.state.Playing = false
	_, err := r.observer.Observe(ctx, r.channel, false)
	require.NoError(t, err)
	require.Empty(t, r.player.writes)
	_, _, err = r.store.RetractOwn(ctx, r.channel, "viewer")
	require.NoError(t, err)
	_, _, err = r.store.RemoveAt(ctx, r.channel, 1)
	require.NoError(t, err)
	r.player.state.Playing = true
	obs, err := r.observer.Observe(ctx, r.channel, false)
	require.NoError(t, err)
	require.True(t, obs.Drained)
	require.Empty(t, r.player.writes)
}

func TestSongHandoffRepeat(t *testing.T) {
	r := newHandoff(t)
	ctx := t.Context()
	r.player.state.Current = &gossiprpc.SpotifyTrack{ID: "one"}
	_, err := r.observer.Observe(ctx, r.channel, true)
	require.NoError(t, err)
	count, err := r.remove([]string{"one", "two"})
	require.NoError(t, err)
	require.Zero(t, count)

	r.player.state.ProgressMS = 176000
	r.player.state.UpNext = []gossiprpc.SpotifyTrack{{ID: "one"}}
	_, err = r.observer.Observe(ctx, r.channel, true)
	require.NoError(t, err)
	snap, err := r.store.Snapshot(ctx, r.channel, -1)
	require.NoError(t, err)
	require.Nil(t, snap.Current)
	require.Len(t, snap.UpNext, 2)

	frames := r.observer.Pages.(*shownPages).frames
	require.Empty(t, frames[1].Current.Requester)
	require.Equal(t, "viewer", frames[1].UpNext[0].Requester)
	r.player.state.ProgressMS = 500
	r.player.state.UpNext = nil
	_, err = r.observer.Observe(ctx, r.channel, true)
	require.NoError(t, err)
	snap, err = r.store.Snapshot(ctx, r.channel, -1)
	require.NoError(t, err)
	require.Equal(t, "one", snap.Current.TrackID)
	require.Equal(t, "two", snap.UpNext[0].TrackID)
	require.Equal(t, []string{"one"}, r.player.writes)
}
