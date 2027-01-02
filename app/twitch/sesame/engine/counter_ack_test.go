// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/bus"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type loseFirstCounterAck struct {
	bus.Publisher
	attempts atomic.Int32
}

func (p *loseFirstCounterAck) PublishOwnedWithID(ctx context.Context, subject, id string, payload []byte) error {
	if err := p.Publisher.PublishOwnedWithID(ctx, subject, id, payload); err != nil {
		return err
	}
	if p.attempts.Add(1) == 1 {
		return context.DeadlineExceeded
	}
	return nil
}

func TestCounterRetryAfterLostAckStoresOneIncrement(t *testing.T) {
	broker := newCompletionBroker(t)
	pub := &loseFirstCounterAck{Publisher: broker.pub}
	now := time.Now()
	reporter := &LoyaltyReporter{pub: pub, log: zap.NewNop(), now: func() time.Time { return now }}
	reporter.BumpBot(data.CounterMessagesProcessed, 3)
	reporter.flush(t.Context())
	require.Equal(t, 1, reporter.backlog().pending)
	now = now.Add(10 * time.Second)
	reporter.flush(t.Context())
	require.Zero(t, reporter.backlog().pending)
	require.EqualValues(t, 2, pub.attempts.Load())

	info, err := broker.js.StreamInfo(bus.DataStream.Name)
	require.NoError(t, err)
	require.EqualValues(t, 1, info.State.Msgs)
}
