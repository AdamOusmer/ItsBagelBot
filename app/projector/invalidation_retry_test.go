// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/cache"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type retryCounters struct{ *fakeLiveStore }

func (c retryCounters) DeleteLiveCounters(_ context.Context, id uint64, _ []projection.CounterName) error {
	c.deleted++
	if c.deleted == 1 {
		return context.DeadlineExceeded
	}
	delete(c.totals, id)
	return nil
}

func TestAccountCleanupRetryPublishesBeforeTheCounterStoreRecovers(t *testing.T) {
	store := projection.NewStore(testValkey(t))
	live := retryCounters{newFakeLiveStore()}
	live.totals[42] = map[projection.CounterName]int64{data.CounterMessagesProcessed: 1}
	nc := bustest.NATS(t)
	sub, err := nc.SubscribeSync("test.tier")
	require.NoError(t, err)
	h := bus.NewInvalidations(nil, "", nil)
	var seen []string
	want := []string{invalidate.ScopeUserProjection, invalidate.ScopeModules, invalidate.ScopeCommands, invalidate.ScopeFetches, invalidate.ScopeAutomations}
	for _, scope := range want {
		h.Watch(scope, func(e cache.Event) { seen = append(seen, e.Scope) })
	}
	p := NewProjector(Deps{Store: store, Live: live, NC: nc, InvalidateSubject: "test.tier", Invalidations: h, Log: zap.NewNop()})
	msg := message(t, "delete", data.UserDeletedDTO{UserID: 42, AccountCreatedAt: 100})
	require.ErrorIs(t, p.HandleUserDeleted(msg), context.DeadlineExceeded)
	require.ElementsMatch(t, want, seen)
	tier, err := sub.NextMsg(time.Second)
	require.NoError(t, err)
	require.Equal(t, "42", string(tier.Data))

	seen = nil
	require.NoError(t, p.HandleUserDeleted(msg))
	require.Empty(t, live.totals)
	require.ElementsMatch(t, want, seen)
}

func TestAlphaInvalidationSurvivesAClosedPublisher(t *testing.T) {
	store := projection.NewStore(testValkey(t))
	nc := bustest.NATS(t)
	deps := Deps{Store: store, Invalidations: bus.NewInvalidations(nc, "cache", nil), Log: zap.NewNop()}
	nc.Close()
	dto := data.UserChangedDTO{UserID: 42, Status: "paid", Alpha: true, AccountCreatedAt: 100, StateRevision: 1}
	err := NewProjector(deps).HandleUserChanged(message(t, "change", dto))
	require.ErrorIs(t, err, nats.ErrConnectionClosed)

	deps.Invalidations = bus.NewInvalidations(nil, "", nil)
	var ids []uint64
	deps.Invalidations.Watch(invalidate.ScopeOverlays, func(e cache.Event) { ids = append(ids, e.ID) })
	p := NewProjector(deps)
	for _, id := range []string{"retry", "duplicate"} {
		require.NoError(t, p.HandleUserChanged(message(t, id, dto)))
	}
	require.Equal(t, []uint64{42}, ids)
}

func TestUnversionedOfflineUsesDeliveryTimeOnReplay(t *testing.T) {
	store := projection.NewStore(testValkey(t))
	p := NewProjector(Deps{Store: store, Log: zap.NewNop()})
	event := bus.NewMessage("offline", []byte(`{"type":"stream.offline","event":{"broadcaster_user_id":"42"}}`))
	require.NoError(t, p.HandleStreamEvent(event))
	before, err := store.GetStreamLive(t.Context(), 42)
	require.NoError(t, err)
	require.Equal(t, event.DeliveredAt().UnixMilli(), before.Version)

	newer := projection.StreamLive{Live: true, Known: true, Version: before.Version + 1}
	_, err = store.SetStreamLive(t.Context(), 42, newer)
	require.NoError(t, err)
	time.Sleep(2 * time.Millisecond)
	require.NoError(t, p.HandleStreamEvent(event))
	after, err := store.GetStreamLive(t.Context(), 42)
	require.NoError(t, err)
	require.Equal(t, newer, after)
}
