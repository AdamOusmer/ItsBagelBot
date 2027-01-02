// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package chatvolume_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"ItsBagelBot/internal/chatvolume"
	"ItsBagelBot/internal/valkeytest"

	"github.com/stretchr/testify/require"
	"github.com/valkey-io/valkey-go"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

type stalledWriter struct {
	valkey.Client
	once    sync.Once
	started chan struct{}
}

func (c *stalledWriter) DoMulti(ctx context.Context, cmds ...valkey.Completed) []valkey.ValkeyResult {
	c.once.Do(func() {
		close(c.started)
		select {
		case <-time.After(300 * time.Millisecond):
		case <-ctx.Done():
		}
	})
	return c.Client.DoMulti(ctx, cmds...)
}

func TestAccumulateDuringStallKeepsBothBatches(t *testing.T) {
	c := &stalledWriter{Client: valkeytest.Real(t), started: make(chan struct{})}
	r := newRing(t, c)
	line := chatvolume.Event{Type: typeChatMessage, At: minuteAt(1800000), BroadcasterID: r.broadcaster}
	r.store.Accumulate(line)
	var writer sync.WaitGroup
	writer.Go(r.store.Flush)
	select {
	case <-c.started:
	case <-time.After(time.Second):
		t.Fatal("flush never reached Valkey")
	}
	line.Handled = true
	for range 200 {
		r.store.Accumulate(line)
	}
	writer.Wait()
	r.store.Flush()
	got := r.read(t, line.At)
	require.Equal(t, 201, got.Now)
	require.Equal(t, []int{59}, got.CommandTicks)
}

func TestFlushRetriesOnlyRefusedWritesBeforeResetBoundary(t *testing.T) {
	server := valkeytest.New(t)
	var seen []string
	server.Handle("EVAL", func(_ *valkeytest.Server, args valkeytest.Args) valkeytest.Reply {
		seen = append(seen, args[2])
		if len(seen) == 2 {
			return valkeytest.Reply("-LOADING restoring data\r\n")
		}
		return valkeytest.Int(1)
	})
	server.Handle("DEL", func(_ *valkeytest.Server, _ valkeytest.Args) valkeytest.Reply {
		seen = append(seen, "reset")
		return valkeytest.Int(1)
	})
	store := chatvolume.New(server.Client(), zap.NewNop())
	for _, event := range []chatvolume.Event{
		{Type: typeChatMessage, BroadcasterID: 1},
		{Type: typeChatMessage, BroadcasterID: 2},
		{Type: typeStreamOnline, BroadcasterID: 2},
		{Type: typeChatMessage, BroadcasterID: 2},
	} {
		store.Accumulate(event)
	}
	store.Flush()
	server.With(func(_ *valkeytest.Server) {
		require.Equal(t, []string{"chatvol:1", "chatvol:2", "chatvol:2", "reset", "chatvol:2"}, seen)
	})
}

type lostReplies struct{ valkey.Client }

func (c lostReplies) DoMulti(ctx context.Context, cmds ...valkey.Completed) []valkey.ValkeyResult {
	results := c.Client.DoMulti(ctx, cmds...)
	for i, result := range results {
		if result.Error() == nil {
			results[i] = valkey.NewResult(valkey.ValkeyMessage{}, context.DeadlineExceeded)
		}
	}
	return results
}

func TestFlushNeverReplaysCommittedBumpsWithLostReplies(t *testing.T) {
	client := valkeytest.Real(t)
	a, b := newRing(t, client), newRing(t, client)
	core, logs := observer.New(zap.WarnLevel)
	store := chatvolume.New(lostReplies{client}, zap.New(core))
	at := minuteAt(1800000)
	for _, r := range []ring{a, b} {
		store.Accumulate(chatvolume.Event{Type: typeChatMessage, At: at, BroadcasterID: r.broadcaster})
	}
	store.Flush()
	store.Flush()
	for _, r := range []ring{a, b} {
		require.Equal(t, 1, r.read(t, at).Now)
	}
	require.Equal(t, 1, logs.Len())
	require.EqualValues(t, 2, logs.All()[0].ContextMap()["unconfirmed_updates"])
}
