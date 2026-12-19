// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/internal/valkeytest"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/require"
	vk "github.com/valkey-io/valkey-go"
)

func TestFirstRequestAdmitsOnlyOneConcurrentWriter(t *testing.T) {
	store := NewValkeySongQueueStore(valkeytest.Spawn(t), time.Minute, nil)
	channel := uint64(time.Now().UnixNano())
	limits := SongQueueLimits{MaxDepth: 1}
	results := make(chan error, 2)
	for _, id := range []string{"a", "b"} {
		go func() {
			_, err := store.Add(t.Context(), channel, SongEntry{TrackID: id, RequestID: id}, limits)
			results <- err
		}()
	}
	require.ElementsMatch(t, []error{nil, ErrSongQueueFull}, []error{<-results, <-results})
	snap, err := store.Snapshot(t.Context(), channel, 2)
	require.NoError(t, err)
	require.Len(t, snap.UpNext, 1)
	synced, err := store.SyncQueue(t.Context(), channel, PlayerQueueIDs{CurrentID: snap.UpNext[0].TrackID}, 1)
	require.NoError(t, err)
	require.Nil(t, synced.Current)
	require.True(t, synced.Ready)
}

func TestSongRequestConcurrentAdmissionsPersistOnce(t *testing.T) {
	client := valkeytest.Spawn(t)
	stores := [2]*ValkeySongQueueStore{NewValkeySongQueueStore(client, time.Minute, nil), NewValkeySongQueueStore(client, time.Minute, nil)}
	channel := uint64(time.Now().UnixNano())
	ctx := t.Context()
	var wg sync.WaitGroup
	var results [12]error
	var expected []string
	for i := range results {
		id := strconv.Itoa(i)
		expected = append(expected, id)
		wg.Go(func() {
			_, results[i] = stores[i%2].Add(ctx, channel, SongEntry{TrackID: id, RequestID: id}, SongQueueLimits{})
		})
	}
	wg.Wait()
	for _, err := range results {
		require.NoError(t, err)
	}
	snap, err := stores[0].Snapshot(ctx, channel, len(results))
	require.NoError(t, err)
	var actual []string
	for _, entry := range snap.UpNext {
		actual = append(actual, entry.RequestID)
	}
	require.ElementsMatch(t, expected, actual)
}

func TestSongQueueShallowReadsPreserveTail(t *testing.T) {
	client := valkeytest.Spawn(t)
	store := NewValkeySongQueueStore(client, time.Minute, nil)
	ctx := t.Context()
	doc := valkey.SongQueueDoc{
		Current:     &SongEntry{TrackID: "current"},
		Settlements: []valkey.SongSettlement{{RedemptionID: "pending"}},
		Waiting:     []SongEntry{{RequestID: "a", TrackID: "a", EnqueuedAt: 10, Artists: []string{"name"}}, {RequestID: "b", TrackID: "b", EnqueuedAt: 20}},
	}
	raw, err := codec.MarshalToString(doc)
	require.NoError(t, err)
	key := valkey.SongQueueDocument("27")
	key.TTL = time.Minute
	ok, err := key.Swap(ctx, client, "", raw)
	require.NoError(t, err)
	require.True(t, ok)
	for _, depth := range []int{0, 1, 2, -1} {
		snap, err := store.Snapshot(ctx, 27, depth)
		require.NoError(t, err)
		synced, err := store.SyncQueue(ctx, 27, PlayerQueueIDs{CurrentID: "current"}, depth)
		require.NoError(t, err)
		require.Equal(t, snap, synced)
		require.EqualValues(t, 10, snap.WaitingSince)
	}
	changed, err := store.SyncQueue(ctx, 27, PlayerQueueIDs{CurrentID: "other"}, 1)
	require.NoError(t, err)
	require.Nil(t, changed.Current)
	require.Equal(t, "a", changed.UpNext[0].RequestID)
	changed.UpNext[0].Artists[0] = "mutated"
	full, err := valkey.ReadSongQueueDoc(ctx, client, "27")
	require.NoError(t, err)
	doc.Current = nil
	require.Equal(t, doc, full)
}

func TestBridgePreservesLegacyRetractionAndNewRequests(t *testing.T) {
	c := valkeytest.Spawn(t)
	ctx := t.Context()
	legacy := valkey.CASDocument{Key: "songqueue:doc:42", TTL: time.Hour}
	const raw = `{"up":[{"tid":"accepted"},{"tid":"refused"}]}`
	ok, err := legacy.Swap(ctx, c, "", raw)
	require.NoError(t, err)
	require.True(t, ok)
	bridge := NewValkeySongQueueStore(c, time.Hour, nil)
	_, err = bridge.Add(ctx, 42, SongEntry{TrackID: "new", RequestID: "r"}, SongQueueLimits{})
	require.NoError(t, err)
	_, err = valkey.ReadSongQueueDoc(ctx, c, "42")
	require.NoError(t, err)
	ok, err = legacy.Swap(ctx, c, raw, `{"up":[{"tid":"accepted"}]}`)
	require.NoError(t, err)
	require.True(t, ok)
	owner := NewValkeySongQueueStore(c, time.Hour, nil)
	owner.MigrateLegacy = true
	for _, store := range []*ValkeySongQueueStore{owner, owner, bridge} {
		view, err := store.Snapshot(ctx, 42, -1)
		require.NoError(t, err)
		require.Len(t, view.UpNext, 2)
		require.Equal(t, "accepted", view.UpNext[0].TrackID)
		require.Equal(t, "r", view.UpNext[1].RequestID)
	}
}

type conflictingReader struct {
	vk.Client
	afterRead func()
}

func (r conflictingReader) Do(ctx context.Context, cmd vk.Completed) vk.ValkeyResult {
	read := cmd.Commands()[0] == "GET"
	result := r.Client.Do(ctx, cmd)
	if read {
		r.afterRead()
	}
	return result
}

func TestAdmissionSurvivesRepeatedReplicaConflicts(t *testing.T) {
	c := valkeytest.Spawn(t)
	other := NewValkeySongQueueStore(c, time.Hour, nil)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	pending := 6
	reader := conflictingReader{c, func() {
		if pending == 0 {
			return
		}
		id := strconv.Itoa(pending)
		pending--
		_, err := other.Add(ctx, 42, SongEntry{TrackID: id, RequestID: id}, SongQueueLimits{})
		require.NoError(t, err)
	}}
	writer := NewValkeySongQueueStore(reader, time.Hour, nil)
	pos, err := writer.Add(ctx, 42, SongEntry{TrackID: "last", RequestID: "last"}, SongQueueLimits{})
	require.NoError(t, err)
	require.Equal(t, 7, pos)
	snap, err := other.Snapshot(ctx, 42, -1)
	require.NoError(t, err)
	require.Len(t, snap.UpNext, 7)
	require.Equal(t, "last", snap.UpNext[6].RequestID)
}

func TestLatePlaybackCannotErasePromotedRequest(t *testing.T) {
	c := valkeytest.Spawn(t)
	first := NewValkeySongQueueStore(c, time.Hour, nil)
	second := NewValkeySongQueueStore(c, time.Hour, nil)
	ctx := t.Context()
	d := valkey.SongQueueDocument("42")
	d.TTL = time.Hour
	ok, err := d.Swap(ctx, c, "", `{"up":[{"tid":"song","request_id":"r","sent_at":1,"completed_at":10}]}`)
	require.NoError(t, err)
	require.True(t, ok)
	_, err = first.SyncQueue(ctx, 42, PlayerQueueIDs{CurrentID: "song", ObservedAt: 30}, 1)
	require.NoError(t, err)
	snap, err := second.SyncQueue(ctx, 42, PlayerQueueIDs{CurrentID: "previous", ObservedAt: 20}, 1)
	require.NoError(t, err)
	require.NotNil(t, snap.Current)
	require.Equal(t, "r", snap.Current.RequestID)
	snap, err = second.SyncQueue(ctx, 42, PlayerQueueIDs{CurrentID: "next", ObservedAt: 40}, 1)
	require.NoError(t, err)
	require.Nil(t, snap.Current)
}

func TestCanceledWriterLeavesOtherChannelsFree(t *testing.T) {
	c := valkeytest.Spawn(t)
	started, unblock := make(chan struct{}), make(chan struct{})
	release := sync.OnceFunc(func() { close(unblock) })
	defer release()
	reader := conflictingReader{Client: c}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	var blocked atomic.Bool
	reader.afterRead = func() {
		if blocked.Swap(true) {
			return
		}
		close(started)
		<-unblock
	}
	store := NewValkeySongQueueStore(reader, time.Hour, nil)
	done := make(chan error, 1)
	go func() {
		_, err := store.Add(ctx, 42, SongEntry{TrackID: "first", RequestID: "a"}, SongQueueLimits{})
		done <- err
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("first writer did not start")
	}
	waiting, stop := context.WithCancel(ctx)
	stop()
	require.ErrorIs(t, store.Clear(waiting, 42), context.Canceled)
	_, err := store.Add(ctx, 43, SongEntry{TrackID: "other", RequestID: "b"}, SongQueueLimits{})
	require.NoError(t, err)
	release()
	require.NoError(t, <-done)
	require.NoError(t, store.Clear(ctx, 42))
	snap, err := store.Snapshot(ctx, 43, -1)
	require.NoError(t, err)
	require.Len(t, snap.UpNext, 1)
}

func TestBridgeLimitsAndSkipRespectLegacyHead(t *testing.T) {
	ctx := t.Context()
	c := valkeytest.Spawn(t)
	legacy := valkey.CASDocument{Key: "songqueue:doc:42", TTL: time.Hour}
	ok, err := legacy.Swap(ctx, c, "", `{"up":[{"tid":"old","req_id":"viewer"}]}`)
	require.NoError(t, err)
	require.True(t, ok)
	bridge := NewValkeySongQueueStore(c, time.Hour, nil)
	entry := SongEntry{RequestID: "new", TrackID: "new", RequesterID: "viewer"}
	_, err = bridge.Add(ctx, 42, entry, SongQueueLimits{MaxDepth: 1})
	require.ErrorIs(t, err, ErrSongQueueFull)
	_, err = bridge.Add(ctx, 42, entry, SongQueueLimits{PerRequester: 1})
	require.ErrorIs(t, err, ErrSongQuotaReached)
	pos, err := bridge.Add(ctx, 42, entry, SongQueueLimits{})
	require.NoError(t, err)
	require.Equal(t, 2, pos)
	target, err := valkey.PrepareSongSkip(ctx, c, "42", "old")
	require.NoError(t, err)
	require.Equal(t, "old", target.TrackID)
}

func TestMigrationPreservesPreloadWhenLegacyStarts(t *testing.T) {
	ctx := t.Context()
	c := valkeytest.Spawn(t)
	old := valkey.CASDocument{Key: "songqueue:doc:42", TTL: time.Hour}
	v2 := valkey.SongQueueDocument("42")
	v2.TTL = time.Hour
	for doc, raw := range map[valkey.CASDocument]string{
		old: `{"up":[{"tid":"old"}]}`,
		v2:  `{"up":[{"tid":"new","request_id":"n","sent_at":1,"unverified":true,"reward":{"reward_id":"rw","redemption_id":"tx"}}]}`,
	} {
		ok, err := doc.Swap(ctx, c, "", raw)
		require.NoError(t, err)
		require.True(t, ok)
	}
	owner := NewValkeySongQueueStore(c, time.Hour, nil)
	owner.MigrateLegacy = true
	before, err := owner.Snapshot(ctx, 42, -1)
	require.NoError(t, err)
	require.Equal(t, "old", before.UpNext[0].TrackID)
	snap, err := owner.SyncQueue(ctx, 42, PlayerQueueIDs{CurrentID: "old", UpcomingIDs: []string{"new"}, ObservedAt: time.Now().UnixNano()}, -1)
	require.NoError(t, err)
	require.Equal(t, "old", snap.Current.TrackID)
	require.Len(t, snap.UpNext, 1)
	require.Equal(t, "n", snap.UpNext[0].RequestID)
	require.Equal(t, []valkey.SongSettlement{{RewardID: "rw", RedemptionID: "tx", Fulfill: true}}, snap.Settlements)
}

func TestPaidRequestsKeepValkeyKeyCountConstant(t *testing.T) {
	client := valkeytest.Spawn(t)
	ctx := t.Context()
	store := NewValkeySongQueueStore(client, time.Hour, nil)
	size := func() int64 {
		n, err := client.Do(ctx, client.B().Dbsize().Build()).AsInt64()
		require.NoError(t, err)
		return n
	}
	var baseline int64
	for i := range 32 {
		id := "redemption-" + strconv.Itoa(i)
		entry := SongEntry{TrackID: "song", RequestID: id, Reward: &SongReward{RewardID: "rw", RedemptionID: id}}
		_, err := store.Add(ctx, 42, entry, SongQueueLimits{})
		require.NoError(t, err)
		if i == 0 {
			baseline = size()
		}
		require.Equal(t, baseline, size())
	}
}
