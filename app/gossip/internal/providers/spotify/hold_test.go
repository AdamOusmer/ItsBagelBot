// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"fmt"
	"io"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"ItsBagelBot/app/gossip/internal/providertest"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/songqueue"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

type pathLog struct {
	mu    sync.Mutex
	paths []string
}

func (l *pathLog) wrap(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l.mu.Lock()
		l.paths = append(l.paths, r.URL.Path)
		l.mu.Unlock()
		next(w, r)
	}
}

func (l *pathLog) seen() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.paths...)
}

func TestSpotifyLockoutHoldsEveryEndpointForTheChannel(t *testing.T) {
	var log pathLog
	p := newPlayerProvider(t, log.wrap(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "54000")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = io.WriteString(w, `{"error":{"status":429,"message":"Too many requests","reason":"QUOTA_EXCEEDED"}}`)
	}))

	first := providertest.Call[gossiprpc.SpotifyQueueReply](t, p, "playerqueue", gossiprpc.Request{ChannelID: "2"})
	nowPlaying := providertest.Call[gossiprpc.SpotifyNowPlayingReply](t, p, "nowplaying", gossiprpc.Request{ChannelID: "2"})
	skip := providertest.Call[gossiprpc.SpotifyPlayerReply](t, p, "next", gossiprpc.Request{ChannelID: "2"})
	held := providertest.Call[gossiprpc.SpotifyQueueReply](t, p, "playerqueue", gossiprpc.Request{ChannelID: "2"})

	assert.Equal(t, []string{"/v1/me/player/queue"}, log.seen(), "only the call that met the lockout reaches Spotify")
	assert.InDelta(t, (15 * time.Hour).Milliseconds(), first.RetryAfterMS, float64(time.Second.Milliseconds()))
	assert.InDelta(t, (15 * time.Hour).Milliseconds(), held.RetryAfterMS, float64(5*time.Second.Milliseconds()))
	for _, refusal := range []string{nowPlaying.Error, skip.Error} {
		assert.Contains(t, refusal, "rate limiting")
	}
}

func TestRefusedCallIsLoggedWithTheSong(t *testing.T) {
	observed, logs := observer.New(zap.InfoLevel)
	mint, _ := newMintServer(t, "tok-1")
	deps := providertest.Deps(providertest.NewMemStore())
	deps.SpotifyKeys, deps.Log = fakeKeys{key: "rt-1"}, zap.New(observed)
	p := New(Config{
		BaseURL:     providertest.Upstream(t, providertest.Respond(http.StatusForbidden, `{"error":{"status":403,"message":"Premium required"}}`)),
		AccountsURL: providertest.Upstream(t, mint),
	}, deps)

	providertest.Call[gossiprpc.SpotifySearchReply](t, p, "search", gossiprpc.Request{ChannelID: "2", Query: "The Killers - Human"})

	refused := logs.FilterMessage("spotify call refused").All()
	require.Len(t, refused, 1)
	fields := refused[0].ContextMap()
	assert.Equal(t, []any{int64(403), http.MethodGet, searchPath}, []any{fields["status"], fields["method"], fields["path"]})
	assert.Regexp(t, `(?i)killers.*human|human.*killers`, fields["query"])
	assert.Contains(t, fields["error"], "Premium required")
}

func TestRepeatedRefusalsHoldTheChannel(t *testing.T) {
	var log pathLog
	p := newPlayerProvider(t, log.wrap(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, "Check settings on developer.spotify.com/dashboard, the user may not be registered.")
	}))

	var replies []gossiprpc.SpotifyQueueReply
	for range denialStrikes + 2 {
		replies = append(replies, providertest.Call[gossiprpc.SpotifyQueueReply](t, p, "playerqueue", gossiprpc.Request{ChannelID: "2"}))
	}

	assert.Len(t, log.seen(), denialStrikes, "calls stop reaching Spotify once the strikes run out")
	assert.Zero(t, replies[denialStrikes-2].RetryAfterMS)
	for _, held := range replies[denialStrikes:] {
		assert.InDelta(t, denialHoldFirst.Milliseconds(), held.RetryAfterMS, float64(5*time.Second.Milliseconds()))
		assert.Equal(t, "Spotify playback not permitted right now", held.Error)
	}
}

func TestASuccessClearsRefusalStrikes(t *testing.T) {
	var log pathLog
	p := newPlayerProvider(t, log.wrap(func(w http.ResponseWriter, r *http.Request) {
		if len(log.seen())%denialStrikes == 0 {
			_, _ = io.WriteString(w, `{"queue":[]}`)
			return
		}
		w.WriteHeader(http.StatusForbidden)
	}))

	for range 2 * denialStrikes {
		providertest.Call[gossiprpc.SpotifyQueueReply](t, p, "playerqueue", gossiprpc.Request{ChannelID: "2"})
	}

	assert.Len(t, log.seen(), 2*denialStrikes)
}

func TestAReconnectDropsRefusalsAndKeepsTheRateLimit(t *testing.T) {
	refusedThenConnected := slices.Concat(
		slices.Repeat([]string{queuePath}, 2*denialStrikes-1),
		[]string{mePath},
		slices.Repeat([]string{queuePath}, 2*denialStrikes-2),
	)
	premium := providertest.Respond(http.StatusOK, `{"product":"premium"}`)
	for _, tc := range []struct {
		name      string
		player    http.HandlerFunc
		me        http.HandlerFunc
		wantPaths []string
	}{
		{"refusals end with a Premium account", providertest.Respond(http.StatusForbidden, ""), premium, refusedThenConnected},
		{"refusals end while the account check is down", providertest.Respond(http.StatusForbidden, ""), providertest.Respond(http.StatusServiceUnavailable, ""), refusedThenConnected},
		{"a rate limit outlives the old connection", providertest.Respond(http.StatusTooManyRequests, ""), premium, []string{queuePath}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var log pathLog
			api := log.wrap(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == mePath {
					tc.me(w, r)
					return
				}
				tc.player(w, r)
			})
			accounts := providertest.Respond(http.StatusOK, `{"access_token":"tok","expires_in":3600,"refresh_token":"rt-new"}`)
			deps := providertest.Deps(providertest.NewMemStore())
			deps.SpotifyKeys = fakeKeys{key: "rt-1"}
			deps.Songs = &songqueue.SpotifyQueueObserver{}
			p := New(Config{BaseURL: providertest.Upstream(t, api), AccountsURL: providertest.Upstream(t, accounts)}, deps)
			writeAndRead := func(rounds int) {
				for range rounds {
					_, _ = deps.Songs.Gossip.Submit(t.Context(), gossiprpc.Request{ChannelID: "2", TrackID: "one"})
					_, _ = deps.Songs.Gossip.ReadQueue(t.Context(), gossiprpc.Request{ChannelID: "2"})
				}
			}

			writeAndRead(denialStrikes)
			reply := providertest.Call[gossiprpc.SpotifyExchangeReply](t, p, "exchange", gossiprpc.Request{ChannelID: "2", Code: "code-abc", RedirectURI: "https://console.example/spotify/callback"})
			writeAndRead(denialStrikes - 1)

			assert.Equal(t, gossiprpc.SpotifyExchangeReply{RefreshToken: "rt-new"}, reply)
			assert.Equal(t, tc.wantPaths, log.seen())
		})
	}
}

func TestPlayerQueueSkipsTheQueueWhileTheKnownTrackPlays(t *testing.T) {
	for _, tc := range []struct {
		name      string
		playingID string
		wantPaths []string
		want      gossiprpc.SpotifyQueueReply
	}{
		{"the known track still plays", "current", []string{"/v1/me/player/currently-playing"}, gossiprpc.SpotifyQueueReply{
			Current:    &gossiprpc.SpotifyTrack{ID: "current", Name: "Playing", Artists: []string{}, DurationMS: 180000},
			ProgressMS: 42000, DurationMS: 180000, Playing: true, Unchanged: true,
		}},
		{"a new track plays", "next", []string{"/v1/me/player/currently-playing", "/v1/me/player/queue"}, gossiprpc.SpotifyQueueReply{
			Current:    &gossiprpc.SpotifyTrack{ID: "next", Name: "Next", Artists: []string{}, DurationMS: 200000},
			UpNext:     []gossiprpc.SpotifyTrack{{ID: "later", Name: "Later", Artists: []string{}}},
			ProgressMS: 42000, DurationMS: 200000, Playing: true,
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var log pathLog
			p := newPlayerProvider(t, log.wrap(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == nowPlayingPath {
					_, _ = fmt.Fprintf(w, `{"is_playing":true,"progress_ms":42000,"item":{"id":%q,"name":"Playing","duration_ms":180000}}`, tc.playingID)
					return
				}
				_, _ = io.WriteString(w, `{"currently_playing":{"id":"next","name":"Next","duration_ms":200000},"queue":[{"id":"later","name":"Later"}]}`)
			}))

			reply := providertest.Call[gossiprpc.SpotifyQueueReply](t, p, "playerqueue", gossiprpc.Request{ChannelID: "2", TrackID: "current"})

			assert.Equal(t, tc.wantPaths, log.seen())
			assert.Equal(t, tc.want, reply)
		})
	}
}
