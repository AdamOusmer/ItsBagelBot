// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/nats-io/nuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const orderedTestTimeout = 30 * time.Second

type orderedCall struct {
	subject   string
	payloads  []int
	sequences []uint64
	failed    bool
}

type orderedRecorder struct {
	mu    sync.Mutex
	calls []orderedCall
	fail  func(call int) bool
}

func (r *orderedRecorder) handle(_ context.Context, batch OrderedBatch) error {
	call := orderedCall{subject: batch.Subject}
	for _, msg := range batch.Messages {
		value, err := strconv.Atoi(string(msg.Payload))
		if err != nil {
			return err
		}
		call.payloads = append(call.payloads, value)
		call.sequences = append(call.sequences, msg.StreamSequence())
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	call.failed = r.fail != nil && r.fail(len(r.calls))
	r.calls = append(r.calls, call)
	if call.failed {
		return errors.New("handler failed")
	}
	return nil
}

func (r *orderedRecorder) snapshot() []orderedCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.calls)
}

func (r *orderedRecorder) delivered(subject string) []int {
	var out []int
	for _, call := range r.snapshot() {
		if call.subject == subject && !call.failed {
			out = append(out, call.payloads...)
		}
	}
	return out
}

func sequentialInts(from, to int) []int {
	out := make([]int, 0, to-from)
	for i := from; i < to; i++ {
		out = append(out, i)
	}
	return out
}

func orderedSubject(tag string) string {
	return fmt.Sprintf("data.ordered.%s.%s", tag, nuid.Next())
}

func orderedTestConfig(url, group string, maxBatch int, subjects ...string) OrderedLaneConfig {
	return OrderedLaneConfig{URL: url, Group: group, Subjects: subjects, MaxBatch: maxBatch, Log: zap.NewNop()}
}

func openOrdered(t *testing.T, cfg OrderedLaneConfig, handler OrderedHandler) *OrderedConsumer {
	t.Helper()
	consumer, err := ConsumeOrdered(context.Background(), cfg, handler)
	require.NoError(t, err)
	t.Cleanup(func() { _ = consumer.Close() })
	return consumer
}

func (f busFixture) publishRange(t *testing.T, subject string, from, to int) {
	t.Helper()
	for i := from; i < to; i++ {
		f.appendMessage(t, subject, strconv.Itoa(i))
	}
}

func requireStrictlyIncreasing(t *testing.T, calls []orderedCall) {
	t.Helper()
	last := map[string]uint64{}
	for _, call := range calls {
		if call.failed {
			continue
		}
		for _, seq := range call.sequences {
			require.Greater(t, seq, last[call.subject], "subject %s went backwards", call.subject)
			last[call.subject] = seq
		}
	}
}

func TestConsumeOrderedDeliversEachSubjectInStreamOrder(t *testing.T) {
	for _, tc := range []struct {
		name     string
		subjects int
		perSubj  int
		maxBatch int
	}{
		{"one subject, small batches", 1, 30, 4},
		{"independent subjects", 3, 20, 5},
		{"batch larger than backlog", 2, 7, 50},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := newBusFixture(t)
			subjects := make([]string, tc.subjects)
			for i := range subjects {
				subjects[i] = orderedSubject("order")
			}
			recorder := &orderedRecorder{}
			openOrdered(t, orderedTestConfig(fixture.url, "ordered-"+nuid.Next(), tc.maxBatch, subjects...), recorder.handle)

			for i := 0; i < tc.perSubj; i++ {
				for _, subject := range subjects {
					fixture.appendMessage(t, subject, strconv.Itoa(i))
				}
			}

			want := sequentialInts(0, tc.perSubj)
			for _, subject := range subjects {
				require.Eventually(t, func() bool { return len(recorder.delivered(subject)) >= tc.perSubj },
					orderedTestTimeout, 20*time.Millisecond)
				require.Equal(t, want, recorder.delivered(subject))
			}
			requireStrictlyIncreasing(t, recorder.snapshot())
		})
	}
}

func TestConsumeOrderedRedeliversFailedBatchBeforeLaterMessages(t *testing.T) {
	fixture := newBusFixture(t)
	subject := orderedSubject("retry")
	recorder := &orderedRecorder{fail: func(call int) bool { return call < 2 }}
	openOrdered(t, orderedTestConfig(fixture.url, "ordered-"+nuid.Next(), 5, subject), recorder.handle)

	fixture.publishRange(t, subject, 0, 12)

	require.Eventually(t, func() bool { return len(recorder.delivered(subject)) >= 12 }, orderedTestTimeout, 20*time.Millisecond)
	calls := recorder.snapshot()
	require.True(t, calls[0].failed)
	require.Equal(t, 0, calls[0].payloads[0])
	require.Equal(t, sequentialInts(0, 12), recorder.delivered(subject))
	for _, call := range calls {
		require.True(t, slices.IsSorted(call.payloads), "batch not in stream order: %v", call.payloads)
	}
}

func TestConsumeOrderedPinsOneConsumerAndFailsOver(t *testing.T) {
	fixture := newBusFixture(t)
	subject := orderedSubject("pin")
	group := "ordered-" + nuid.Next()
	cfg := orderedTestConfig(fixture.url, group, 5, subject)
	first, second := &orderedRecorder{}, &orderedRecorder{}
	firstConsumer := openOrdered(t, cfg, first.handle)
	secondConsumer := openOrdered(t, cfg, second.handle)

	fixture.publishRange(t, subject, 0, 10)
	require.Eventually(t, func() bool {
		return len(first.delivered(subject))+len(second.delivered(subject)) >= 10
	}, orderedTestTimeout, 20*time.Millisecond)

	pinned, standby, pinnedConsumer := first, second, firstConsumer
	if len(first.delivered(subject)) == 0 {
		pinned, standby, pinnedConsumer = second, first, secondConsumer
	}
	require.Len(t, pinned.delivered(subject), 10)
	require.Empty(t, standby.delivered(subject))

	require.NoError(t, pinnedConsumer.Close())
	fixture.publishRange(t, subject, 10, 20)

	require.Eventually(t, func() bool { return len(standby.delivered(subject)) >= 10 }, orderedTestTimeout, 50*time.Millisecond)
	require.Equal(t, sequentialInts(10, 20), standby.delivered(subject))
}

func TestConsumeOrderedDoesNotStealBetweenLegacyPulls(t *testing.T) {
	f := newBusFixture(t)
	subject := orderedSubject("pull")
	group := "ordered-" + nuid.Next()
	f.appendMessage(t, subject, "0")
	cfg := laneConsumerConfig(subject, group, durableName(group, subject), 5)
	cfg.DeliverSubject, cfg.DeliverGroup = "", ""
	before, err := f.js.AddConsumer(DataStream.Name, cfg)
	require.NoError(t, err)
	recorder := &orderedRecorder{}
	_, err = ConsumeOrdered(t.Context(), orderedTestConfig(f.url, group, 1, subject), recorder.handle)
	require.ErrorContains(t, err, "explicit pull consumer cutover")
	after, err := f.js.ConsumerInfo(DataStream.Name, cfg.Name)
	require.NoError(t, err)
	require.Equal(t, before.Created, after.Created)
}

func TestConsumeOrderedProtectsBothSidesOfLegacyHandoff(t *testing.T) {
	fixture := newBusFixture(t)
	subject := orderedSubject("handoff")
	group := "ordered-" + nuid.Next()
	fixture.appendMessage(t, subject, "0")
	cfg := LaneConfig{URL: fixture.url, Stream: DataStream.Name, Subject: subject, Group: group, NakDelay: time.Second}
	legacy, err := NewLaneSubscriber(cfg, zap.NewNop())
	require.NoError(t, err)
	incoming, err := legacy.Subscribe(t.Context(), subject)
	require.NoError(t, err)
	msg := <-incoming
	recorder := &orderedRecorder{}
	ordered := orderedTestConfig(fixture.url, group, 5, subject)
	standby := openOrdered(t, ordered, recorder.handle)
	require.True(t, standby.Healthy())
	require.True(t, msg.Ack())
	fixture.publishRange(t, subject, 1, 2)
	require.True(t, (<-incoming).Ack())
	require.Empty(t, recorder.delivered(subject))
	require.NoError(t, legacy.Close())

	fixture.publishRange(t, subject, 2, 4)
	require.Eventually(t, func() bool {
		return slices.Contains(recorder.delivered(subject), 3)
	}, orderedTestTimeout, 20*time.Millisecond)
	_, err = NewLaneSubscriber(cfg, zap.NewNop())
	require.ErrorContains(t, err, "newer contract")
}

func TestConsumeOrderedConvertsLegacyDurableAtTheAckFloor(t *testing.T) {
	fixture := newBusFixture(t)
	subject := orderedSubject("legacy")
	group := "ordered-" + nuid.Next()
	fixture.appendMessage(t, subject, "bootstrap")
	legacy, err := NewLaneSubscriber(LaneConfig{
		URL: fixture.url, Stream: DataStream.Name, Subject: subject, Group: group,
		NakDelay: time.Second, MaxRedeliveries: 5,
	}, zap.NewNop())
	require.NoError(t, err)
	incoming, err := legacy.Subscribe(context.Background(), subject)
	require.NoError(t, err)
	require.True(t, (<-incoming).Ack())

	fixture.publishRange(t, subject, 0, 5)
	var floor uint64
	for range 5 {
		msg := <-incoming
		if value, _ := strconv.Atoi(string(msg.Payload)); value < 3 {
			require.True(t, msg.Ack())
			floor = msg.StreamSequence()
		}
	}
	require.Eventually(t, func() bool {
		info, infoErr := fixture.js.ConsumerInfo(DataStream.Name, durableName(group, subject))
		return infoErr == nil && info.AckFloor.Stream == floor
	}, orderedTestTimeout, 20*time.Millisecond)
	require.NoError(t, legacy.Close())

	recorder := &orderedRecorder{}
	openOrdered(t, orderedTestConfig(fixture.url, group, 5, subject), recorder.handle)
	fixture.publishRange(t, subject, 5, 8)

	require.Eventually(t, func() bool { return len(recorder.delivered(subject)) >= 5 }, orderedTestTimeout, 20*time.Millisecond)
	require.Equal(t, sequentialInts(3, 8), recorder.delivered(subject))
}

func TestConsumeOrderedRecoversBacklogWithInvalidHeaders(t *testing.T) {
	fixture := newBusFixture(t)
	subject := orderedSubject("backlog")
	fixture.appendMessage(t, subject, "1")
	fixture.appendMessage(t, subject, "2", "junk", "a", "junk", "b")
	fixture.appendMessage(t, subject, "3")
	recorder := &orderedRecorder{}
	openOrdered(t, orderedTestConfig(fixture.url, "ordered-"+nuid.Next(), 3, subject), recorder.handle)
	require.Eventually(t, func() bool { return len(recorder.delivered(subject)) >= 3 }, orderedTestTimeout, 20*time.Millisecond)
	require.Equal(t, []int{1, 2, 3}, recorder.delivered(subject))
}

func TestConsumeOrderedRestoresDeletedDurable(t *testing.T) {
	fixture := newBusFixture(t)
	subject := orderedSubject("recreate")
	group := "ordered-" + nuid.Next()
	recorder := &orderedRecorder{}
	openOrdered(t, orderedTestConfig(fixture.url, group, 2, subject), recorder.handle)
	fixture.publishRange(t, subject, 0, 2)
	require.Eventually(t, func() bool { return len(recorder.delivered(subject)) == 2 }, orderedTestTimeout, 20*time.Millisecond)
	require.NoError(t, fixture.js.DeleteConsumer(DataStream.Name, durableName(group, subject)))
	fixture.publishRange(t, subject, 2, 4)
	require.Eventually(t, func() bool { return slices.Contains(recorder.delivered(subject), 3) }, orderedTestTimeout, 20*time.Millisecond)
	delivered := recorder.delivered(subject)
	require.Equal(t, []int{2, 3}, delivered[len(delivered)-2:])
}

func TestConsumeOrderedBoundsWorkAndExposesStalls(t *testing.T) {
	fixture := newBusFixture(t)
	subject := orderedSubject("stall")
	entered := make(chan time.Duration, 1)
	release := make(chan struct{})
	c := openOrdered(t, orderedTestConfig(fixture.url, "ordered-"+nuid.Next(), 1, subject), func(ctx context.Context, _ OrderedBatch) error {
		deadline, _ := ctx.Deadline()
		entered <- time.Until(deadline)
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	fixture.publishRange(t, subject, 0, 1)
	select {
	case remaining := <-entered:
		require.Positive(t, remaining)
		require.Less(t, remaining, orderedPinnedTTL)
	case <-time.After(orderedTestTimeout):
		t.Fatal("no ordered delivery")
	}
	c.lanes[0].unresolvedSince.Store(time.Now().Add(-laneUnhealthyAfter).UnixNano())
	require.False(t, c.Healthy())
	close(release)
	require.Eventually(t, c.Healthy, orderedTestTimeout, 10*time.Millisecond)
}

func TestConsumeOrderedDrainsLargerPendingBatchAfterResize(t *testing.T) {
	fixture := newBusFixture(t)
	subject := orderedSubject("resize")
	group := "ordered-" + nuid.Next()
	fixture.publishRange(t, subject, 0, 6)
	rejected := make(chan struct{}, 1)
	first := openOrdered(t, orderedTestConfig(fixture.url, group, 6, subject), func(ctx context.Context, batch OrderedBatch) error {
		select {
		case rejected <- struct{}{}:
		default:
		}
		return errors.New("leave outstanding batch")
	})
	select {
	case <-rejected:
	case <-time.After(orderedTestTimeout):
		t.Fatal("no initial delivery")
	}
	require.NoError(t, first.Close())
	info, err := fixture.js.ConsumerInfo(DataStream.Name, durableName(group, subject))
	require.NoError(t, err)
	require.Equal(t, 6, info.NumAckPending)
	recorder := &orderedRecorder{}
	openOrdered(t, orderedTestConfig(fixture.url, group, 2, subject), recorder.handle)
	require.Eventually(t, func() bool { return len(recorder.delivered(subject)) >= 6 }, orderedTestTimeout, 20*time.Millisecond)
	require.Equal(t, sequentialInts(0, 6), recorder.delivered(subject))
}
