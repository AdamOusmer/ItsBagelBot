// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"sync"
	"testing"
	"time"

	"ItsBagelBot/internal/valkeytest"

	"github.com/stretchr/testify/require"
)

func TestWatchedDueIsPacedAcrossWorkers(t *testing.T) {
	client := valkeytest.Real(t)
	ctx := t.Context()
	w := WatchedDue{DueIndex: DueIndex{Key: testUniqueKey(t)}, Interval: time.Minute, Spacing: time.Second}
	for _, channel := range []string{"1", "2"} {
		_, err := w.Track(ctx, client, PageLease{Channel: channel, Session: "one", Lifetime: time.Minute})
		require.NoError(t, err)
	}
	var wg sync.WaitGroup
	picked := make(chan string, 16)
	for range 16 {
		wg.Go(func() {
			id, delay, err := w.Take(ctx, client)
			if err != nil || delay <= 0 {
				t.Errorf("pace %s: %v", delay, err)
			}
			if id != "" {
				picked <- id
			}
		})
	}
	wg.Wait()
	require.Len(t, picked, 1)
}

func TestWatchedDueCannotReviveStoppedSession(t *testing.T) {
	client := valkeytest.Real(t)
	ctx := t.Context()
	w := WatchedDue{DueIndex: DueIndex{Key: testUniqueKey(t)}, Interval: time.Minute, Spacing: time.Millisecond}
	entry := DueEntry{Member: "7"}
	_, err := w.Track(ctx, client, PageLease{Channel: entry.Member, Session: "one", Lifetime: time.Minute})
	require.NoError(t, err)
	id, _, err := w.Take(ctx, client)
	require.NoError(t, err)
	require.Equal(t, entry.Member, id)
	due, delay, err := w.Lapsed(ctx, client, 1)
	require.NoError(t, err)
	require.Empty(t, due)
	require.Positive(t, delay)
	require.NoError(t, w.Wake(ctx, client, WatchedWake{Member: id}))
	due, _, err = w.Lapsed(ctx, client, 1)
	require.NoError(t, err)
	require.Equal(t, []string{entry.Member}, due)
	require.NoError(t, w.Remove(ctx, client, id))
	require.NoError(t, w.Wake(ctx, client, WatchedWake{Member: id}))
	watched, err := w.Watched(ctx, client)
	require.NoError(t, err)
	require.Zero(t, watched)
}

func TestWatchedDueFirstPageDuringStream(t *testing.T) {
	client := valkeytest.Real(t)
	ctx := t.Context()
	w := WatchedDue{DueIndex: DueIndex{Key: testUniqueKey(t)}, Interval: time.Minute, Spacing: time.Millisecond}
	entry := DueEntry{Member: "8", After: time.Hour}
	require.NoError(t, w.Stream(ctx, client, entry))
	id, _, err := w.Take(ctx, client)
	require.NoError(t, err)
	require.Empty(t, id)
	page := PageLease{Channel: entry.Member, Session: "a", Lifetime: time.Minute}
	_, err = w.Track(ctx, client, page)
	require.NoError(t, err)
	page.Lifetime = 0
	_, err = w.Track(ctx, client, page)
	require.NoError(t, err)
	id, _, err = w.Take(ctx, client)
	require.NoError(t, err)
	require.Equal(t, entry.Member, id)
	entry.After = 0
	require.NoError(t, w.Stream(ctx, client, entry))
	page.Heartbeat = true
	page.Lifetime = time.Minute
	state, err := w.Track(ctx, client, page)
	require.NoError(t, err)
	require.Empty(t, state)
}

func TestWatchedDueExpiredPreview(t *testing.T) {
	client := valkeytest.Real(t)
	ctx := t.Context()
	w := WatchedDue{DueIndex: DueIndex{Key: testUniqueKey(t)}, Interval: time.Minute, Spacing: time.Millisecond}
	_, err := w.Track(ctx, client, PageLease{Channel: "88", Session: "a", Lifetime: time.Millisecond})
	require.NoError(t, err)
	time.Sleep(15 * time.Millisecond)
	id, _, err := w.Take(ctx, client)
	require.NoError(t, err)
	require.Empty(t, id)
}
