// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReconcileSongQueueRetiresSkippedRequestsAndRanksSurvivors(t *testing.T) {
	now := time.Now()
	doc := songQueueDoc{Up: []SongEntry{
		{TrackID: "a", EnqueuedAt: now.UnixMilli()},
		{TrackID: "b", EnqueuedAt: now.UnixMilli()},
		{TrackID: "c", EnqueuedAt: now.UnixMilli()},
	}}
	assert.True(t, reconcileSongQueue(&doc, PlayerQueueIDs{CurrentID: "external", UpcomingIDs: []string{"b", "c"}}, now))
	require.Len(t, doc.Up, 2)
	assert.Equal(t, "b", doc.Up[0].TrackID)
	assert.Equal(t, "c", doc.Up[1].TrackID)
}

func TestReconcileSongQueueRetiresLastSkippedRequestAfterGrace(t *testing.T) {
	now := time.Now()
	doc := songQueueDoc{Current: &SongEntry{TrackID: "played"}, Up: []SongEntry{{TrackID: "skipped", EnqueuedAt: now.Add(-time.Minute).UnixMilli()}}}
	assert.True(t, reconcileSongQueue(&doc, PlayerQueueIDs{CurrentID: "external"}, now))
	assert.Nil(t, doc.Current)
	assert.Empty(t, doc.Up)
}

func TestReconcileSongQueueKeepsFreshAndBeyondVisibleWindow(t *testing.T) {
	now := time.Now()
	doc := songQueueDoc{Up: []SongEntry{
		{TrackID: "fresh", EnqueuedAt: now.UnixMilli()},
		{TrackID: "old", EnqueuedAt: now.Add(-time.Minute).UnixMilli()},
	}}
	assert.True(t, reconcileSongQueue(&doc, PlayerQueueIDs{CurrentID: "external"}, now))
	require.Len(t, doc.Up, 1)
	assert.Equal(t, "fresh", doc.Up[0].TrackID)

	visible := make([]string, 20)
	for i := range visible {
		visible[i] = "other"
	}
	doc = songQueueDoc{Up: []SongEntry{{TrackID: "beyond", EnqueuedAt: now.Add(-time.Minute).UnixMilli()}}}
	player := PlayerQueueIDs{CurrentID: "external", UpcomingIDs: visible}
	found := PlayerQueueIDs{CurrentID: "external", UpcomingIDs: append(visible[:19:19], "beyond")}
	for _, step := range []struct {
		after  time.Duration
		player PlayerQueueIDs
		kept   int
	}{{0, player, 1}, {10 * time.Second, found, 1}, {20 * time.Second, player, 1}, {30 * time.Second, player, 1}, {36 * time.Second, player, 0}} {
		reconcileSongQueue(&doc, step.player, now.Add(step.after))
		require.Len(t, doc.Up, step.kept, step.after)
	}
}

func TestReconcileSongQueuePromotesActualCurrentAcrossMissedTracks(t *testing.T) {
	now := time.Now()
	doc := songQueueDoc{Current: &SongEntry{TrackID: "old"}, Up: []SongEntry{
		{TrackID: "skipped"}, {TrackID: "actual"}, {TrackID: "later"},
	}}
	assert.True(t, reconcileSongQueue(&doc, PlayerQueueIDs{CurrentID: "actual", UpcomingIDs: []string{"later"}}, now))
	require.NotNil(t, doc.Current)
	assert.Equal(t, "actual", doc.Current.TrackID)
	require.Len(t, doc.Up, 1)
	assert.Equal(t, "later", doc.Up[0].TrackID)
}

func TestReconcileSongQueueKeepsNewestDuplicate(t *testing.T) {
	now := time.Now()
	doc := songQueueDoc{Up: []SongEntry{
		{TrackID: "same", RequesterID: "first", EnqueuedAt: now.Add(-time.Minute).UnixMilli()},
		{TrackID: "same", RequesterID: "second", EnqueuedAt: now.Add(-time.Minute).UnixMilli()},
	}}
	assert.True(t, reconcileSongQueue(&doc, PlayerQueueIDs{CurrentID: "external", UpcomingIDs: []string{"same"}}, now))
	require.Len(t, doc.Up, 1)
	assert.Equal(t, "second", doc.Up[0].RequesterID)
}

func TestReconcileSongQueueIdlePlayerKeepsRequestsThatCouldStillBeWaiting(t *testing.T) {
	now := time.Now()
	song := int64(3 * 60 * 1000)
	doc := songQueueDoc{
		Current: &SongEntry{TrackID: "playing", DurationMS: song, EnqueuedAt: now.Add(-2 * time.Minute).UnixMilli()},
		Up: []SongEntry{
			{TrackID: "next", DurationMS: song, EnqueuedAt: now.Add(-2 * time.Minute).UnixMilli()},
			{TrackID: "later", DurationMS: song, EnqueuedAt: now.Add(-time.Minute).UnixMilli()},
		},
	}
	assert.False(t, reconcileSongQueue(&doc, PlayerQueueIDs{}, now))
	require.NotNil(t, doc.Current)
	assert.Len(t, doc.Up, 2)
}

func TestReconcileSongQueueIdlePlayerRetiresRequestsThatMustHavePlayed(t *testing.T) {
	now := time.Now()
	song := int64(3 * 60 * 1000)
	doc := songQueueDoc{
		Current: &SongEntry{TrackID: "old", DurationMS: song, EnqueuedAt: now.Add(-3 * time.Hour).UnixMilli()},
		Up: []SongEntry{
			{TrackID: "ghost", RequesterID: "a", DurationMS: song, EnqueuedAt: now.Add(-3 * time.Hour).UnixMilli()},
			{TrackID: "ghost2", RequesterID: "b", DurationMS: song, EnqueuedAt: now.Add(-2 * time.Hour).UnixMilli()},
			{TrackID: "recent", RequesterID: "c", DurationMS: song, EnqueuedAt: now.Add(-time.Minute).UnixMilli()},
		},
	}
	assert.True(t, reconcileSongQueue(&doc, PlayerQueueIDs{}, now))
	assert.Nil(t, doc.Current)
	require.Len(t, doc.Up, 1)
	assert.Equal(t, "recent", doc.Up[0].TrackID)
}

func TestReconcileSongQueueIdlePlayerKeepsEntriesWithoutEnqueueTime(t *testing.T) {
	doc := songQueueDoc{Up: []SongEntry{{TrackID: "legacy"}}}
	assert.False(t, reconcileSongQueue(&doc, PlayerQueueIDs{}, time.Now()))
	assert.Len(t, doc.Up, 1)
}

func TestSongQueueSubmittedRetention(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		name    string
		player  PlayerQueueIDs
		length  time.Duration
		unknown bool
		keep    bool
	}{
		{"full window, newly missing", PlayerQueueIDs{CurrentID: "other", UpcomingIDs: make([]string, 20)}, 6 * time.Minute, false, true},
		{"full window, upcoming", PlayerQueueIDs{CurrentID: "other", UpcomingIDs: append(make([]string, 19), "one")}, 3 * time.Minute, false, true},
		{"verified and idle", PlayerQueueIDs{}, 0, false, false},
		{"unknown and idle", PlayerQueueIDs{}, 0, true, true},
		{"stale response", PlayerQueueIDs{CurrentID: "one", ObservedAt: now.Add(-time.Hour).UnixNano()}, 0, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sent := now.Add(-10 * time.Minute)
			doc := songQueueDoc{Up: []SongEntry{{TrackID: "one", DurationMS: tc.length.Milliseconds(), SentAt: sent.UnixMilli(), CompletedAt: sent.UnixNano(), Unverified: tc.unknown}}}
			if tc.player.ObservedAt == 0 {
				tc.player.ObservedAt = now.UnixNano()
			}
			reconcileSongQueue(&doc, tc.player, now)
			require.Nil(t, doc.Current)
			require.Equal(t, tc.keep, len(doc.Up) > 0)
		})
	}
}

func TestUnverifiedNeedsFreshEvidence(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		name     string
		current  string
		upcoming []string
		age      time.Duration
		retain   bool
	}{
		{"full window", "other", make([]string, 20), 0, true},
		{"no player", "", nil, 0, true},
		{"delayed reply", "other", nil, 15 * time.Second, true},
		{"fresh absence", "other", nil, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := songQueueDoc{Up: []SongEntry{{TrackID: "pending", Unverified: true, SentAt: now.Add(-35 * time.Second).UnixMilli(), Reward: &SongReward{RedemptionID: "tx"}}}}
			reconcileSongQueue(&doc, PlayerQueueIDs{CurrentID: tc.current, UpcomingIDs: tc.upcoming, ObservedAt: now.Add(-tc.age).UnixNano()}, now)
			require.Equal(t, tc.retain, len(doc.Up) == 1)
			require.Equal(t, !tc.retain, len(doc.Settlements) == 1)
		})
	}
}
