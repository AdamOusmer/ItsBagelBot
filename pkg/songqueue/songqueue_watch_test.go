// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/overlays/feed"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"ItsBagelBot/internal/valkeytest"
	"ItsBagelBot/pkg/songqueue"
	"ItsBagelBot/pkg/songqueue/songwatch"
	"ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type playerScript struct {
	replies  []gossiprpc.SpotifyQueueReply
	requests []gossiprpc.Request
}

func (p *playerScript) ReadQueue(_ context.Context, req gossiprpc.Request) (gossiprpc.SpotifyQueueReply, error) {
	p.requests = append(p.requests, req)
	return p.replies[len(p.requests)-1], nil
}

func (p *playerScript) Submit(context.Context, gossiprpc.Request) (gossiprpc.SpotifyPlayerReply, error) {
	return gossiprpc.SpotifyPlayerReply{}, errors.New("unexpected write")
}

type syncedSongs struct {
	*songqueue.ValkeySongQueueStore
	requests songqueue.SongQueueSnapshot
	synced   []songqueue.PlayerQueueIDs
}

func (s *syncedSongs) SyncQueue(_ context.Context, _ uint64, ids songqueue.PlayerQueueIDs, _ int) (songqueue.SongQueueSnapshot, error) {
	s.synced = append(s.synced, ids)
	return s.requests, nil
}

func (s *syncedSongs) Snapshot(context.Context, uint64, int) (songqueue.SongQueueSnapshot, error) {
	return s.requests, nil
}

type shownPages struct{ frames []feed.SongFrame }

func (p *shownPages) ShowSongs(_ context.Context, _ uint64, frame feed.SongFrame) error {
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

func observe(t *testing.T, requests songqueue.SongQueueSnapshot, replies ...gossiprpc.SpotifyQueueReply) observerRig {
	t.Helper()
	rig := observerRig{player: &playerScript{replies: replies}, songs: &syncedSongs{requests: requests}, pages: &shownPages{}}
	observer := &songqueue.SpotifyQueueObserver{
		Policy: (&requestSettings{enabled: true, chat: true}).policy, Gossip: rig.player, Songs: rig.songs, Pages: rig.pages,
		Valkey: valkeytest.Client(t), Now: func() time.Time { return observedAt },
	}
	channel := uint64(time.Now().UnixNano())
	for range replies {
		obs, err := observer.Observe(context.Background(), channel, true)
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
			rig := observe(t, songqueue.SongQueueSnapshot{}, tc.reply)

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
	requests := songqueue.SongQueueSnapshot{
		Current: &songqueue.SongEntry{TrackID: "t1", RequesterName: "pixelmonk"},
		Sent:    1, UpNext: []songqueue.SongEntry{{TrackID: "t3", RequesterName: "lunawave"}},
	}

	rig := observe(t, requests, reply)

	require.Len(t, rig.pages.frames, 1)
	assert.Equal(t, feed.SongFrame{RequestsEnabled: true,
		Current: &feed.SongCard{ID: "t1", Title: "Neon Tides", Artists: []string{"Halcyon Static"}, Image: "https://i.scdn.co/image/a",
			DurationMS: 222_000, Requester: "pixelmonk"},
		UpNext:     []feed.SongCard{{ID: "t2", Title: "Low Tide Radio"}, {ID: "t3", Title: "Gold Leaf Drift", Requester: "lunawave"}},
		ProgressMS: 58_000, Playing: true, At: observedAt.UnixMilli(),
	}, rig.pages.frames[0])
}

func TestSpotifyQueueObserverKeepsTheQueueWhileTheTrackPlays(t *testing.T) {
	first := gossiprpc.SpotifyQueueReply{Current: &gossiprpc.SpotifyTrack{ID: "t1"}, UpNext: []gossiprpc.SpotifyTrack{{ID: "t2"}}, Playing: true}
	same := gossiprpc.SpotifyQueueReply{Current: &gossiprpc.SpotifyTrack{ID: "t1"}, Unchanged: true, ProgressMS: 9_000}

	rig := observe(t, songqueue.SongQueueSnapshot{}, first, same)

	type looks struct {
		named  []string
		synced int
		shown  []feed.SongFrame
	}
	got := looks{synced: len(rig.songs.synced), shown: rig.pages.frames}
	for _, req := range rig.player.requests {
		got.named = append(got.named, req.TrackID)
	}
	card := feed.SongCard{ID: "t1"}
	queued := []feed.SongCard{{ID: "t2"}}
	assert.Equal(t, looks{
		named:  []string{"", "t1"},
		synced: 1,
		shown: []feed.SongFrame{
			{RequestsEnabled: true, Current: &card, UpNext: queued, Playing: true, At: observedAt.UnixMilli()},
			{RequestsEnabled: true, Current: &card, UpNext: queued, ProgressMS: 9_000, At: observedAt.UnixMilli()},
		},
	}, got, "an unchanged player keeps the shown queue and leaves the request list alone")
}

type requestSettings struct {
	offline       bool
	enabled, chat bool
}

func (s *requestSettings) policy(context.Context, uint64, bool) (songqueue.ChannelReply, error) {
	return songqueue.ChannelReply{ChatRequests: s.chat, Enabled: s.enabled, Live: !s.offline}, nil
}

func TestSpotifyQueueObserverPlaybackIndependentOfRequests(t *testing.T) {
	settings := &requestSettings{}
	pages := &shownPages{}
	player := &playerScript{replies: []gossiprpc.SpotifyQueueReply{
		{Current: &gossiprpc.SpotifyTrack{ID: "track"}, Playing: true},
		{Unchanged: true, Playing: true, ProgressMS: 1000},
		{Unchanged: true, Playing: true, ProgressMS: 2000},
	}}
	observer := songqueue.SpotifyQueueObserver{Policy: settings.policy, Gossip: player, Pages: pages, Valkey: valkeytest.Client(t), Now: time.Now}
	channel := uint64(time.Now().UnixNano())
	for i, setting := range []requestSettings{{}, {enabled: true, chat: true}, {enabled: true}} {
		*settings = setting
		_, err := observer.Observe(context.Background(), channel, true)
		require.NoError(t, err)
		frame := pages.frames[i]
		assert.Equal(t, "track", frame.Current.ID)
		assert.Equal(t, int64(i*1000), frame.ProgressMS)
		assert.Equal(t, i == 1, frame.RequestsEnabled)
	}
}

func TestRequestWatchWithoutOverlay(t *testing.T) {
	ctx := t.Context()
	client := valkeytest.Real(t)
	channel := uint64(time.Now().UnixNano())
	id := strconv.FormatUint(channel, 10)
	store := songqueue.NewValkeySongQueueStore(client, time.Hour, nil)
	track := gossiprpc.SpotifyTrack{ID: "request"}
	other := gossiprpc.SpotifyTrack{ID: "playlist"}
	player := &playerScript{replies: []gossiprpc.SpotifyQueueReply{
		{Current: &other, UpNext: []gossiprpc.SpotifyTrack{track}, Playing: true, DurationMS: 180000, ProgressMS: 10000},
		{RetryAfterMS: 90000, Error: "hold"},
		{Error: "unavailable"},
		{Current: &track, Playing: true, DurationMS: 60000},
		{Current: &other},
	}}
	observer := songqueue.SpotifyQueueObserver{Songs: store, Gossip: player, Valkey: client}
	_, err := store.Add(ctx, channel, songqueue.SongEntry{TrackID: track.ID, RequestID: "one"}, songqueue.SongQueueLimits{})
	require.NoError(t, err)
	doc := valkey.SongQueueDocument(id)
	doc.TTL = time.Hour
	err = doc.Update(ctx, client, func(raw string) (string, error) { return `{"up":[{"tid":"request","request_id":"one"}]}`, nil })
	require.NoError(t, err)
	for _, step := range []struct {
		name    string
		want    songwatch.Observation
		failure bool
		current bool
		waiting int
	}{
		{"waiting", songwatch.Observation{Remaining: 170 * time.Second, HandoffIn: 10 * time.Second}, false, false, 1},
		{"rate limited", songwatch.Observation{Hold: 90 * time.Second}, false, false, 1},
		{"failed", songwatch.Observation{}, true, false, 1},
		{"playing", songwatch.Observation{Remaining: time.Minute}, false, true, 0},
		{"completed", songwatch.Observation{Drained: true}, false, false, 0},
		{"idle", songwatch.Observation{Drained: true}, false, false, 0},
	} {
		t.Run(step.name, func(t *testing.T) {
			obs, err := observer.Observe(ctx, channel, false)
			require.Equal(t, step.failure, err != nil)
			assert.Equal(t, step.want, obs)
			doc, err := valkey.ReadSongQueueDoc(ctx, client, id)
			require.NoError(t, err)
			assert.Equal(t, step.current, doc.Current != nil)
			assert.Len(t, doc.Up, step.waiting)
		})
	}
	raw, err := valkey.SongQueueDocument(id).Read(ctx, client)
	require.NoError(t, err)
	assert.Empty(t, raw)
	assert.Len(t, player.requests, 5)
	for i, req := range player.requests {
		want := gossiprpc.Request{ChannelID: id, Progress: true}
		if i > 0 && i < 4 {
			want.Pending = track.ID
		}
		assert.Equal(t, want, req)
	}
}

func TestLoneRequestIsCheckedEveryTenSeconds(t *testing.T) {
	sent := gossiprpc.SpotifyTrack{ID: "request"}
	other := gossiprpc.SpotifyTrack{ID: "playlist"}
	timed := gossiprpc.SpotifyQueueReply{Current: &other, UpNext: []gossiprpc.SpotifyTrack{sent}, Playing: true, DurationMS: 180000, ProgressMS: 10000}
	ending, paused := timed, timed
	ending.ProgressMS = 177000
	paused.Playing = false
	listed := gossiprpc.SpotifyQueueReply{Current: &other, UpNext: timed.UpNext}
	type look struct {
		pending   string
		remaining time.Duration
		next      time.Duration
	}
	for _, tc := range []struct {
		name    string
		overlay bool
		missing int64
		replies []gossiprpc.SpotifyQueueReply
		want    []look
	}{
		{"keeps the known end while the request is next", false, 0, []gossiprpc.SpotifyQueueReply{timed, listed, listed},
			[]look{{"", 170 * time.Second, 10 * time.Second}, {"request", 170 * time.Second, 10 * time.Second}, {"request", 170 * time.Second, 10 * time.Second}}},
		{"looks again right after the song ends", false, 0, []gossiprpc.SpotifyQueueReply{ending, ending},
			[]look{{"", 3 * time.Second, 4 * time.Second}, {"", 3 * time.Second, 4 * time.Second}}},
		{"rests while paused", false, 0, []gossiprpc.SpotifyQueueReply{paused, paused}, []look{{}, {}}},
		{"times every read for a missing request", false, 1, []gossiprpc.SpotifyQueueReply{timed, timed},
			[]look{{"", 170 * time.Second, 10 * time.Second}, {"", 170 * time.Second, 10 * time.Second}}},
		{"times every read for an overlay", true, 0, []gossiprpc.SpotifyQueueReply{timed, timed},
			[]look{{"", 170 * time.Second, 10 * time.Second}, {"", 170 * time.Second, 10 * time.Second}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			player := &playerScript{replies: tc.replies}
			requests := songqueue.SongQueueSnapshot{Sent: 1, UpNext: []songqueue.SongEntry{{TrackID: sent.ID, SentAt: time.Now().Add(-time.Minute).UnixMilli(), MissingAt: tc.missing}}}
			observer := songqueue.SpotifyQueueObserver{Policy: (&requestSettings{}).policy, Songs: &syncedSongs{requests: requests}, Gossip: player, Pages: &shownPages{}, Valkey: valkeytest.Client(t), Now: time.Now}
			channel := uint64(time.Now().UnixNano())
			got := make([]look, len(tc.replies))
			for i := range got {
				obs, err := observer.Observe(t.Context(), channel, tc.overlay)
				require.NoError(t, err)
				got[i] = look{player.requests[i].Pending, obs.Remaining.Round(time.Second), obs.HandoffIn.Round(time.Second)}
			}
			require.Equal(t, tc.want, got)
		})
	}
}
