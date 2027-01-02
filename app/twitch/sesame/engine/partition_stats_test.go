// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"math"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestReporterPartitionStatsOptIn(t *testing.T) {
	for _, tc := range []struct {
		name    string
		enabled bool
		count   int
	}{{"legacy", false, 4}, {"mixed", true, 3}} {
		t.Run(tc.name, func(t *testing.T) {
			pub := &rawPublisher{}
			r := NewLoyaltyReporter(pub, zap.NewNop(), tc.enabled)
			r.BumpBot(data.CounterMessagesProcessed, 1)
			for _, id := range []uint64{8, 16, 9} {
				r.BumpChannel(id, data.CounterMessagesProcessed, 1)
			}
			r.Close()
			require.Len(t, pub.subjects, tc.count)
			sums := map[uint64]int64{}
			for _, body := range pub.payloads[data.SubjectLoyaltyCounters] {
				var dto data.CounterBumpedDTO
				require.NoError(t, codec.Unmarshal(body, &dto))
				for _, owner := range dto.Owners() {
					sums[owner.UserID] += owner.Bumps[0].Delta
				}
			}
			require.Equal(t, map[uint64]int64{0: 1, 8: 1, 16: 1, 9: 1}, sums)
		})
	}
}

func TestReporterPartitionStatsBoundedPayload(t *testing.T) {
	pub := &uncertainCounterPublisher{}
	r := retryReporter(pub, zap.NewNop(), nil)
	r.partitionCounters = true
	for i := range loyaltyChunk + 1 {
		id := uint64(math.MaxUint64) - uint64(i)*data.CounterPartitions
		r.BumpChannel(id, data.CounterMessagesProcessed, data.MaxCounter)
	}
	r.flush(t.Context())
	subject := data.CounterSubject(math.MaxUint64)
	bodies := pub.payloads[subject]
	require.Len(t, bodies, 2)
	for i, body := range bodies {
		var event data.CounterBumpedDTO
		require.NoError(t, codec.Unmarshal(body, &event))
		require.NoError(t, event.ValidatePartition(subject))
		require.Less(t, len(body), 128<<10)
		require.Len(t, event.Owners(), []int{loyaltyChunk, 1}[i])
	}
}

func TestReporterPartitionStatsRetryResolvesOnlyItsEffects(t *testing.T) {
	pub := &uncertainCounterPublisher{fail: true}
	r := retryReporter(pub, zap.NewNop(), nil)
	r.partitionCounters = true
	stat := trackedCounter{record: func(ctx context.Context, id uint64) {
		r.BumpContext(ctx, ChannelBump(id, data.CounterMessagesProcessed), 1)
	}}
	first, second := stat.track(t.Context(), 1), stat.track(t.Context(), 9)
	r.flush(t.Context())
	require.Empty(t, first)
	require.Empty(t, second)
	later := stat.track(t.Context(), 17)
	pub.fail = false
	subject := data.CounterSubject(1)
	retryAt := r.bumps.partitions[subject].pending[0].nextAttempt
	r.now = func() time.Time { return retryAt }
	r.flush(t.Context())
	require.Len(t, pub.payloads[subject], 3)
	require.Equal(t, pub.payloads[subject][0], pub.payloads[subject][1])
	for _, result := range []<-chan error{first, second, later} {
		require.NoError(t, counterResult(t, result))
	}
}

func TestReporterPartitionStatsIsolateNonSystemWork(t *testing.T) {
	pub := &uncertainCounterPublisher{}
	r := retryReporter(pub, zap.NewNop(), nil)
	r.partitionCounters = true
	for _, id := range []uint64{1, 9, 17, 25, 33} {
		r.BumpChannel(id, data.CounterMessagesProcessed, 1)
	}
	r.BumpChannel(17, "hugs", 2)
	r.BumpChannel(25, data.CounterTrialAnswered, 3)
	r.Bump(CounterBumpTarget{BroadcasterID: 33, Name: "uses", Scope: data.CounterScopeViewerCommand, Viewer: Viewer{ID: 41}, Command: "hug"}, 4)
	r.flush(t.Context())
	var grouped, standalone []uint64
	for _, body := range pub.payloads[data.CounterSubject(1)] {
		var dto data.CounterBumpedDTO
		require.NoError(t, codec.Unmarshal(body, &dto))
		if dto.Channels == nil {
			require.Len(t, dto.Bumps, 2)
			standalone = append(standalone, dto.UserID)
			continue
		}
		for _, channel := range dto.Channels {
			grouped = append(grouped, channel.UserID)
		}
	}
	require.ElementsMatch(t, []uint64{1, 9}, grouped)
	require.ElementsMatch(t, []uint64{17, 25, 33}, standalone)
}
