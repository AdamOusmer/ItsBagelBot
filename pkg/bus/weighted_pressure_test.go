// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type sharedOutput map[string]chan *Message

func (s sharedOutput) Subscribe(_ context.Context, subject string) (<-chan *Message, error) {
	return s[subject], nil
}
func (sharedOutput) Close() error { return nil }

func TestWeightedScalesBlockedStandardTrafficWithoutSpendingPremiumReserve(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		maxRoutines, maxConsumers int
	}{
		{"routines", 3, 1}, {"consumers", 2, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				sub := sharedOutput{"premium": make(chan *Message, 1), "standard": make(chan *Message, 3)}
				load := newHeldLoad()
				release := sync.OnceFunc(func() { close(load.release) })
				defer release()
				premium := make(chan struct{}, 1)
				weighted, err := ConsumeWeighted(ctx, nil, []WeightedLane{
					{Sub: sub, Subject: "premium", Reserve: 25, Handle: func(*Message) error { premium <- struct{}{}; return nil }},
					{Sub: sub, Subject: "standard", Handle: load.handle},
				}, ScalePolicy{MinRoutines: 2, MaxRoutines: tc.maxRoutines, MaxConsumers: tc.maxConsumers, ScaleUpAfter: time.Second}, zap.NewNop())
				require.NoError(t, err)
				sub["standard"] <- NewMessage("first", nil)
				time.Sleep(3 * time.Second)
				sub["standard"] <- NewMessage("second", nil)
				sub["standard"] <- NewMessage("third", nil)
				synctest.Wait()
				require.Equal(t, 1, load.highWater(), "no backlog should not scale")
				time.Sleep(3 * time.Second)
				synctest.Wait()
				require.Equal(t, 2, load.highWater(), "backlogged standard lane must scale")
				sub["premium"] <- NewMessage("priority", nil)
				synctest.Wait()
				require.Len(t, premium, 1)
				cancel()
				release()
				drain, stop := context.WithTimeout(context.Background(), time.Second)
				defer stop()
				require.NoError(t, weighted.Drain(drain), "shared outputs stay open after cancellation")
			})
		})
	}
}

func TestWeightedDrainsClosedSubscriptionsWithLiveParent(t *testing.T) {
	sub := sharedOutput{"chat": make(chan *Message, 1)}
	sub["chat"] <- NewMessage("last", nil)
	close(sub["chat"])
	processed := make(chan struct{}, 1)
	lane := WeightedLane{Sub: sub, Subject: "chat", Handle: func(*Message) error { processed <- struct{}{}; return nil }}
	weighted, err := ConsumeWeighted(t.Context(), nil, []WeightedLane{lane}, ScalePolicy{MaxRoutines: 2}, zap.NewNop())
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	require.NoError(t, weighted.Drain(ctx))
	require.Len(t, processed, 1)
}
