// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/engine/songwatch"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type playerScript struct {
	replies  []gossiprpc.SpotifyQueueReply
	requests []gossiprpc.Request
}

func (p *playerScript) Call(_ context.Context, route engine.GossipRoute, req gossiprpc.Request, out any) error {
	if route.Endpoint != "playerqueue" {
		return errors.New("unexpected route " + route.Endpoint)
	}
	p.requests = append(p.requests, req)
	*out.(*gossiprpc.SpotifyQueueReply) = p.replies[len(p.requests)-1]
	return nil
}

type liveFlag bool

func (l liveFlag) IsLive(context.Context, uint64) (bool, error) { return bool(l), nil }

type syncedSongs struct {
	engine.SongQueueStore
	synced []engine.PlayerQueueIDs
}

func (s *syncedSongs) SyncQueue(_ context.Context, _ uint64, ids engine.PlayerQueueIDs) (bool, error) {
	s.synced = append(s.synced, ids)
	return true, nil
}

type observed struct {
	obs songwatch.Observation
	err string
}

func observe(t *testing.T, live liveFlag, replies ...gossiprpc.SpotifyQueueReply) ([]observed, *playerScript, *syncedSongs) {
	t.Helper()
	player := &playerScript{replies: replies}
	songs := &syncedSongs{}
	observer := &engine.SpotifyQueueObserver{Gossip: player, Songs: songs, Live: live}
	looks := make([]observed, 0, max(len(replies), 1))
	for range max(len(replies), 1) {
		obs, err := observer.Observe(context.Background(), 7)
		look := observed{obs: obs}
		if err != nil {
			look.err = err.Error()
		}
		looks = append(looks, look)
	}
	return looks, player, songs
}

func TestSpotifyQueueObserverReadsThePlayer(t *testing.T) {
	playing := gossiprpc.SpotifyQueueReply{Current: &gossiprpc.SpotifyTrack{ID: "t1"}, UpNext: []gossiprpc.SpotifyTrack{{ID: "t2"}},
		Playing: true, ProgressMS: 176_000, DurationMS: 180_000}
	for _, tc := range []struct {
		name  string
		reply gossiprpc.SpotifyQueueReply
		want  observed
		syncs int
	}{
		{"times the end of the playing track", playing, observed{obs: songwatch.Observation{Remaining: 4 * time.Second}}, 1},
		{"a paused track has no end to time", gossiprpc.SpotifyQueueReply{Current: playing.Current, ProgressMS: 1, DurationMS: 180_000},
			observed{}, 1},
		{"waits out a Spotify hold", gossiprpc.SpotifyQueueReply{Error: "Spotify is rate limiting requests right now", RetryAfterMS: 54_000_000},
			observed{obs: songwatch.Observation{Hold: 15 * time.Hour}}, 0},
		{"reports a failed read", gossiprpc.SpotifyQueueReply{Error: "could not reach Spotify"}, observed{err: "could not reach Spotify"}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			looks, _, songs := observe(t, true, tc.reply)

			assert.Equal(t, []observed{tc.want}, looks)
			assert.Len(t, songs.synced, tc.syncs)
		})
	}
}

func TestSpotifyQueueObserverStopsWhenTheStreamEnds(t *testing.T) {
	looks, player, _ := observe(t, false)

	assert.Equal(t, []observed{{obs: songwatch.Observation{Stop: true}}}, looks)
	assert.Empty(t, player.requests, "an offline channel costs no Spotify call")
}

func TestSpotifyQueueObserverNamesTheTrackItLastSaw(t *testing.T) {
	first := gossiprpc.SpotifyQueueReply{Current: &gossiprpc.SpotifyTrack{ID: "t1"}, UpNext: []gossiprpc.SpotifyTrack{{ID: "t2"}}}
	same := gossiprpc.SpotifyQueueReply{Current: &gossiprpc.SpotifyTrack{ID: "t1"}, Unchanged: true}

	_, player, songs := observe(t, true, first, same)

	require.Len(t, player.requests, 2)
	assert.Equal(t, []string{"", "t1"}, []string{player.requests[0].TrackID, player.requests[1].TrackID})
	assert.Equal(t, []engine.PlayerQueueIDs{{CurrentID: "t1", UpcomingIDs: []string{"t2"}}}, songs.synced,
		"an unchanged player leaves the request list alone")
}
