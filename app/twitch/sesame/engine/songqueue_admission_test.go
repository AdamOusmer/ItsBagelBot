// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFirstRequestAdmitsOnlyOneConcurrentWriter(t *testing.T) {
	store := NewValkeySongQueueStore(newHotPathTestClient(t), time.Minute, nil)
	channel := uint64(time.Now().UnixNano())
	limits := SongQueueLimits{RequireEmpty: true, MaxDepth: 1}
	results := make(chan error, 2)
	for _, id := range []string{"a", "b"} {
		go func() {
			_, err := store.Add(t.Context(), channel, SongEntry{TrackID: id}, limits)
			results <- err
		}()
	}
	require.ElementsMatch(t, []error{nil, ErrSongQueueNeedsSync}, []error{<-results, <-results})
	snap, err := store.Snapshot(t.Context(), channel, 2)
	require.NoError(t, err)
	require.Len(t, snap.UpNext, 1)
	synced, err := store.SyncQueue(t.Context(), channel, PlayerQueueIDs{CurrentID: snap.UpNext[0].TrackID}, 1)
	require.NoError(t, err)
	require.NotNil(t, synced.Current)
	require.Equal(t, snap.UpNext[0].TrackID, synced.Current.TrackID)
	_, err = store.Add(t.Context(), channel, SongEntry{TrackID: "c"}, limits)
	require.ErrorIs(t, err, ErrSongQueueNeedsSync)
}
