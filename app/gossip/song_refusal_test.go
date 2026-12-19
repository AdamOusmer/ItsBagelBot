// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/app/gossip/internal/config"
	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/app/gossip/internal/providers/spotify"
	"ItsBagelBot/app/gossip/internal/providertest"
	"ItsBagelBot/internal/valkeytest"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/songqueue"
	"ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type refusalPlayer struct {
	status int
	posts  atomic.Int32
}

func (*refusalPlayer) Credentials(context.Context, string) (core.SpotifyCredentials, error) {
	return core.SpotifyCredentials{RefreshToken: "refresh", ClientID: "client", ClientSecret: "secret"}, nil
}

func (p *refusalPlayer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.URL.Path == "/api/token":
		fmt.Fprint(w, `{"access_token":"access","expires_in":3600,"token_type":"Bearer"}`)
	case r.Method == http.MethodPost && r.URL.Path == "/v1/me/player/queue":
		p.posts.Add(1)
		if p.status == http.StatusTooManyRequests {
			w.Header().Set("Retry-After", "60")
		}
		w.WriteHeader(p.status)
		fmt.Fprintf(w, `{"error":{"status":%d,"message":"refused"}}`, p.status)
	case r.URL.Path == "/v1/me/player/queue":
		fmt.Fprint(w, `{"currently_playing":{"id":"current","name":"Current","duration_ms":180000},"queue":[]}`)
	default:
		fmt.Fprint(w, `{"is_playing":true,"progress_ms":175000,"item":{"id":"current","name":"Current","duration_ms":180000}}`)
	}
}

type refusalRig struct {
	pages    *songPages
	jobs     jobsWiring
	client   songqueue.Client
	player   *refusalPlayer
	payments chan valkey.SongSettlement
}

func newRefusalRig(t *testing.T, status int) refusalRig {
	t.Helper()
	nc := bustest.NATS(t)
	c := valkeytest.Spawn(t)
	log := zap.NewNop()
	player := &refusalPlayer{status: status}
	url := providertest.Upstream(t, player)
	deps := providertest.Deps(core.NewValkeyStore(c))
	deps.SpotifyKeys = player
	jobs := jobsWiring{ctx: t.Context(), store: c, rpc: nc, cfg: &config.Config{SubjectPrefix: "rpc.gossip"}, log: log}
	pages := jobs.prepareSongs(&deps)
	spotify.New(spotify.Config{BaseURL: url, AccountsURL: url}, deps)
	jobs.deps = deps
	client := songqueue.Client{NC: nc, Subject: "rpc.gossip.spotify.requests"}
	w := bus.RPCWiring{NC: nc, Queue: "gossip", Log: log}
	require.NoError(t, bus.Serve(w, client.Subject, deps.Songs.Handle))
	payments := make(chan valkey.SongSettlement, 4)
	require.NoError(t, bus.Serve(w, songqueue.ChannelSubject, func(_ context.Context, r songqueue.ChannelRequest) songqueue.ChannelReply {
		if r.Payment != nil {
			payments <- *r.Payment
		}
		return songqueue.ChannelReply{Live: true, Enabled: true, ChatRequests: true}
	}))
	return refusalRig{pages, jobs, client, player, payments}
}

func TestSongProviderRefusals(t *testing.T) {
	for _, status := range []int{400, 401, 403, 404, 422, 429, 503} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			r := newRefusalRig(t, status)
			ctx := t.Context()
			entry := songqueue.SongEntry{TrackID: "requested", RequestID: "one", Reward: &songqueue.SongReward{RewardID: "rw", RedemptionID: "tx"}}
			pos, err := r.client.Add(ctx, 42, entry, songqueue.SongQueueLimits{})
			require.NoError(t, err)
			require.Equal(t, 1, pos)
			obs, err := r.jobs.deps.Songs.Observe(ctx, 42, false)
			require.Error(t, err)
			require.Equal(t, int32(1), r.player.posts.Load())
			q, err := valkey.ReadSongQueueDoc(ctx, r.jobs.store, "42")
			require.NoError(t, err)
			r.checkOutcome(t, q, obs.Hold)
		})
	}
}

func (r refusalRig) checkRefund(t *testing.T, q valkey.SongQueueDoc) {
	t.Helper()
	want := valkey.SongSettlement{RewardID: "rw", RedemptionID: "tx"}
	require.Empty(t, q.Upcoming())
	require.Equal(t, []valkey.SongSettlement{want}, q.Settlements)
	for range 2 {
		_, err := r.jobs.deps.Songs.Observe(t.Context(), 42, false)
		require.NoError(t, err)
	}
	require.Len(t, r.payments, 1)
	require.Equal(t, want, <-r.payments)
	require.Equal(t, int32(1), r.player.posts.Load())
	doc, err := valkey.ReadSongQueueDoc(t.Context(), r.jobs.store, "42")
	require.NoError(t, err)
	require.True(t, doc.Empty())
}

func (r refusalRig) checkOutcome(t *testing.T, q valkey.SongQueueDoc, hold time.Duration) {
	t.Helper()
	status := r.player.status
	switch status {
	case 404, 429:
		require.Len(t, q.Waiting, 1)
		require.Empty(t, q.Up)
		require.Empty(t, q.Settlements)
		if status == 429 {
			require.GreaterOrEqual(t, hold, 59*time.Second)
		}
	case 503:
		require.Len(t, q.Up, 1)
		require.True(t, q.Up[0].Unverified)
		require.Empty(t, q.Settlements)
	default:
		r.checkRefund(t, q)
	}
}

func TestSongWatchContinuesAfterRefusal(t *testing.T) {
	r := newRefusalRig(t, http.StatusForbidden)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	defer func() { cancel(); <-done }()
	go func() { defer close(done); r.pages.watch.Run(ctx) }()
	for _, id := range []string{"first", "second"} {
		entry := songqueue.SongEntry{TrackID: id, RequestID: id, Reward: &songqueue.SongReward{RewardID: "rw", RedemptionID: id}}
		_, err := r.client.Add(ctx, 42, entry, songqueue.SongQueueLimits{})
		require.NoError(t, err)
	}
	for _, id := range []string{"first", "second"} {
		select {
		case payment := <-r.payments:
			require.Equal(t, valkey.SongSettlement{RewardID: "rw", RedemptionID: id}, payment)
		case <-time.After(12 * time.Second):
			t.Fatalf("missing refund for %s", id)
		}
	}
	require.Equal(t, int32(2), r.player.posts.Load())
	require.Eventually(t, func() bool {
		doc, err := valkey.ReadSongQueueDoc(ctx, r.jobs.store, "42")
		return err == nil && doc.Empty()
	}, time.Second, 10*time.Millisecond)
}

func (r refusalRig) replica(t *testing.T) *songPages {
	t.Helper()
	deps := providertest.Deps(core.NewValkeyStore(r.jobs.store))
	deps.SpotifyKeys = r.player
	pages := r.jobs.prepareSongs(&deps)
	url := providertest.Upstream(t, r.player)
	spotify.New(spotify.Config{BaseURL: url, AccountsURL: url}, deps)
	wiring := bus.RPCWiring{NC: r.jobs.rpc, Queue: "gossip", Log: r.jobs.log}
	require.NoError(t, bus.Serve(wiring, r.client.Subject, deps.Songs.Handle))
	return pages
}

func TestReplicaRedeliveryHasOnePostAndRefund(t *testing.T) {
	r := newRefusalRig(t, http.StatusForbidden)
	second := r.replica(t)
	ctx, cancel := context.WithCancel(t.Context())
	var workers, callers sync.WaitGroup
	defer func() { cancel(); workers.Wait() }()
	entry := songqueue.SongEntry{TrackID: "same", RequestID: "one", Reward: &songqueue.SongReward{RewardID: "rw", RedemptionID: "tx"}}
	var errs [6]error
	for i := range errs {
		callers.Go(func() { _, errs[i] = r.client.Add(ctx, 42, entry, songqueue.SongQueueLimits{MaxDepth: 1}) })
	}
	callers.Wait()
	for _, err := range errs {
		require.NoError(t, err)
	}
	for _, pages := range []*songPages{r.pages, second} {
		workers.Go(func() { pages.watch.Run(ctx) })
	}
	select {
	case s := <-r.payments:
		require.Equal(t, valkey.SongSettlement{RewardID: "rw", RedemptionID: "tx"}, s)
	case <-time.After(8 * time.Second):
		t.Fatal("no refund")
	}
	require.Eventually(t, func() bool {
		doc, err := valkey.ReadSongQueueDoc(ctx, r.jobs.store, "42")
		return err == nil && doc.Empty()
	}, time.Second, 10*time.Millisecond)
	cancel()
	workers.Wait()
	require.Empty(t, r.payments)
	require.Equal(t, int32(1), r.player.posts.Load())
}

func TestSongUnverifiedReleaseAfterVisibleAbsence(t *testing.T) {
	r := newRefusalRig(t, http.StatusServiceUnavailable)
	ctx := t.Context()
	for _, id := range []string{"first", "second"} {
		_, err := r.client.Add(ctx, 42, songqueue.SongEntry{RequestID: id, TrackID: id, Reward: &songqueue.SongReward{RewardID: "rw", RedemptionID: id}}, songqueue.SongQueueLimits{})
		require.NoError(t, err)
	}
	o := r.jobs.deps.Songs
	_, err := o.Observe(ctx, 42, false)
	require.Error(t, err)
	_, err = o.Observe(ctx, 42, false)
	require.NoError(t, err)
	require.Equal(t, int32(1), r.player.posts.Load())
	ageSubmission(t, r)
	_, err = o.Observe(ctx, 42, false)
	require.Error(t, err)
	require.Equal(t, int32(2), r.player.posts.Load())
	_, err = o.Observe(ctx, 42, false)
	require.NoError(t, err)
	require.Len(t, r.payments, 1)
	require.Equal(t, valkey.SongSettlement{RewardID: "rw", RedemptionID: "first"}, <-r.payments)
	doc, err := valkey.ReadSongQueueDoc(ctx, r.jobs.store, "42")
	require.NoError(t, err)
	require.Len(t, doc.Up, 1)
	require.Equal(t, "second", doc.Up[0].RequestID)
}

func ageSubmission(t *testing.T, r refusalRig) {
	t.Helper()
	doc := valkey.SongQueueDocument("42")
	doc.TTL = time.Hour
	require.NoError(t, doc.Update(t.Context(), r.jobs.store, func(raw string) (string, error) {
		var q valkey.SongQueueDoc
		if err := codec.UnmarshalFromString(raw, &q); err != nil {
			return "", err
		}
		then := time.Now().Add(-31 * time.Second)
		q.Up[0].SentAt = then.UnixMilli()
		q.Up[0].CompletedAt = then.UnixNano()
		return codec.MarshalToString(q)
	}))
}

func TestActivePaidSongSurvivesLaterThrottle(t *testing.T) {
	r := newRefusalRig(t, http.StatusTooManyRequests)
	ctx := t.Context()
	entry := songqueue.SongEntry{TrackID: "one", RequestID: "tx", Reward: &songqueue.SongReward{RewardID: "rw", RedemptionID: "tx"}}
	_, err := r.client.Add(ctx, 42, entry, songqueue.SongQueueLimits{})
	require.NoError(t, err)
	_, err = r.jobs.deps.Songs.Observe(ctx, 42, false)
	require.Error(t, err)
	pos, err := r.client.Add(ctx, 42, entry, songqueue.SongQueueLimits{})
	require.NoError(t, err)
	require.Equal(t, 1, pos)
	doc, err := valkey.ReadSongQueueDoc(ctx, r.jobs.store, "42")
	require.NoError(t, err)
	require.Len(t, doc.Waiting, 1)
	require.Empty(t, doc.Settlements)
	require.Empty(t, r.payments)
}
