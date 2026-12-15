// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"sync"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/idempotency"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type trackedCounter struct {
	record func(context.Context, uint64)
	flush  func(context.Context)
	close  func()
}

func trackedReporters(pub bus.Publisher, now func() time.Time) map[string]trackedCounter {
	loyalty := &LoyaltyReporter{pub: pub, log: zap.NewNop(), now: now}
	uses := &useReporter{pub: pub, log: zap.NewNop(), now: now}
	loyalty.done, loyalty.finished = stoppedReporter()
	uses.done, uses.finished = stoppedReporter()
	return map[string]trackedCounter{
		"earned": {func(ctx context.Context, id uint64) {
			loyalty.EarnContext(ctx, PointEarning{BroadcasterID: id, ViewerID: 1, Points: 10})
		}, loyalty.flush, loyalty.Close},
		"counter": {func(ctx context.Context, id uint64) { loyalty.BumpContext(ctx, ChannelBump(id, "wins"), 1) }, loyalty.flush, loyalty.Close},
		"command": {func(ctx context.Context, id uint64) {
			uses.RecordContext(ctx, useKey{commandID: 42, userID: id, name: "hug"})
		}, uses.flush, uses.Close},
	}
}

func (r trackedCounter) track(ctx context.Context, id uint64) <-chan error {
	ctx, work := idempotency.NewWork(ctx)
	result := make(chan error, 1)
	work.Watch(func(r idempotency.Result) {
		if r.Final {
			result <- r.Err
		}
	})
	r.record(ctx, id)
	work.Seal(nil)
	return result
}

func counterResult(t *testing.T, result <-chan error) error {
	t.Helper()
	select {
	case err := <-result:
		return err
	case <-time.After(time.Second):
		t.Fatal("reporter handoff did not terminate")
		return nil
	}
}

func TestCounterPartitionExpiryDoesNotConfirmUncertainWork(t *testing.T) {
	for _, kind := range []string{"earned", "counter", "command"} {
		t.Run(kind, func(t *testing.T) {
			now := time.Unix(1700000000, 0)
			pub := &uncertainCounterPublisher{fail: true}
			r := trackedReporters(pub, func() time.Time { return now })[kind]
			old := r.track(t.Context(), 1)
			r.flush(t.Context())
			pub.fail = false
			later := r.track(t.Context(), 1+data.CounterPartitions)
			other := r.track(t.Context(), 2)
			now = now.Add(500 * time.Millisecond)
			r.flush(t.Context())
			require.NoError(t, counterResult(t, other))
			require.Empty(t, old)
			require.Empty(t, later)

			now = now.Add(bus.DuplicateWindow - 500*time.Millisecond)
			r.flush(t.Context())
			require.ErrorIs(t, counterResult(t, old), errCounterExpired)
			require.NoError(t, counterResult(t, later))
			require.Len(t, pub.subjects, 3)
		})
	}
}

func TestCounterCloseFailsBlockedWorkWithoutOvertaking(t *testing.T) {
	pub := &uncertainCounterPublisher{fail: true}
	r := trackedReporters(pub, time.Now)["command"]
	old := r.track(t.Context(), 1)
	r.flush(t.Context())
	later := r.track(t.Context(), 1)
	r.close()
	require.ErrorIs(t, counterResult(t, old), errCounterClosed)
	require.ErrorIs(t, counterResult(t, later), errCounterUnsent)
	bodies := pub.payloads[data.CommandUseSubject(1)]
	require.Len(t, bodies, 2)
	require.Equal(t, bodies[0], bodies[1])
}

func TestCommandUsageKeepsReplacementsAndLegacySeparate(t *testing.T) {
	pub := &rawPublisher{}
	r := newUseReporter(pub, zap.NewNop())
	for _, id := range []int{0, 12, 12, 24} {
		r.RecordContext(t.Context(), useKey{commandID: id, userID: 11, name: "hug"})
	}
	r.Close()
	counts := map[int]int64{}
	for _, body := range pub.payloads[data.CommandUseSubject(11)] {
		var used data.CommandUsedDTO
		require.NoError(t, codec.Unmarshal(body, &used))
		counts[used.CommandID] = used.Count
	}
	require.Equal(t, map[int]int64{12: 2, 24: 1}, counts)
	require.ElementsMatch(t, []string{data.SubjectCommandUsed, data.CommandUseSubject(11), data.CommandUseSubject(11)}, pub.subjects)
}

type slowCounterPublisher struct {
	startOnce sync.Once
	rawPublisher
	started chan struct{}
	release chan struct{}
}

func (p *slowCounterPublisher) PublishOwnedWithID(ctx context.Context, subject, id string, body []byte) error {
	if subject == data.EarnedSubject(1) {
		p.startOnce.Do(func() { close(p.started) })
		select {
		case <-p.release:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return p.rawPublisher.PublishOwnedWithID(ctx, subject, id, body)
}

func TestCounterPartitionDrainsDuringBlockedPublish(t *testing.T) {
	pub := &slowCounterPublisher{started: make(chan struct{}), release: make(chan struct{})}
	r := NewLoyaltyReporter(pub, zap.NewNop(), false)
	defer r.Close()
	defer close(pub.release)
	earn := trackedCounter{record: func(ctx context.Context, id uint64) {
		r.EarnContext(ctx, PointEarning{BroadcasterID: id, ViewerID: 1, Points: 1})
	}}
	blocked := earn.track(t.Context(), 1)
	r.nudge()
	select {
	case <-pub.started:
	case <-time.After(time.Second):
		t.Fatal("first partition never reached the publisher")
	}
	other := earn.track(t.Context(), 2)
	require.NoError(t, counterResult(t, other))
	require.Empty(t, blocked)
}

type partialPublisher struct{ rawPublisher }

func (p *partialPublisher) PublishOwnedWithID(ctx context.Context, subject, _ string, body []byte) error {
	var event struct {
		UserID uint64 `json:"user_id"`
	}
	if err := codec.Unmarshal(body, &event); err != nil {
		return err
	}
	if event.UserID == 1 {
		return context.DeadlineExceeded
	}
	return p.PublishOwned(ctx, subject, body)
}

func TestReporterPartialConfirmationIsIndependentWithinPartition(t *testing.T) {
	for _, kind := range []string{"earned", "counter", "command"} {
		t.Run(kind, func(t *testing.T) {
			pub := &partialPublisher{}
			r := trackedReporters(pub, time.Now)[kind]
			uncertain := r.track(t.Context(), 1)
			confirmed := r.track(t.Context(), 1+data.CounterPartitions)
			r.flush(t.Context())
			require.NoError(t, counterResult(t, confirmed))
			require.Empty(t, uncertain)
			r.close()
			require.ErrorIs(t, counterResult(t, uncertain), errCounterClosed)
			require.ErrorIs(t, counterResult(t, r.track(t.Context(), 1)), errCounterUnsent)
			require.Len(t, pub.subjects, 1)
		})
	}
}

func TestLoyaltyRejectsOutOfRangeBeforeEnqueue(t *testing.T) {
	pub := &uncertainCounterPublisher{fail: true}
	r := retryReporter(pub, zap.NewNop(), nil)
	r.BumpChannel(1, "wins", -data.MaxCounter-1)
	r.flush(t.Context())
	require.Empty(t, pub.subjects)
	require.Zero(t, r.backlog())
}
