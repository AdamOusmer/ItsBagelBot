// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"

	"ItsBagelBot/app/gossip/internal/providertest"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"github.com/stretchr/testify/assert"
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
