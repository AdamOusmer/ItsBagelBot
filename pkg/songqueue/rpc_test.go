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
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/songqueue"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestSongRequestRPC(t *testing.T) {
	r := newHandoff(t)
	ctx := t.Context()
	nc := bustest.NATS(t)
	c := songqueue.Client{NC: nc, Subject: "rpc.gossip.spotify.requests"}
	wiring := bus.RPCWiring{NC: nc, Queue: "gossip", Log: zap.NewNop(), Timeout: time.Second}
	require.NoError(t, bus.Serve(wiring, c.Subject, r.observer.Handle))
	require.NoError(t, c.Clear(ctx, r.channel))
	entry := songqueue.SongEntry{TrackID: "a", RequestID: "r", RequesterID: "7"}
	limits := songqueue.SongQueueLimits{PerRequester: 1}
	for range 2 {
		pos, err := c.Add(ctx, r.channel, entry, limits)
		require.NoError(t, err)
		require.Equal(t, 1, pos)
	}
	entry.RequestID = "r2"
	_, err := c.Add(ctx, r.channel, entry, limits)
	require.ErrorIs(t, err, songqueue.ErrSongQuotaReached)
	snap, err := c.Snapshot(ctx, r.channel, -1)
	require.NoError(t, err)
	require.Len(t, snap.UpNext, 1)
	require.Equal(t, 1, snap.UpNext[0].Position)
	require.Empty(t, r.player.writes)
	_, ok, err := c.RetractOwn(ctx, r.channel, "8")
	require.NoError(t, err)
	require.False(t, ok)
	removed, ok, err := c.RetractOwn(ctx, r.channel, "7")
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, "r", removed.RequestID)
	require.NoError(t, c.Wake(ctx, r.channel))
}

func TestSongRequestLimitsOverRPC(t *testing.T) {
	r := newHandoff(t)
	ctx := t.Context()
	nc := bustest.NATS(t)
	c := songqueue.Client{NC: nc, Subject: "rpc.gossip.spotify.requests"}
	wiring := bus.RPCWiring{NC: nc, Queue: "gossip", Log: zap.NewNop(), Timeout: time.Second}
	require.NoError(t, bus.Serve(wiring, c.Subject, r.observer.Handle))
	require.NoError(t, c.Clear(ctx, r.channel))
	_, err := c.Add(ctx, r.channel, songqueue.SongEntry{TrackID: "a", RequestID: "r", RequesterID: "7", Title: "Human", Artists: []string{"The Killers"}}, songqueue.SongQueueLimits{})
	require.NoError(t, err)
	for i, tc := range []struct {
		name         string
		track, title string
		artists      []string
		limits       songqueue.SongQueueLimits
		want         error
	}{
		{"same track", "a", "Human", []string{"The Killers"}, songqueue.SongQueueLimits{RefuseDuplicates: true}, songqueue.ErrSongDuplicate},
		{"another release", "b", "Human", []string{"The Killers"}, songqueue.SongQueueLimits{RefuseDuplicates: true}, songqueue.ErrSongDuplicate},
		{"same title by someone else", "c", "Human", []string{"Rag'n'Bone Man"}, songqueue.SongQueueLimits{RefuseDuplicates: true}, nil},
		{"featured artist at the cap", "d", "Tranquilize", []string{"Lou Reed", "The Killers"}, songqueue.SongQueueLimits{PerArtist: 1}, songqueue.ErrSongArtistLimit},
		{"artist under the cap", "e", "Tranquilize", []string{"The Killers"}, songqueue.SongQueueLimits{PerArtist: 2}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := songqueue.SongEntry{TrackID: tc.track, RequestID: "limit-" + strconv.Itoa(i), RequesterID: "8", Title: tc.title, Artists: tc.artists}
			_, err := c.Add(ctx, r.channel, entry, tc.limits)
			require.ErrorIs(t, err, tc.want)
		})
	}
}

func TestSongRequestLostAdmissionReply(t *testing.T) {
	for _, accepted := range []bool{true, false} {
		name := "late write"
		if accepted {
			name = "committed"
		}
		t.Run(name, func(t *testing.T) {
			r := newHandoff(t)
			ctx := t.Context()
			nc := bustest.NATS(t)
			c := songqueue.Client{NC: nc, Subject: "rpc.gossip.spotify.requests"}
			wiring := bus.RPCWiring{NC: nc, Queue: "gossip", Log: zap.NewNop()}
			require.NoError(t, bus.Serve(wiring, c.Subject, func(ctx context.Context, req songqueue.Command) songqueue.Result {
				if req.Action != "add" {
					return r.observer.Handle(ctx, req)
				}
				if accepted {
					r.observer.Handle(ctx, req)
				}
				return songqueue.Result{Error: "lost reply"}
			}))
			e := songqueue.SongEntry{TrackID: "late", RequestID: "test"}
			pos, err := c.Add(ctx, r.channel, e, songqueue.SongQueueLimits{})
			if !accepted {
				require.ErrorIs(t, err, songqueue.ErrAdmissionUnknown)
				return
			}
			require.NoError(t, err)
			require.Equal(t, 3, pos)
			require.NoError(t, r.store.Clear(ctx, r.channel))
			pos, err = r.store.Add(ctx, r.channel, e, songqueue.SongQueueLimits{})
			require.NoError(t, err)
			require.Equal(t, 1, pos)
		})
	}
}

func TestUnqueueContractIsolation(t *testing.T) {
	r := newHandoff(t)
	ctx := t.Context()
	nc := bustest.NATS(t)
	subject := "rpc.gossip." + gossiprpc.SpotifyUnqueue
	wiring := bus.RPCWiring{NC: nc, Queue: "gossip", Log: zap.NewNop()}
	require.NoError(t, bus.Serve(wiring, subject, r.store.Unqueue))
	id := strconv.FormatUint(r.channel, 10)
	for _, tc := range []struct {
		channel string
		ids     []string
		invalid bool
		removed int
	}{
		{"0" + id, []string{"one"}, true, 0},
		{id, nil, true, 0},
		{id, []string{"one", "one"}, true, 0},
		{strconv.FormatUint(r.channel+1, 10), []string{"one"}, false, 0},
		{id, []string{"one", "missing"}, false, 0},
		{id, []string{"one", "two"}, false, 2},
		{id, []string{"one", "two"}, false, 0},
	} {
		reply, err := bus.RequestJSON[gossiprpc.SpotifyUnqueueReply](ctx, nc, subject, gossiprpc.SpotifyUnqueueRequest{ChannelID: tc.channel, IDs: tc.ids})
		require.Equal(t, tc.invalid, err != nil)
		require.Equal(t, tc.removed, reply.Removed)
	}
}

func TestAdmissionOwnsDeliveryState(t *testing.T) {
	r := newHandoff(t)
	e := songqueue.SongEntry{RequestID: "new", TrackID: "track", InFlight: true, Unverified: true, SentAt: 1, SkipUntil: 10, Reward: &songqueue.SongReward{RedemptionID: "id", RewardID: "reward", Fulfill: true}}
	result := r.observer.Handle(t.Context(), songqueue.Command{Channel: r.channel, Action: "add", Entry: e})
	require.Equal(t, 3, result.Position)
	snap, err := r.store.Snapshot(t.Context(), r.channel, -1)
	require.NoError(t, err)
	require.Len(t, snap.UpNext, 3)
	actual := snap.UpNext[2]
	require.Equal(t, songqueue.SongEntry{TrackID: "track", RequestID: "new", Position: 3, EnqueuedAt: actual.EnqueuedAt, Reward: &songqueue.SongReward{RedemptionID: "id", RewardID: "reward"}}, actual)
	require.True(t, e.Reward.Fulfill)
	view := r.observer.Handle(t.Context(), songqueue.Command{Channel: r.channel, Action: "snapshot", Number: -1})
	require.Nil(t, view.Snapshot.UpNext[2].Reward)
	require.Empty(t, view.Snapshot.Settlements)
}

func TestPaidAdmissionFailureResolvesConcurrentCommit(t *testing.T) {
	r := newHandoff(t)
	ctx := t.Context()
	nc := bustest.NATS(t)
	c := songqueue.Client{NC: nc, Subject: "rpc.gossip.spotify.requests"}
	w := bus.RPCWiring{NC: nc, Queue: "gossip", Log: zap.NewNop()}
	require.NoError(t, bus.Serve(w, c.Subject, func(ctx context.Context, cmd songqueue.Command) songqueue.Result {
		if cmd.Action != "add" {
			return r.observer.Handle(ctx, cmd)
		}
		if cmd.Entry.RequestID == "redemption-won" {
			r.observer.Handle(ctx, cmd)
		}
		return songqueue.Result{Failure: "busy"}
	}))
	e := songqueue.SongEntry{RequestID: "redemption-won", TrackID: "paid", Reward: &songqueue.SongReward{RewardID: "r", RedemptionID: "won"}}
	pos, err := c.Add(ctx, r.channel, e, songqueue.SongQueueLimits{})
	require.NoError(t, err)
	require.Equal(t, 3, pos)
	e.RequestID = "redemption-late"
	e.Reward.RedemptionID = "late"
	_, err = c.Add(ctx, r.channel, e, songqueue.SongQueueLimits{})
	require.ErrorContains(t, err, "busy")
	_, err = r.store.Add(ctx, r.channel, e, songqueue.SongQueueLimits{})
	require.NoError(t, err)
}
