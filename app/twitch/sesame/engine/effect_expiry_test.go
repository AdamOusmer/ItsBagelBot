// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/pkg/idempotency"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestExpiredReceiptRetryResolvesPipelineCompletion(t *testing.T) {
	store := &observedLeaseStore{recordingStore: newRecordingStore()}
	store.failCompletion.Store(true)
	d := NewEventDedup(store, "", time.Hour, nil)
	m := module.NewModule("money", module.KindCore)
	m.On(eventsub.ChatMessage, func(ctx context.Context, c *module.Context, _ module.Emit) error {
		return d.Effect(ctx, EffectRef{Identity: EventIdentity(&c.Env), Effect: "money"}, func(context.Context) error { return nil })
	})
	p := NewPipeline(Deps{Proj: fakeReader{}, Live: liveAlways{}, Cooldown: NoopCooldown{}, Pub: &fakePublisher{}, Log: zap.NewNop(), Dedup: d}, NewRegistry(zap.NewNop(), m.Build()), Config{})
	t.Cleanup(p.Close)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	msg := commandMsg(t, "retry", "hello")
	msg.SetContext(ctx)
	require.NoError(t, p.Process(msg))
	require.Eventually(t, func() bool { return store.attempts.Load() > 0 }, time.Second, time.Millisecond)
	cancel()
	finish, stop := context.WithTimeout(t.Context(), time.Second)
	defer stop()
	p.Finish(finish)
	require.NoError(t, finish.Err())
	require.Zero(t, p.completions.remaining())
}

func TestEffectReceiptSurvivesDisconnectedDeliveryUntilSourceExpiry(t *testing.T) {
	for _, recoverStore := range []bool{true, false} {
		t.Run(map[bool]string{true: "recovered", false: "expired"}[recoverStore], func(t *testing.T) {
			b := newCompletionBroker(t, time.Second, 2*time.Second)
			b.publish(t)
			msg := b.receive(t)
			store := &observedLeaseStore{recordingStore: newRecordingStore()}
			store.failCompletion.Store(true)
			d := NewEventDedup(store, "", time.Hour, nil)
			t.Cleanup(func() { d.Finish(t.Context()) })
			ref := EffectRef{Identity: "retry", Effect: "money"}
			calls := 0
			run := func(context.Context) error { calls++; return nil }
			ctx, work := idempotency.NewWork(msg.WithDeliveryContext(msg.Context()))
			require.NoError(t, d.Effect(ctx, ref, run))
			work.Seal(nil)
			require.Eventually(t, func() bool { return store.attempts.Load() > 0 }, time.Second, time.Millisecond)
			msg.Nack()
			peer, joiner := idempotency.NewWork(t.Context())
			require.NoError(t, d.Effect(peer, ref, run))
			joiner.Seal(nil)
			require.Eventually(t, func() bool { return store.attempts.Load() >= 3 }, time.Second, time.Millisecond)
			store.failCompletion.Store(!recoverStore)
			wait, stop := context.WithTimeout(t.Context(), 4*time.Second)
			defer stop()
			checkReceiptRecovery(t, wait, work, recoverStore)
			checkReceiptRecovery(t, wait, joiner, recoverStore)
			if recoverStore {
				require.NoError(t, d.Effect(t.Context(), ref, run))
			}
			require.Equal(t, 1, calls)
		})
	}
}

func checkReceiptRecovery(t *testing.T, ctx context.Context, work *idempotency.Work, recovered bool) {
	t.Helper()
	err := waitEffect(ctx, &work.Handoff)
	if recovered {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, errEffectUnconfirmed)
}

func TestEffectReleasesLeaseWhenDeliveryEndsBeforeExecution(t *testing.T) {
	store := newRecordingStore()
	d := NewEventDedup(store, "", time.Hour, nil)
	t.Cleanup(func() { d.Finish(t.Context()) })
	msg := commandMsg(t, "ended", "hello")
	ctx, work := idempotency.NewWork(msg.WithDeliveryContext(t.Context()))
	msg.Nack()
	ref := EffectRef{Identity: "ended", Effect: "money"}
	err := d.Effect(ctx, ref, func(context.Context) error { t.Fatal("started an abandoned effect"); return nil })
	require.ErrorAs(t, err, new(effectBusy))
	work.Seal(err)
	wait, stop := context.WithTimeout(t.Context(), time.Second)
	defer stop()
	require.ErrorAs(t, waitEffect(wait, &work.Handoff), new(effectBusy))
	store.mu.Lock()
	defer store.mu.Unlock()
	require.NotContains(t, store.owners, dedupKey(ref))
}
