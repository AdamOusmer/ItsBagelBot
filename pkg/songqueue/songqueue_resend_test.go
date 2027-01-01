// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue_test

import (
	"strconv"
	"testing"
	"time"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/songqueue"
	"ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/require"
)

func (r handoffRig) ageSubmission(t *testing.T, by time.Duration) {
	t.Helper()
	d := valkey.SongQueueDocument(strconv.FormatUint(r.channel, 10))
	d.TTL = time.Hour
	require.NoError(t, d.Update(t.Context(), r.observer.Valkey, func(raw string) (string, error) {
		var q valkey.SongQueueDoc
		if err := codec.UnmarshalFromString(raw, &q); err != nil {
			return "", err
		}
		q.Up[0].SentAt -= by.Milliseconds()
		q.Up[0].CompletedAt -= by.Nanoseconds()
		q.Up[0].MissingAt -= by.Milliseconds()
		return codec.MarshalToString(q)
	}))
}

func (r handoffRig) observe(t *testing.T) {
	t.Helper()
	_, err := r.observer.Observe(t.Context(), r.channel, false)
	require.NoError(t, err)
}

func TestAcceptedSongThatNeverArrivesIsSentTwiceAtMost(t *testing.T) {
	for _, window := range [][]gossiprpc.SpotifyTrack{nil, fullPlayerWindow()} {
		t.Run(strconv.Itoa(len(window)), func(t *testing.T) {
			r := newHandoff(t)
			r.player.state.UpNext = window
			r.observe(t)
			for range 2 {
				r.observe(t)
				r.ageSubmission(t, 16*time.Second)
				r.observe(t)
			}
			require.Equal(t, []string{"one", "one", "two"}, r.player.writes)
		})
	}
}

func TestMissingSongIsNotSentAgain(t *testing.T) {
	artists := []string{"Artist"}
	for _, tc := range []struct {
		name   string
		missed time.Duration
		listed bool
		player gossiprpc.SpotifyTrack
	}{
		{"was listed", time.Second, true, gossiprpc.SpotifyTrack{ID: "playlist"}},
		{"first checked late", 16 * time.Second, false, gossiprpc.SpotifyTrack{ID: "playlist"}},
		{"playing under another id", time.Second, false, gossiprpc.SpotifyTrack{ID: "other", Name: "SONG", Artists: artists}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			sent := now.Add(-40 * time.Second)
			r := storeSubmissions(t, valkey.SongQueueDoc{
				Up:      []songqueue.SongEntry{{TrackID: "lost", RequestID: "lost", Title: "Song", Artists: artists, SentAt: sent.UnixMilli(), MissingAt: sent.Add(tc.missed).UnixMilli(), Listed: tc.listed}},
				Waiting: []songqueue.SongEntry{{TrackID: "next", RequestID: "next", EnqueuedAt: now.UnixMilli()}},
			}, false)
			r.player.state = gossiprpc.SpotifyQueueReply{Current: &tc.player, UpNext: fullPlayerWindow(), Playing: true, DurationMS: 180000, ProgressMS: 170000}
			r.observe(t)
			require.Equal(t, []string{"next"}, r.player.writes)
		})
	}
}

func TestListedSongIsNotSentAgainAfterItVanishes(t *testing.T) {
	r := newHandoff(t)
	r.observe(t)
	r.player.state.UpNext = []gossiprpc.SpotifyTrack{{ID: "one"}}
	r.observe(t)
	r.player.state.UpNext = nil
	r.observe(t)
	r.ageSubmission(t, 16*time.Second)
	r.observe(t)
	require.Equal(t, []string{"one", "two"}, r.player.writes)
}

func TestClearedSongIsNotSentAgain(t *testing.T) {
	r := newHandoff(t)
	r.observe(t)
	r.observe(t)
	require.NoError(t, r.store.Clear(t.Context(), r.channel))
	r.ageSubmission(t, 16*time.Second)
	r.observe(t)
	require.Equal(t, []string{"one"}, r.player.writes)
	snap, err := r.store.Snapshot(t.Context(), r.channel, -1)
	require.NoError(t, err)
	require.Empty(t, snap.UpNext)
}
