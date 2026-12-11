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
	client := valkeytest.Real(t)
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
