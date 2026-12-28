// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/app/gossip/internal/provider"
	"ItsBagelBot/app/gossip/internal/providertest"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/internal/valkeytest"
	"ItsBagelBot/pkg/ratelimit"
	"ItsBagelBot/pkg/songqueue"

	"github.com/stretchr/testify/require"
)

type spotifyReplica struct {
	queue    provider.HandlerFunc
	next     provider.HandlerFunc
	observer *songqueue.SpotifyQueueObserver
}

func spotifyReplicas(t *testing.T, server http.Handler) [2]spotifyReplica {
	t.Helper()
	client := valkeytest.Spawn(t)
	mint, _ := newMintServer(t, "token")
	cfg := Config{BaseURL: providertest.Upstream(t, server), AccountsURL: providertest.Upstream(t, mint), RateLimit: 30}
	var replicas [2]spotifyReplica
	for i := range replicas {
		deps := providertest.Deps(core.NewValkeyStore(client))
		deps.Limiter = ratelimit.New(client)
		deps.SpotifyKeys = fakeKeys{key: "test"}
		deps.Songs = &songqueue.SpotifyQueueObserver{Valkey: client, Songs: songqueue.NewValkeySongQueueStore(client, time.Hour, nil)}
		p := New(cfg, deps)
		replicas[i] = spotifyReplica{providertest.Endpoint(t, p, "playerqueue"), providertest.Endpoint(t, p, "next"), deps.Songs}
	}
	return replicas
}

func (p spotifyReplica) read(ctx context.Context, id string) gossiprpc.SpotifyQueueReply {
	return p.queue(ctx, gossiprpc.Request{ChannelID: id}).(gossiprpc.SpotifyQueueReply)
}

func TestSpotifySharedBurstBudget(t *testing.T) {
	var log pathLog
	replicas := spotifyReplicas(t, log.wrap(providertest.Respond(200, `{"queue":[]}`)))
	ctx := t.Context()
	var wg sync.WaitGroup
	var allowed atomic.Int32
	for i := range 20 {
		wg.Go(func() {
			if replicas[i%2].read(ctx, "42").Error == "" {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	require.EqualValues(t, 15, allowed.Load())
	require.Len(t, log.seen(), 15)
	require.Empty(t, replicas[1].read(ctx, "43").Error)
	require.Len(t, log.seen(), 16)
}

func TestSpotifySharedCooldown(t *testing.T) {
	for _, tc := range []struct {
		header  string
		seconds int64
	}{{"1", 1}, {"", 30}, {"54000", 54000}} {
		t.Run(fmt.Sprint(tc.seconds), func(t *testing.T) {
			var hits atomic.Int32
			replicas := spotifyReplicas(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if hits.Add(1) == 1 {
					w.Header().Set("Retry-After", tc.header)
					w.WriteHeader(http.StatusTooManyRequests)
					return
				}
				providertest.Respond(200, `{"queue":[]}`)(w, r)
			}))
			ctx := t.Context()
			first := replicas[0].read(ctx, "42")
			require.NotEmpty(t, first.Error)
			require.Equal(t, tc.seconds*1000, first.RetryAfterMS)
			held := replicas[1].read(ctx, "42")
			require.InDelta(t, tc.seconds*1000, held.RetryAfterMS, 500)
			skip := replicas[1].next(ctx, gossiprpc.Request{ChannelID: "42"}).(gossiprpc.SpotifyPlayerReply)
			require.NotEmpty(t, skip.Error)
			require.EqualValues(t, 1, hits.Load())
			require.Empty(t, replicas[0].read(ctx, "43").Error)
			if tc.seconds == 1 {
				time.Sleep(1050 * time.Millisecond)
				require.Empty(t, replicas[1].read(ctx, "42").Error)
				require.EqualValues(t, 3, hits.Load())
			}
		})
	}
}

func TestSpotifyOverlappingCooldowns(t *testing.T) {
	var hits atomic.Int32
	started, finish := make(chan struct{}), make(chan struct{})
	release := sync.OnceFunc(func() { close(finish) })
	replicas := spotifyReplicas(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			close(started)
			<-finish
			w.Header().Set("Retry-After", "1")
		} else {
			w.Header().Set("Retry-After", "60")
		}
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer release()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan gossiprpc.SpotifyQueueReply, 1)
	go func() { done <- replicas[0].read(ctx, "42") }()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	require.EqualValues(t, 60000, replicas[1].read(ctx, "42").RetryAfterMS)
	release()
	require.NotEmpty(t, (<-done).Error)
	require.Greater(t, replicas[0].read(ctx, "42").RetryAfterMS, int64(55000))
	require.EqualValues(t, 2, hits.Load())
}

func TestSpotifySharedSkipAtBudget(t *testing.T) {
	upstream := &skipUpstream{}
	replicas := spotifyReplicas(t, upstream)
	ctx := t.Context()
	for _, used := range []int{10, 11, 13} {
		channel := fmt.Sprint(used)
		for i := range used {
			require.Empty(t, replicas[i%2].read(ctx, channel).Error)
		}
		before := upstream.writes.Load()
		reply := replicas[1].next(ctx, gossiprpc.Request{ChannelID: channel}).(gossiprpc.SpotifyPlayerReply)
		if used == 10 {
			require.Empty(t, reply.Error)
			require.Equal(t, before+1, upstream.writes.Load())
			continue
		}
		require.Equal(t, gossiprpc.SpotifyCodeThrottled, reply.Code)
		require.Positive(t, reply.RetryAfterMS)
		require.Equal(t, before, upstream.writes.Load())
	}
}

func TestSpotifySharedDashboardReserve(t *testing.T) {
	upstream := &skipUpstream{}
	replicas := spotifyReplicas(t, upstream)
	ctx := t.Context()
	req := gossiprpc.Request{ChannelID: "42", Progress: true}
	for i := range 5 {
		reply := replicas[i%2].queue(ctx, req).(gossiprpc.SpotifyQueueReply)
		require.Positive(t, reply.DurationMS)
	}
	blocked := replicas[1].queue(ctx, req).(gossiprpc.SpotifyQueueReply)
	require.Positive(t, blocked.RetryAfterMS)
	req.TrackID = "playlist"
	overlay, err := replicas[0].observer.Gossip.ReadQueue(ctx, req)
	require.NoError(t, err)
	require.Positive(t, overlay.RetryAfterMS)
	skip := replicas[1].next(ctx, gossiprpc.Request{ChannelID: "42"}).(gossiprpc.SpotifyPlayerReply)
	require.Empty(t, skip.Error)
	require.EqualValues(t, 1, upstream.writes.Load())
}

func TestSpotifySharedProgressHold(t *testing.T) {
	upstream := &skipUpstream{}
	replicas := spotifyReplicas(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == nowPlayingPath {
			w.Header().Set("Retry-After", "90")
			w.WriteHeader(429)
			return
		}
		upstream.ServeHTTP(w, r)
	}))
	req := gossiprpc.Request{ChannelID: "42", Progress: true}
	reply := replicas[0].queue(t.Context(), req).(gossiprpc.SpotifyQueueReply)
	require.NotNil(t, reply.Current)
	require.EqualValues(t, 90000, reply.RetryAfterMS)
	held := replicas[1].read(t.Context(), "42")
	require.Greater(t, held.RetryAfterMS, int64(85000))
	require.EqualValues(t, 1, upstream.reads.Load())
}

func TestSpotifySharedAdmissionKeepsViewerLimits(t *testing.T) {
	upstream := &skipUpstream{}
	replicas := spotifyReplicas(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == queuePath {
			time.Sleep(100 * time.Millisecond)
		}
		upstream.ServeHTTP(w, r)
	}))
	ctx := t.Context()
	observer := replicas[0].observer
	var wg sync.WaitGroup
	var results [3]songqueue.Result
	for i, user := range []string{"a", "b", "a"} {
		wg.Go(func() {
			id := fmt.Sprint(i)
			results[i] = observer.Handle(ctx, songqueue.Command{Channel: 42, Action: "add", Entry: songqueue.SongEntry{RequestID: id, TrackID: id, RequesterID: user}, Limits: songqueue.SongQueueLimits{PerRequester: 1}})
		})
	}
	wg.Wait()
	var outcomes []string
	for _, r := range results {
		require.Empty(t, r.Error)
		outcomes = append(outcomes, r.Failure)
	}
	require.ElementsMatch(t, []string{"", "", "quota"}, outcomes)
	require.EqualValues(t, 1, upstream.reads.Load())
	snapshot, err := observer.Songs.Snapshot(ctx, 42, 10)
	require.NoError(t, err)
	require.Len(t, snapshot.UpNext, 2)
}

func TestSpotifySongRequestUsesReservedCalls(t *testing.T) {
	upstream := &skipUpstream{}
	replicas := spotifyReplicas(t, upstream)
	ctx := t.Context()
	for i := range 13 {
		require.Empty(t, replicas[i%2].read(ctx, "42").Error)
	}
	overlay := replicas[0].queue(ctx, gossiprpc.Request{ChannelID: "42", Progress: true}).(gossiprpc.SpotifyQueueReply)
	require.Positive(t, overlay.RetryAfterMS)
	added := replicas[1].observer.Handle(ctx, songqueue.Command{Channel: 42, Action: "add", Entry: songqueue.SongEntry{RequestID: "one", TrackID: "one"}})
	require.Equal(t, songqueue.Result{Position: 1}, added)
	require.EqualValues(t, 14, upstream.reads.Load())
}

func TestSpotifySharedPartialRefill(t *testing.T) {
	upstream := &skipUpstream{}
	replicas := spotifyReplicas(t, upstream)
	ctx := t.Context()
	for i := range 9 {
		require.Empty(t, replicas[i%2].read(ctx, "42").Error)
	}
	req := gossiprpc.Request{ChannelID: "42", Progress: true}
	for i := range 2 {
		reply := replicas[i].queue(ctx, req).(gossiprpc.SpotifyQueueReply)
		require.Positive(t, reply.RetryAfterMS)
	}
	require.EqualValues(t, 9, upstream.reads.Load())
}

func TestSpotifyWriteRefusalsSurviveSuccessfulReads(t *testing.T) {
	var posts atomic.Int32
	replicas := spotifyReplicas(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			posts.Add(1)
			w.WriteHeader(http.StatusForbidden)
			return
		}
		fmt.Fprint(w, `{"queue":[]}`)
	}))
	ctx := t.Context()
	req := gossiprpc.Request{ChannelID: "42", TrackID: "one"}
	for i := range denialStrikes {
		require.Empty(t, replicas[i%2].read(ctx, "42").Error)
		reply, err := replicas[i%2].observer.Gossip.Submit(ctx, req)
		require.NoError(t, err)
		require.Equal(t, gossiprpc.SpotifyCodeWriteRefused, reply.Code)
	}
	held, err := replicas[1].observer.Gossip.Submit(ctx, req)
	require.NoError(t, err)
	require.Positive(t, held.RetryAfterMS)
	require.EqualValues(t, denialStrikes, posts.Load())
	require.Empty(t, replicas[0].read(ctx, "99").Error)
}

func TestSpotifyConcurrentWriteStrikes(t *testing.T) {
	var arrived atomic.Int32
	release := make(chan struct{})
	replicas := spotifyReplicas(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if arrived.Add(1) == denialStrikes {
			close(release)
		}
		select {
		case <-release:
		case <-r.Context().Done():
			return
		}
		w.WriteHeader(http.StatusForbidden)
	}))
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	for i := range denialStrikes {
		wg.Go(func() {
			_, _ = replicas[i%2].observer.Gossip.Submit(ctx, gossiprpc.Request{ChannelID: "42", TrackID: "request"})
		})
	}
	wg.Wait()
	require.NoError(t, ctx.Err())
	require.Positive(t, replicas[0].read(ctx, "42").RetryAfterMS)
	require.EqualValues(t, denialStrikes, arrived.Load())
}
