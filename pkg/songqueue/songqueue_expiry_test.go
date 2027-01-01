// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/internal/valkeytest"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/songqueue"
	"ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/require"
)

func storeSubmissions(t *testing.T, doc valkey.SongQueueDoc, legacy bool) handoffRig {
	t.Helper()
	client := valkeytest.Spawn(t)
	id := uint64(time.Now().UnixNano())
	channel := strconv.FormatUint(id, 10)
	key := valkey.SongQueueDocument(channel)
	if legacy {
		key.Key = "songqueue:doc:" + channel
	}
	key.TTL = 48 * time.Hour
	err := key.Update(t.Context(), client, func(string) (string, error) {
		return codec.MarshalToString(doc)
	})
	require.NoError(t, err)
	store := songqueue.NewValkeySongQueueStore(client, key.TTL, nil)
	store.MigrateLegacy = true
	player := &handoffPlayer{}
	observer := songqueue.SpotifyQueueObserver{Songs: store, Gossip: player, Valkey: client, Policy: (&requestSettings{enabled: true}).policy}
	return handoffRig{channel: id, store: store, player: player, observer: observer}
}

func TestExpiredSubmissionFreesQuotaOnAdmission(t *testing.T) {
	stale := time.Now().Add(-61 * time.Minute).UnixMilli()
	for _, tc := range []struct {
		name   string
		legacy bool
		sent   int64
	}{
		{"migrated submission", true, 0},
		{"accepted submission", false, stale},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old := songqueue.SongEntry{RequesterID: "viewer", TrackID: "one", RequestID: "old", EnqueuedAt: stale, SentAt: tc.sent}
			r := storeSubmissions(t, valkey.SongQueueDoc{Up: []songqueue.SongEntry{old}}, tc.legacy)
			ctx := t.Context()
			limits := songqueue.SongQueueLimits{PerRequester: 1, MaxDepth: 1}
			_, err := r.store.Add(ctx, r.channel, old, limits)
			require.NoError(t, err)
			_, removed, err := r.store.RetractOwn(ctx, r.channel, "viewer")
			require.NoError(t, err)
			require.False(t, removed)

			next := songqueue.SongEntry{RequesterID: "viewer", TrackID: "two", RequestID: "next"}
			position, err := r.store.Add(ctx, r.channel, next, limits)
			require.NoError(t, err)
			require.Equal(t, 1, position)

			due := valkey.DueIndex{Key: valkey.SongWatchDue}
			members, _, err := due.Lapsed(ctx, r.observer.Valkey, 10)
			require.NoError(t, err)
			require.Contains(t, members, strconv.FormatUint(r.channel, 10))
			got, removed, err := r.store.RetractOwn(ctx, r.channel, "viewer")
			require.NoError(t, err)
			require.True(t, removed)
			require.Equal(t, "next", got.RequestID)
		})
	}
}

func fullPlayerWindow() []gossiprpc.SpotifyTrack {
	window := make([]gossiprpc.SpotifyTrack, 20)
	for i := range window {
		window[i].ID = strconv.Itoa(i)
	}
	return window
}

func TestNextRequestFollowsSongMissingFromFullWindow(t *testing.T) {
	for _, unverified := range []bool{false, true} {
		t.Run(strconv.FormatBool(unverified), func(t *testing.T) {
			now := time.Now()
			r := storeSubmissions(t, valkey.SongQueueDoc{
				Up:      []songqueue.SongEntry{{TrackID: "lost", RequestID: "lost", DurationMS: 170000, SentAt: now.Add(-40 * time.Second).UnixMilli(), MissingAt: now.Add(-16 * time.Second).UnixMilli(), Unverified: unverified}},
				Waiting: []songqueue.SongEntry{{TrackID: "next", RequestID: "next", EnqueuedAt: now.UnixMilli()}},
			}, false)
			r.player.state = gossiprpc.SpotifyQueueReply{
				Current: &gossiprpc.SpotifyTrack{ID: "playlist"}, UpNext: fullPlayerWindow(),
				Playing: true, DurationMS: 180000, ProgressMS: 170000,
			}
			_, err := r.observer.Observe(t.Context(), r.channel, false)
			require.NoError(t, err)
			require.Equal(t, []string{"next"}, r.player.writes)
		})
	}
}

func TestMissingSongIsCheckedAgainWithNothingWaiting(t *testing.T) {
	sent := time.Now().Add(-20 * time.Second).UnixMilli()
	r := storeSubmissions(t, valkey.SongQueueDoc{
		Up: []songqueue.SongEntry{{TrackID: "lost", RequestID: "lost", DurationMS: 170000, SentAt: sent}},
	}, false)
	r.player.state = gossiprpc.SpotifyQueueReply{
		Current: &gossiprpc.SpotifyTrack{ID: "playlist"}, UpNext: fullPlayerWindow(),
		Playing: true, DurationMS: 180000, ProgressMS: 5000,
	}
	timing, err := r.observer.Observe(t.Context(), r.channel, false)
	require.NoError(t, err)
	require.Equal(t, 10*time.Second, timing.HandoffIn)
}

func TestWatcherExpiresSubmissionsWithFullPlayerWindow(t *testing.T) {
	stale := time.Now().Add(-61 * time.Minute).UnixMilli()
	fresh := time.Now().Add(-59 * time.Minute).UnixMilli()
	r := storeSubmissions(t, valkey.SongQueueDoc{
		Current: &songqueue.SongEntry{TrackID: "playing", EnqueuedAt: stale},
		Up: []songqueue.SongEntry{
			{TrackID: "legacy", EnqueuedAt: stale},
			{TrackID: "keep", DurationMS: time.Hour.Milliseconds(), EnqueuedAt: stale, SentAt: fresh},
			{TrackID: "stale", SentAt: stale, Unverified: true, Reward: &songqueue.SongReward{RedemptionID: "refund"}},
		},
	}, false)
	r.player.state.Current = &gossiprpc.SpotifyTrack{ID: "playing"}
	r.player.state.UpNext = fullPlayerWindow()
	ctx := t.Context()
	_, err := r.observer.Observe(ctx, r.channel, false)
	require.NoError(t, err)
	snap, err := r.store.Snapshot(ctx, r.channel, -1)
	require.NoError(t, err)
	require.NotNil(t, snap.Current)
	require.Equal(t, "playing", snap.Current.TrackID)

	refunds := []valkey.SongSettlement{{RedemptionID: "refund"}}
	require.Equal(t, refunds, snap.Settlements)
	require.Len(t, snap.UpNext, 1)
	require.Equal(t, "keep", snap.UpNext[0].TrackID)
}

func TestSubmissionExpiryDuringPlayerOutage(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		name    string
		age     time.Duration
		drained bool
	}{
		{"in progress", time.Second, false},
		{"abandoned", time.Hour + time.Minute, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := songqueue.SongEntry{
				TrackID: "pending", RequestID: "request", InFlight: true, Unverified: true,
				EnqueuedAt: now.Add(-2 * time.Hour).UnixMilli(), SentAt: now.Add(-tc.age).UnixMilli(),
			}
			r := storeSubmissions(t, valkey.SongQueueDoc{Up: []songqueue.SongEntry{entry}}, false)
			r.player.state.RetryAfterMS = 60000
			obs, err := r.observer.Observe(t.Context(), r.channel, false)
			require.NoError(t, err)
			require.Equal(t, tc.drained, obs.Drained)
		})
	}
}

func TestSubmissionExpiryBeforePolicyLookup(t *testing.T) {
	stale := time.Now().Add(-2 * time.Hour).UnixMilli()
	r := storeSubmissions(t, valkey.SongQueueDoc{
		Up:      []songqueue.SongEntry{{TrackID: "stale", EnqueuedAt: stale}},
		Waiting: []songqueue.SongEntry{{TrackID: "waiting", OnlineOnly: true, EnqueuedAt: stale}},
	}, false)
	r.observer.Policy = func(context.Context, uint64, bool) (songqueue.ChannelReply, error) {
		return songqueue.ChannelReply{}, context.DeadlineExceeded
	}
	ctx := t.Context()
	_, err := r.observer.Observe(ctx, r.channel, false)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	snap, err := r.store.Snapshot(ctx, r.channel, -1)
	require.NoError(t, err)
	require.Len(t, snap.UpNext, 1)
	require.Equal(t, "waiting", snap.UpNext[0].TrackID)
}
