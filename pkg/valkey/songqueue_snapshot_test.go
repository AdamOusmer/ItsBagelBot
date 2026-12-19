// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/internal/valkeytest"

	"github.com/stretchr/testify/require"
	valkey_go "github.com/valkey-io/valkey-go"
)

func TestSimpleQueueSnapshot(t *testing.T) {
	client := valkeytest.Real(t)
	ctx := context.Background()
	id := testUniqueKey(t)
	queue := SimpleQueue{Line: "test:line:" + id, Open: "test:open:" + id}

	empty, err := queue.Snapshot(ctx, client, 2)
	require.NoError(t, err)
	require.False(t, empty.Open)
	require.Empty(t, empty.Members)

	require.NoError(t, queue.SetOpen(ctx, client, time.Minute))
	for i, member := range []string{"a", "b", "c"} {
		_, _, _, err := queue.Join(ctx, client, QueueEntry{Member: member, At: time.UnixMilli(int64(1000 + i)), TTL: time.Minute})
		require.NoError(t, err)
	}
	snapshot, err := queue.Snapshot(ctx, client, 2)
	require.NoError(t, err)
	require.Equal(t, QueueSnapshot{
		Open:    true,
		Total:   3,
		Members: []valkey_go.ZScore{{Member: "a", Score: 1000}, {Member: "b", Score: 1001}},
	}, snapshot)
}

func TestSongQueueDocRead(t *testing.T) {
	client := valkeytest.Spawn(t)
	ctx := context.Background()
	id := testUniqueKey(t)

	absent, err := ReadSongQueueDoc(ctx, client, id)
	require.NoError(t, err)
	require.Equal(t, SongQueueDoc{}, absent)

	raw := `{"current":{"tid":"t1","title":"One","artists":["A","B"],"dur":10,"req_id":"1","req_name":"alice","at":5},"up":[{"tid":"t2","title":"Two","dur":20,"req_id":"2","req_name":"bob","at":6}]}`
	require.NoError(t, client.Do(ctx, client.B().Set().Key(SongQueueDocument(id).Key).Value(raw).Build()).Error())
	doc, err := ReadSongQueueDoc(ctx, client, id)
	require.NoError(t, err)
	require.Equal(t, SongQueueDoc{
		Current: &SongQueueEntry{TrackID: "t1", Title: "One", Artists: []string{"A", "B"}, DurationMS: 10, RequesterID: "1", RequesterName: "alice", EnqueuedAt: 5},
		Up:      []SongQueueEntry{{TrackID: "t2", Title: "Two", DurationMS: 20, RequesterID: "2", RequesterName: "bob", EnqueuedAt: 6}},
	}, doc)
}

func TestSongQueueRollingUpgrade(t *testing.T) {
	ctx := t.Context()
	client := valkeytest.Spawn(t)
	id := "101"
	legacy := CASDocument{Key: "songqueue:doc:" + id, TTL: time.Hour}
	raw := `{"up":[{"tid":"old"}]}`
	ok, err := legacy.Swap(ctx, client, "", raw)
	require.NoError(t, err)
	require.True(t, ok)
	legacyDue := DueIndex{Key: "songwatch:due"}
	_, err = legacyDue.Renew(ctx, client, DueEntry{Member: "overlay", After: time.Minute})
	require.NoError(t, err)
	_, err = legacyDue.Renew(ctx, client, DueEntry{Member: id, After: time.Hour})
	require.NoError(t, err)
	require.NoError(t, MigrateSongWatches(ctx, client, 1))
	doc := SongQueueDocument(id)
	q, err := ReadSongQueueDoc(ctx, client, id)
	require.NoError(t, err)
	require.Equal(t, "old", q.Up[0].TrackID)
	ok, err = legacy.Swap(ctx, client, raw, "{}")
	require.NoError(t, err)
	require.False(t, ok)
	ok, err = legacy.Swap(ctx, client, "", `{"up":[{"tid":"old"},{"tid":"late"}]}`)
	require.NoError(t, err)
	require.True(t, ok)
	_, err = doc.MigrateSongs(ctx, client)
	require.NoError(t, err)
	q, err = ReadSongQueueDoc(ctx, client, id)
	require.NoError(t, err)
	require.Equal(t, []SongQueueEntry{{TrackID: "old"}, {TrackID: "late"}}, q.Up)
	due, _, err := (DueIndex{Key: SongWatchDue}).Lapsed(ctx, client, 10)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{id, "overlay"}, due)
}

func TestSongQueueChangeConnection(t *testing.T) {
	ctx := t.Context()
	client := valkeytest.Spawn(t)
	id := "102"
	d := SongQueueDocument(id)
	d.TTL = time.Hour
	raw := `{"waiting":[{"tid":"paid","request_id":"one","reward":{"reward_id":"rw","redemption_id":"tx"}}]}`
	ok, err := d.Swap(ctx, client, "", raw)
	require.NoError(t, err)
	require.True(t, ok)
	err = ChangeSongConnection(ctx, client, id, func(ctx context.Context) error { return context.Canceled })
	require.ErrorIs(t, err, context.Canceled)
	preserved, err := ReadSongQueueDoc(ctx, client, id)
	require.NoError(t, err)
	require.Zero(t, preserved.ChangingUntil)
	require.Len(t, preserved.Waiting, 1)
	err = ChangeSongConnection(ctx, client, id, func(ctx context.Context) error {
		q, err := ReadSongQueueDoc(ctx, client, id)
		require.NoError(t, err)
		require.Len(t, q.Waiting, 1)
		require.Positive(t, q.ChangingUntil)
		return nil
	})
	require.NoError(t, err)
	q, err := ReadSongQueueDoc(ctx, client, id)
	require.NoError(t, err)
	require.Equal(t, []SongSettlement{{RewardID: "rw", RedemptionID: "tx"}}, q.Settlements)
	require.Zero(t, q.ChangingUntil)
	ttl, err := client.Do(ctx, client.B().Pttl().Key(d.Key).Build()).AsInt64()
	require.NoError(t, err)
	require.Equal(t, int64(-1), ttl)
}

func TestSongQueueStaleSelectionCannotDismissHandoff(t *testing.T) {
	ctx := t.Context()
	client := valkeytest.Spawn(t)
	id := "103"
	doc := SongQueueDocument(id)
	doc.TTL = time.Hour
	raw := `{"up":[{"tid":"one","request_id":"1","sent_at":1,"unverified":true}],"waiting":[{"tid":"two","request_id":"2","reward":{"reward_id":"reward","redemption_id":"payment"}}]}`
	ok, err := doc.Swap(ctx, client, "", raw)
	require.NoError(t, err)
	require.True(t, ok)
	n, err := RemoveSongRequests(ctx, client, id, SongQueueSelection{IDs: []string{"1", "2"}})
	require.NoError(t, err)
	require.Zero(t, n)
	q, err := ReadSongQueueDoc(ctx, client, id)
	require.NoError(t, err)
	require.Len(t, q.Waiting, 1)
	require.Empty(t, q.Settlements)
	n, err = RemoveSongRequests(ctx, client, id, SongQueueSelection{IDs: []string{SongRequestID(q.Up[0]), "2"}})
	require.NoError(t, err)
	require.Equal(t, 2, n)
	q, err = ReadSongQueueDoc(ctx, client, id)
	require.NoError(t, err)
	require.Equal(t, []SongSettlement{{RewardID: "reward", RedemptionID: "payment"}}, q.Settlements)
	due, _, err := (DueIndex{Key: SongWatchDue}).Lapsed(ctx, client, 10)
	require.NoError(t, err)
	require.Contains(t, due, id)
}

func TestSongReservationPositiveDelaySurvivesRounding(t *testing.T) {
	c := valkeytest.Spawn(t)
	ctx := t.Context()
	i := DueIndex{Key: SongWatchDue}
	require.NoError(t, i.LapseNow(ctx, c, DueNotice{Member: "43", Channel: SongWatchWake}))
	job, ok, err := i.Reserve(ctx, c, DueEntry{Member: "43", After: time.Second})
	require.NoError(t, err)
	require.True(t, ok)
	require.NoError(t, job.Finish(ctx, c, 500*time.Microsecond))
	due, next, err := i.Lapsed(ctx, c, 10)
	require.NoError(t, err)
	require.True(t, len(due) > 0 || next >= 0)
}

func TestSongConnectionClearsLegacyOnlyOnSuccess(t *testing.T) {
	c := valkeytest.Spawn(t)
	ctx := t.Context()
	legacy := CASDocument{Key: "songqueue:doc:42", TTL: time.Hour}
	raw := `{"up":[{"tid":"old"}]}`
	ok, err := legacy.Swap(ctx, c, "", raw)
	require.NoError(t, err)
	require.True(t, ok)
	for _, failure := range []error{context.Canceled, nil} {
		err = ChangeSongConnection(ctx, c, "42", func(work context.Context) error {
			deadline, ok := work.Deadline()
			require.True(t, ok)
			require.Less(t, time.Until(deadline), 30*time.Second)
			return failure
		})
		require.ErrorIs(t, err, failure)
		got, readErr := legacy.Read(ctx, c)
		require.NoError(t, readErr)
		if failure != nil {
			require.Equal(t, raw, got)
		} else {
			require.Empty(t, got)
		}
	}
	migrated, err := SongQueueDocument("42").MigrateSongs(ctx, c)
	require.NoError(t, err)
	require.Empty(t, migrated)
}
