// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"strconv"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/event/data"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func counterMessage(t *testing.T, dto data.CounterBumpedDTO) *bus.Message {
	t.Helper()
	nc := bustest.JetStream(t)
	log := zap.NewNop()
	spec := bus.DataStream
	spec.Replicas, spec.MaxBytes, spec.PlacementTags = 1, 4<<20, nil
	require.NoError(t, bus.EnsureStreams(t.Context(), nc.ConnectedUrl(), []bus.StreamSpec{spec}, log))
	sub, err := bus.NewSubscriber(nc.ConnectedUrl(), "counter-projector-test", log)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sub.Close()) })
	messages, err := sub.Subscribe(t.Context(), data.SubjectLoyaltyCounters+".>")
	require.NoError(t, err)
	payload, err := codec.Marshal(dto)
	require.NoError(t, err)
	require.NoError(t, nc.Publish(data.CounterSubject(1), payload))
	select {
	case msg := <-messages:
		require.NotNil(t, msg)
		return msg
	case <-time.After(5 * time.Second):
		t.Fatal("missing counter batch")
		return nil
	}
}

func TestProjectorScopesRetryIdentityByChannel(t *testing.T) {
	event := data.CounterBumpedDTO{BatchID: "partition", Channels: []data.CounterChannel{
		{UserID: 1, Bumps: []data.CounterBumpEntry{bump(data.CounterEventsProcessed, data.CounterScopeChannel, 1)}},
		{UserID: 9, Bumps: []data.CounterBumpEntry{bump(data.CounterEventsProcessed, data.CounterScopeChannel, 2)}},
	}}
	msg := counterMessage(t, event)
	defer msg.Ack()
	live := newFakeLiveStore()
	p := NewProjector(Deps{Live: live, Log: zap.NewNop()})
	for range 2 {
		require.NoError(t, p.HandleCounterBumps(msg))
	}
	require.Len(t, live.batches, 4)
	require.NotEqual(t, live.batches[0].MsgID, live.batches[1].MsgID)
	require.Equal(t, live.batches[:2], live.batches[2:])
	for i, id := range []uint64{1, 9} {
		batch := live.batches[i]
		require.Equal(t, id, batch.UserID)
		require.EqualValues(t, i+1, batch.Deltas[0].Value)
	}
}

func TestColdCounterPartitionRequiresOneCompleteSnapshot(t *testing.T) {
	event := data.CounterBumpedDTO{BatchID: "cold"}
	rows := map[string][]loyaltyrpc.Counter{}
	for i := range data.CounterChunkSize {
		id := uint64(1 + i*data.CounterPartitions)
		event.Channels = append(event.Channels, data.CounterChannel{UserID: id, Bumps: []data.CounterBumpEntry{bump(data.CounterEventsProcessed, data.CounterScopeChannel, 1)}})
		rows[strconv.FormatUint(id, 10)] = []loyaltyrpc.Counter{{Name: data.CounterEventsProcessed, Value: int64(id)}}
	}
	msg := counterMessage(t, event)
	defer msg.Ack()
	live := newFakeLiveStore()
	live.outcome = projection.LiveNeedsSeed
	reads := 0
	loyalty := &loyaltyCounters{prefix: "test", request: func(_ context.Context, subject string, req loyaltyrpc.Request) (loyaltyrpc.Reply, error) {
		reads++
		require.Equal(t, "test.counter.get", subject)
		require.Len(t, req.ChannelIDs, len(event.Channels))
		return loyaltyrpc.Reply{ChannelCounters: rows}, nil
	}}
	p := NewProjector(Deps{Live: live, Loyalty: loyalty, Log: zap.NewNop()})
	delete(rows, "1")
	require.ErrorIs(t, p.HandleCounterBumps(msg), errLiveSeedRead)
	require.Empty(t, live.totals)
	rows["1"] = []loyaltyrpc.Counter{}
	require.NoError(t, p.HandleCounterBumps(msg))
	require.Equal(t, 2, reads)
	require.Len(t, live.totals, len(rows))
	for _, owner := range event.Channels[1:] {
		require.EqualValues(t, owner.UserID, live.totals[owner.UserID][data.CounterEventsProcessed])
	}
	require.Zero(t, live.totals[1][data.CounterEventsProcessed])
}
