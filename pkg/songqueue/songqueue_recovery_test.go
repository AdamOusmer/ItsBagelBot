// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/songqueue"
	"ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/require"
	vk "github.com/valkey-io/valkey-go"
)

func TestSongHandoffClearDuringWrite(t *testing.T) {
	r := newHandoff(t)
	ctx := t.Context()
	r.player.failure = bus.RPCReplyError{Code: gossiprpc.SpotifyCodeThrottled, Message: "busy"}
	r.player.duringWrite = func() {
		snap, err := r.store.SyncQueue(ctx, r.channel, songqueue.PlayerQueueIDs{CurrentID: "one", ObservedAt: time.Now().UnixNano()}, 1)
		require.NoError(t, err)
		require.Nil(t, snap.Current)
		require.True(t, snap.UpNext[0].InFlight)
		require.NoError(t, r.store.Clear(ctx, r.channel))
	}
	_, err := r.observer.Observe(ctx, r.channel, false)
	require.Error(t, err)
	obs, err := r.observer.Observe(ctx, r.channel, false)
	require.NoError(t, err)
	require.True(t, obs.Drained)
	require.Equal(t, []string{"one"}, r.player.writes)
}

type skipWaitClient struct {
	vk.Client
	afterWrite func()
	drop       bool
	reads      int
	writes     int
}

func (c *skipWaitClient) Receive(ctx context.Context, cmd vk.Completed, fn func(vk.PubSubMessage)) error {
	if c.drop {
		fn = func(vk.PubSubMessage) {}
	}
	return c.Client.Receive(ctx, cmd, fn)
}

func (c *skipWaitClient) Do(ctx context.Context, cmd vk.Completed) vk.ValkeyResult {
	if cmd.Commands()[0] == "GET" {
		c.reads++
	}
	result := c.Client.Do(ctx, cmd)
	if changed, err := result.AsInt64(); err == nil && changed == 1 {
		c.writes++
		c.afterWrite()
	}
	return result
}

func TestSongHandoffSkip(t *testing.T) {
	for _, tc := range []struct {
		name    string
		failure error
	}{
		{"accepted", nil},
		{"uncertain", context.DeadlineExceeded},
		{"retry", bus.RPCReplyError{Code: gossiprpc.SpotifyCodeThrottled, Message: "busy"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newHandoff(t)
			ctx := t.Context()
			r.player.state.ProgressMS = 3000
			r.player.failure = tc.failure
			client := &skipWaitClient{Client: r.observer.Valkey}
			client.afterWrite = func() {
				_, _ = r.observer.Observe(ctx, r.channel, false)
			}
			_, err := valkey.PrepareSongSkip(ctx, client, strconv.FormatUint(r.channel, 10), "")
			require.Equal(t, tc.failure == nil, err == nil)
			require.Equal(t, [2]int{1, 2}, [2]int{client.writes, client.reads})
			require.Equal(t, []string{"one"}, r.player.writes)
		})
	}
}

func TestSongHandoffSkipRemoved(t *testing.T) {
	r := newHandoff(t)
	client := &skipWaitClient{Client: r.observer.Valkey}
	client.afterWrite = func() {
		count, err := r.remove([]string{"one"})
		require.NoError(t, err)
		require.Equal(t, 1, count)
	}
	_, err := valkey.PrepareSongSkip(t.Context(), client, strconv.FormatUint(r.channel, 10), "")
	require.ErrorContains(t, err, "playback changed")
	require.Equal(t, [2]int{1, 2}, [2]int{client.writes, client.reads})
	require.Empty(t, r.player.writes)
}

func TestSongHandoffSkipTimeout(t *testing.T) {
	r := newHandoff(t)
	ctx, cancel := context.WithTimeout(t.Context(), 250*time.Millisecond)
	defer cancel()
	client := &skipWaitClient{Client: r.observer.Valkey, drop: true}
	client.afterWrite = func() {
		_, err := r.observer.Observe(ctx, r.channel, false)
		require.NoError(t, err)
	}
	_, err := valkey.PrepareSongSkip(ctx, client, strconv.FormatUint(r.channel, 10), "")
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.Equal(t, 1, client.reads)
	require.Equal(t, []string{"one"}, r.player.writes)
}

func TestSongHandoffRedemption(t *testing.T) {
	for _, tc := range []struct {
		name    string
		failure error
		fulfill bool
	}{
		{"accepted", nil, true},
		{"scope", bus.RPCReplyError{Code: gossiprpc.SpotifyCodeScope, Message: "scope"}, false},
		{"premium", bus.RPCReplyError{Code: gossiprpc.SpotifyCodePremium, Message: "premium"}, false},
		{"denied", bus.RPCReplyError{Code: gossiprpc.SpotifyCodeWriteRefused, Message: "denied"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newHandoff(t)
			ctx := t.Context()
			require.NoError(t, r.store.Clear(ctx, r.channel))
			paid := songqueue.SongEntry{RequestID: "paid", TrackID: "paid", Reward: &songqueue.SongReward{RewardID: "rw", RedemptionID: "tx"}}
			_, err := r.store.Add(ctx, r.channel, paid, songqueue.SongQueueLimits{})
			require.NoError(t, err)
			var payments []valkey.SongSettlement
			r.observer.Resolve = func(_ context.Context, id uint64, payment valkey.SongSettlement) error {
				require.Equal(t, r.channel, id)
				payments = append(payments, payment)
				if len(payments) == 1 {
					return context.DeadlineExceeded
				}
				return nil
			}
			r.player.failure = tc.failure
			_, err = r.observer.Observe(ctx, r.channel, false)
			require.Equal(t, tc.failure != nil, err != nil)
			require.Empty(t, payments)
			_, err = r.observer.Observe(ctx, r.channel, false)
			require.ErrorIs(t, err, context.DeadlineExceeded)
			_, err = r.observer.Observe(ctx, r.channel, false)
			require.NoError(t, err)
			expected := valkey.SongSettlement{RewardID: "rw", RedemptionID: "tx", Fulfill: tc.fulfill}
			require.Equal(t, []valkey.SongSettlement{expected, expected}, payments)
			snap, err := r.store.Snapshot(ctx, r.channel, -1)
			require.NoError(t, err)
			require.Empty(t, snap.Settlements)
			require.Equal(t, []string{"paid"}, r.player.writes)
		})
	}
}

func TestSongHandoffStreamEnd(t *testing.T) {
	r := newHandoff(t)
	ctx := t.Context()
	require.NoError(t, r.store.Clear(ctx, r.channel))
	r.observer.Policy = (&requestSettings{offline: true, enabled: true, chat: true}).policy
	for _, song := range []songqueue.SongEntry{{TrackID: "first", RequestID: "a", OnlineOnly: true}, {TrackID: "second", RequestID: "b"}} {
		_, err := r.store.Add(ctx, r.channel, song, songqueue.SongQueueLimits{})
		require.NoError(t, err)
	}
	_, err := r.observer.Observe(ctx, r.channel, false)
	require.NoError(t, err)
	require.Equal(t, []string{"second"}, r.player.writes)
}

func TestSongHandoffRepeatStartsAtZero(t *testing.T) {
	r := newHandoff(t)
	ctx := t.Context()
	r.player.state.Current = &gossiprpc.SpotifyTrack{ID: "one"}
	r.player.state.DurationMS = 14000
	for _, progress := range []int64{0, 5000, 10000} {
		r.player.state.ProgressMS = progress
		_, err := r.observer.Observe(ctx, r.channel, false)
		require.NoError(t, err)
		snap, err := r.store.Snapshot(ctx, r.channel, -1)
		require.NoError(t, err)
		require.Nil(t, snap.Current)
	}
	r.player.state.ProgressMS = 1200
	_, err := r.observer.Observe(ctx, r.channel, false)
	require.NoError(t, err)
	snap, err := r.store.Snapshot(ctx, r.channel, -1)
	require.NoError(t, err)
	require.Equal(t, "one", snap.Current.TrackID)
	require.Equal(t, []string{"one", "two"}, r.player.writes)
}

func TestSongHandoffAfterPreload(t *testing.T) {
	for _, repeat := range []bool{false, true} {
		t.Run(map[bool]string{false: "desktop_skip_after_preload", true: "seek_back_during_repeat"}[repeat], func(t *testing.T) {
			r := newHandoff(t)
			ctx := t.Context()
			if repeat {
				r.player.state.Current.ID = "one"
			}
			_, err := r.observer.Observe(ctx, r.channel, false)
			require.NoError(t, err)
			d := valkey.SongQueueDocument(strconv.FormatUint(r.channel, 10))
			d.TTL = time.Hour
			err = d.Update(ctx, r.observer.Valkey, func(raw string) (string, error) {
				var q valkey.SongQueueDoc
				if err := codec.Unmarshal([]byte(raw), &q); err != nil {
					return "", err
				}
				q.Up[0].SentAt = time.Now().Add(-20 * time.Second).UnixMilli()
				q.Up[0].CompletedAt = time.Now().Add(-20 * time.Second).UnixNano()
				q.Waiting[0].EnqueuedAt = time.Now().Add(-20 * time.Second).UnixMilli()
				return codec.MarshalToString(q)
			})
			require.NoError(t, err)
			r.player.state.ProgressMS = 25000
			r.player.state.UpNext = []gossiprpc.SpotifyTrack{{ID: "one"}}
			obs, err := r.observer.Observe(ctx, r.channel, false)
			require.NoError(t, err)
			snap, err := r.store.Snapshot(ctx, r.channel, -1)
			require.NoError(t, err)
			if repeat {
				require.Nil(t, snap.Current, "backward seek must not promote a still-upcoming request")
			} else {
				require.True(t, obs.HandoffIn > 0 && obs.HandoffIn <= 10*time.Second, "second request can be stranded on desktop skip")
			}
		})
	}
}

func TestSongHandoffDisabledRefundsExpiredPayment(t *testing.T) {
	r := newHandoff(t)
	ctx := t.Context()
	r.observer.Policy = (&requestSettings{}).policy
	d := valkey.SongQueueDocument(strconv.FormatUint(r.channel, 10))
	d.TTL = time.Hour
	require.NoError(t, d.Update(ctx, r.observer.Valkey, func(string) (string, error) {
		return `{"up":[{"tid":"old","sent_at":1,"unverified":true,"reward":{"reward_id":"rw","redemption_id":"tx"}}]}`, nil
	}))
	var got []valkey.SongSettlement
	r.observer.Resolve = func(_ context.Context, _ uint64, payment valkey.SongSettlement) error {
		got = append(got, payment)
		return nil
	}
	for range 2 {
		_, err := r.observer.Observe(ctx, r.channel, false)
		require.NoError(t, err)
	}
	require.Equal(t, []valkey.SongSettlement{{RewardID: "rw", RedemptionID: "tx"}}, got)
	raw, err := d.Read(ctx, r.observer.Valkey)
	require.NoError(t, err)
	require.Empty(t, raw)
}
