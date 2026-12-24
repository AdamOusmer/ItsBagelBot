// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"errors"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/internal/valkeytest"
	"ItsBagelBot/pkg/idempotency"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestProcessMetricsOutageKeepsChatRunnable(t *testing.T) {
	client := valkeytest.Spawn(t)
	p := NewPipeline(Deps{Proj: fakeReader{}, Live: liveAlways{}, Cooldown: NoopCooldown{}, Pub: &fakePublisher{}, Log: zap.NewNop(), Dedup: recoveryDedup(t, client), Stats: &fakeBumper{}}, NewRegistry(zap.NewNop()), Config{})
	t.Cleanup(p.Close)
	client.Close()
	msg := commandMsg(t, "outage", "hello")
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	msg.SetContext(ctx)
	require.NoError(t, p.Process(msg))
	p.Finish(t.Context())
	awaitCompletion(t, msg, true)
	require.EqualValues(t, 0, p.stats.events.Load())
}

func TestProcessMoneyOutageDefersMutation(t *testing.T) {
	client := valkeytest.Spawn(t)
	d := recoveryDedup(t, client)
	called := false
	m := module.NewModule("money", module.KindCore).ProtectReplay()
	m.On(eventsub.ChatMessage, func(context.Context, *module.Context, module.Emit) error { called = true; return nil })
	p := NewPipeline(Deps{Proj: fakeReader{}, Live: liveAlways{}, Cooldown: NoopCooldown{}, Pub: &fakePublisher{}, Log: zap.NewNop(), Dedup: d}, NewRegistry(zap.NewNop(), m.Build()), Config{})
	t.Cleanup(p.Close)
	client.Close()
	msg := commandMsg(t, "deferred-money", "hello")
	require.Error(t, p.Process(msg))
	awaitCompletion(t, msg, false)
	require.False(t, called)
}

type failingChatLineMetrics struct{}

func (failingChatLineMetrics) countChatLine(ctx context.Context, _ uint64, _ timerChatConfig) {
	idempotency.Fail(ctx, assertChatLineFailure)
}

var assertChatLineFailure = errors.New("chat line metrics unavailable")

func TestChatLineMetricsFailureDoesNotRetryDelivery(t *testing.T) {
	p := NewPipeline(Deps{Proj: fakeReader{}, Live: liveAlways{}, Cooldown: NoopCooldown{}, Pub: &fakePublisher{}, Log: zap.NewNop(), ChatLines: failingChatLineMetrics{}}, NewRegistry(zap.NewNop()), Config{})
	t.Cleanup(p.Close)
	msg := commandMsg(t, "chat-line-failure", "hello")
	require.NoError(t, p.Process(msg))
	awaitCompletion(t, msg, true)
}
