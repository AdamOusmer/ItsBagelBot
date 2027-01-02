// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/internal/projection"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func stallThenEmit(text string) module.Module {
	b := module.NewModule("", module.KindCore)
	b.On(eventsub.ChatMessage, func(ctx context.Context, c *module.Context, emit module.Emit) error {
		<-ctx.Done()
		emit(&module.Output{Type: outgress.TypeChat, BroadcasterID: c.Env.BroadcasterUserID, Text: text})
		return nil
	})
	return b.Build()
}

func TestProcessBoundsAStalledHandlerAndStillPublishes(t *testing.T) {
	previous := messageBudget
	messageBudget = 50 * time.Millisecond
	t.Cleanup(func() { messageBudget = previous })
	pub := &fakePublisher{}
	p := newPipelineWith(pub, fakeReader{}, stallThenEmit("late"))

	started := time.Now()
	err := p.Process(chatMsg(t, "standard", "hi"))

	require.NoError(t, err)
	assert.Less(t, time.Since(started), 2*time.Second)
	assert.Equal(t, []published{{standardSubj, outgress.TypeChat, "", "late"}}, publishedMessages(pub))
}

func TestProcessBudgetIncludesQueueTime(t *testing.T) {
	msg := chatMsg(t, "standard", "hi")
	previous := messageBudget
	messageBudget = 40 * time.Millisecond
	t.Cleanup(func() { messageBudget = previous })
	time.Sleep(60 * time.Millisecond)
	var observed time.Time
	m := module.NewModule("budget", module.KindCore)
	m.On(eventsub.ChatMessage, func(ctx context.Context, _ *module.Context, _ module.Emit) error {
		observed, _ = ctx.Deadline()
		return nil
	})
	p := newPipelineWith(&fakePublisher{}, fakeReader{}, m.Build())
	require.NoError(t, p.Process(msg))
	assert.Equal(t, msg.DeliveredAt().Add(messageBudget), observed)
}

func TestProcessInheritsTheLaneDeadlineWhenShorter(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	msg := chatMsg(t, "standard", "hi")
	msg.SetContext(ctx)
	p := newPipelineWith(&fakePublisher{}, fakeReader{user: projection.User{}}, stallThenEmit("late"))

	started := time.Now()
	require.NoError(t, p.Process(msg))

	assert.Less(t, time.Since(started), 2*time.Second)
}

func TestPublishesShareTheGraceAfterMessageExpiry(t *testing.T) {
	deadline := time.Now().Add(-time.Second)
	ctx, cancel := context.WithDeadline(t.Context(), deadline)
	defer cancel()
	for range 2 {
		publish, done := publishContext(ctx)
		end, ok := publish.Deadline()
		done()
		require.True(t, ok)
		require.Equal(t, deadline.Add(publishTimeout), end)
	}
}
