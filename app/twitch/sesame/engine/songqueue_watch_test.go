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
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/internal/valkeytest"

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

type syncedSongs struct {
	engine.SongQueueStore
	requests engine.SongQueueSnapshot
	synced   []engine.PlayerQueueIDs
}

func (s *syncedSongs) SyncQueue(_ context.Context, _ uint64, ids engine.PlayerQueueIDs) (bool, error) {
	s.synced = append(s.synced, ids)
	return true, nil
}

func (s *syncedSongs) Snapshot(context.Context, uint64, int) (engine.SongQueueSnapshot, error) {
	return s.requests, nil
}

type shownPages struct{ frames []engine.SongFrame }

func (p *shownPages) ShowSongs(_ context.Context, _ uint64, frame engine.SongFrame) error {
	p.frames = append(p.frames, frame)
	return nil
}

type observed struct {
	obs songwatch.Observation
	err string
}

type observerRig struct {
	player *playerScript
	songs  *syncedSongs
	pages  *shownPages
	looks  []observed
}

var observedAt = time.UnixMilli(1_765_400_000_000)

func observe(t *testing.T, requests engine.SongQueueSnapshot, replies ...gossiprpc.SpotifyQueueReply) observerRig {
	t.Helper()
	rig := observerRig{player: &playerScript{replies: replies}, songs: &syncedSongs{requests: requests}, pages: &shownPages{}}
	observer := &engine.SpotifyQueueObserver{
		Proj: &requestSettings{view: projection.ModuleView{IsEnabled: true}}, Gossip: rig.player, Songs: rig.songs, Pages: rig.pages,
		Valkey: valkeytest.Client(t), Now: func() time.Time { return observedAt },
	}
	channel := uint64(time.Now().UnixNano())
	for range replies {
		obs, err := observer.Observe(context.Background(), channel)
		look := observed{obs: obs}
		if err != nil {
			look.err = err.Error()
		}
		rig.looks = append(rig.looks, look)
	}
	return rig
}

func TestSpotifyQueueObserverReadsThePlayer(t *testing.T) {
	playing := gossiprpc.SpotifyQueueReply{Current: &gossiprpc.SpotifyTrack{ID: "t1"}, UpNext: []gossiprpc.SpotifyTrack{{ID: "t2"}},
		Playing: true, ProgressMS: 176_000, DurationMS: 180_000}
	for _, tc := range []struct {
		name  string
		reply gossiprpc.SpotifyQueueReply
		want  observed
		shown int
	}{
		{"times the end of the playing track", playing, observed{obs: songwatch.Observation{Remaining: 4 * time.Second}}, 1},
		{"a paused track has no end to time", gossiprpc.SpotifyQueueReply{Current: playing.Current, ProgressMS: 1, DurationMS: 180_000},
			observed{}, 1},
		{"waits out a Spotify hold", gossiprpc.SpotifyQueueReply{Error: "Spotify is rate limiting requests right now", RetryAfterMS: 54_000_000},
			observed{obs: songwatch.Observation{Hold: 15 * time.Hour}}, 0},
		{"reports a failed read", gossiprpc.SpotifyQueueReply{Error: "could not reach Spotify"}, observed{err: "could not reach Spotify"}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rig := observe(t, engine.SongQueueSnapshot{}, tc.reply)

			assert.Equal(t, []observed{tc.want}, rig.looks)
			assert.Len(t, rig.pages.frames, tc.shown)
			assert.Len(t, rig.songs.synced, tc.shown)
		})
	}
}

func TestSpotifyQueueObserverShowsTheRequesters(t *testing.T) {
	reply := gossiprpc.SpotifyQueueReply{
		Current: &gossiprpc.SpotifyTrack{ID: "t1", Name: "Neon Tides", Artists: []string{"Halcyon Static"}, DurationMS: 222_000, ImageURL: "https://i.scdn.co/image/a"},
		UpNext:  []gossiprpc.SpotifyTrack{{ID: "t2", Name: "Low Tide Radio"}, {ID: "t3", Name: "Gold Leaf Drift"}},
		Playing: true, ProgressMS: 58_000, DurationMS: 222_000,
	}
	requests := engine.SongQueueSnapshot{
		Current: &engine.SongEntry{TrackID: "t1", RequesterName: "pixelmonk"},
		UpNext:  []engine.SongEntry{{TrackID: "t3", RequesterName: "lunawave"}},
	}

	rig := observe(t, requests, reply)

	require.Len(t, rig.pages.frames, 1)
	assert.Equal(t, engine.SongFrame{RequestsEnabled: true,
		Current: &engine.SongCard{ID: "t1", Title: "Neon Tides", Artists: []string{"Halcyon Static"}, Image: "https://i.scdn.co/image/a",
			DurationMS: 222_000, Requester: "pixelmonk"},
		UpNext:     []engine.SongCard{{ID: "t2", Title: "Low Tide Radio"}, {ID: "t3", Title: "Gold Leaf Drift", Requester: "lunawave"}},
		ProgressMS: 58_000, Playing: true, At: observedAt.UnixMilli(),
	}, rig.pages.frames[0])
}

func TestSpotifyQueueObserverKeepsTheQueueWhileTheTrackPlays(t *testing.T) {
	first := gossiprpc.SpotifyQueueReply{Current: &gossiprpc.SpotifyTrack{ID: "t1"}, UpNext: []gossiprpc.SpotifyTrack{{ID: "t2"}}, Playing: true}
	same := gossiprpc.SpotifyQueueReply{Current: &gossiprpc.SpotifyTrack{ID: "t1"}, Unchanged: true, ProgressMS: 9_000}

	rig := observe(t, engine.SongQueueSnapshot{}, first, same)

	type looks struct {
		named  []string
		synced int
		shown  []engine.SongFrame
	}
	got := looks{synced: len(rig.songs.synced), shown: rig.pages.frames}
	for _, req := range rig.player.requests {
		got.named = append(got.named, req.TrackID)
	}
	card := engine.SongCard{ID: "t1"}
	queued := []engine.SongCard{{ID: "t2"}}
	assert.Equal(t, looks{
		named:  []string{"", "t1"},
		synced: 1,
		shown: []engine.SongFrame{
			{RequestsEnabled: true, Current: &card, UpNext: queued, Playing: true, At: observedAt.UnixMilli()},
			{RequestsEnabled: true, Current: &card, UpNext: queued, ProgressMS: 9_000, At: observedAt.UnixMilli()},
		},
	}, got, "an unchanged player keeps the shown queue and leaves the request list alone")
}

type requestSettings struct {
	projection.Reader
	view projection.ModuleView
}

func (s *requestSettings) Module(context.Context, uint64, string) (projection.ModuleView, bool, error) {
	return s.view, true, nil
}

func TestSpotifyQueueObserverPlaybackIndependentOfRequests(t *testing.T) {
	settings := &requestSettings{}
	pages := &shownPages{}
	player := &playerScript{replies: []gossiprpc.SpotifyQueueReply{
		{Current: &gossiprpc.SpotifyTrack{ID: "track"}, Playing: true},
		{Unchanged: true, Playing: true, ProgressMS: 1000},
		{Unchanged: true, Playing: true, ProgressMS: 2000},
	}}
	observer := engine.SpotifyQueueObserver{Proj: settings, Gossip: player, Pages: pages, Valkey: valkeytest.Client(t), Now: time.Now}
	channel := uint64(time.Now().UnixNano())
	for i, view := range []projection.ModuleView{{}, {IsEnabled: true}, {IsEnabled: true, Configs: []byte(`{"sr":{"enabled":false}}`)}} {
		settings.view = view
		_, err := observer.Observe(context.Background(), channel)
		require.NoError(t, err)
		frame := pages.frames[i]
		assert.Equal(t, "track", frame.Current.ID)
		assert.Equal(t, int64(i*1000), frame.ProgressMS)
		assert.Equal(t, i == 1, frame.RequestsEnabled)
	}
}
