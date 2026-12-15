// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
)

func TestBatchWindowFollowsDemandAndReturnsToIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		worker := newOverlapWorker()
		worker.overlapCommit = false
		requests := stagedBatch(4)
		start := time.Now()
		cold, ok := worker.collectBatch(requests[0])
		require.True(t, ok)
		require.Equal(t, requests[:1], cold)
		require.Equal(t, start, time.Now(), "idle singleton must not pay the configured window")

		go func() {
			time.Sleep(worker.batchWait / 2)
			worker.requests <- requests[2]
		}()
		warm, ok := worker.collectBatch(requests[1])
		require.True(t, ok)
		require.Equal(t, requests[1:3], warm)
		require.Equal(t, worker.batchWait, time.Since(start), "steady demand must not extend the window")

		time.Sleep(2 * worker.batchWait)
		start = time.Now()
		idle, ok := worker.collectBatch(requests[3])
		require.True(t, ok)
		require.Equal(t, requests[3:], idle)
		require.Equal(t, start, time.Now())
	})
}

func TestFullBatchLeavesNoExtraTimerOrLostMessage(t *testing.T) {
	worker := newOverlapWorker()
	worker.batchSize = 3
	requests := stagedBatch(4)
	for _, request := range requests[1:] {
		worker.requests <- request
	}
	batch, ok := worker.collectBatch(requests[0])
	require.True(t, ok)
	require.Equal(t, requests[:3], batch)
	require.Nil(t, worker.timer, "backlogged workers must bypass window timer allocation")
	select {
	case remaining := <-worker.requests:
		require.Equal(t, requests[3], remaining)
	default:
		t.Fatal("backlog disappeared")
	}
}

type controlledAck struct {
	nats.PubAckFuture
	ack    chan *nats.PubAck
	reject chan error
}

func (a controlledAck) Ok() <-chan *nats.PubAck { return a.ack }
func (a controlledAck) Err() <-chan error       { return a.reject }

func resolvedAck(err error) nats.PubAckFuture {
	result := controlledAck{ack: make(chan *nats.PubAck, 1), reject: make(chan error, 1)}
	if err != nil {
		result.reject <- err
	} else {
		result.ack <- &nats.PubAck{Stream: "DATA", Sequence: 1}
	}
	return result
}

func confirmationBatch(worker *publishBatchWorker, size int) ([]publishRequest, []chan error) {
	batch := stagedBatch(size)
	results := make([]chan error, size)
	for i := range batch {
		results[i] = make(chan error, 1)
		batch[i].sequence = worker.owner.markAccepted()
		batch[i].confirmed = results[i]
	}
	return batch, results
}

func TestAsyncLostAckDoesNotFailAcknowledgedNeighborsOrRenewTheDeadline(t *testing.T) {
	t.Setenv("NATS_PUBLISH_ACK_WAIT", "1s")
	synctest.Test(t, func(t *testing.T) {
		worker := newOverlapWorker()
		worker.futures = make(chan []nats.PubAckFuture, 1)
		denied := errors.New("denied")
		batch, results := confirmationBatch(worker, 5)
		futures := []nats.PubAckFuture{controlledAck{}, resolvedAck(nil), controlledAck{}, resolvedAck(denied), resolvedAck(nil)}
		started := time.Now()
		worker.finishAsync(batch, futures, nil)

		require.Equal(t, time.Second, time.Since(started), "one timeout budget for the whole cohort")
		want := []error{nats.ErrAsyncPublishTimeout, nil, nats.ErrAsyncPublishTimeout, denied, nil}
		for i, expected := range want {
			require.ErrorIs(t, <-results[i], expected, "publication %d", i)
		}
		require.NoError(t, worker.owner.Flush(context.Background()))
		returned := <-worker.futures
		require.Equal(t, make([]nats.PubAckFuture, len(futures)), returned[:len(futures)], "released storage must not retain payloads")
	})
}

func TestAsyncPartialSendKeepsIndependentConfirmationAndFlushResults(t *testing.T) {
	worker := newOverlapWorker()
	batch, results := confirmationBatch(worker, 4)
	rejected := errors.New("broker refusal")
	stopped := errors.New("connection closed")
	batch[1].confirmed = nil
	worker.finishAsync(batch, []nats.PubAckFuture{resolvedAck(nil), resolvedAck(rejected), resolvedAck(nil)}, stopped)
	for index, expected := range map[int]error{0: nil, 2: nil, 3: stopped} {
		require.ErrorIs(t, <-results[index], expected, "publication %d", index)
	}
	require.ErrorIs(t, worker.owner.Flush(t.Context()), rejected)
	require.NoError(t, worker.owner.Flush(t.Context()))
}

func TestAsyncStalledPrefixReleasesHealthyConfirmationsBeforeTimeout(t *testing.T) {
	t.Setenv("NATS_PUBLISH_ACK_WAIT", "1s")
	synctest.Test(t, func(t *testing.T) {
		worker := newOverlapWorker()
		batch, results := confirmationBatch(worker, 3)
		late := controlledAck{ack: make(chan *nats.PubAck, 1)}
		go worker.finishAsync(batch, []nats.PubAckFuture{late, resolvedAck(nil), resolvedAck(nil)}, nil)
		time.Sleep(2 * firstAckSweep)
		synctest.Wait()
		require.Empty(t, results[0])
		for _, result := range results[1:] {
			require.Len(t, result, 1)
			require.NoError(t, <-result)
		}
		late.ack <- &nats.PubAck{Sequence: 1}
		synctest.Wait()
		require.NoError(t, <-results[0])
		require.NoError(t, worker.owner.Flush(t.Context()))
	})
}

func TestQueuedPublishOnlyWaitsForRemainingWindow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, age := range []time.Duration{defaultPublishBatchWait / 2, 2 * defaultPublishBatchWait} {
			worker := newOverlapWorker()
			requests := stagedBatch(2)
			requests[0].setDispatchDeadline(t.Context(), time.Second)
			time.Sleep(age)
			worker.requests <- requests[1]
			started := time.Now()
			batch, ok := worker.collectBatch(requests[0])
			require.True(t, ok)
			require.Equal(t, requests, batch)
			require.Equal(t, max(0, worker.batchWait-age), time.Since(started))
		}
	})
}

func TestAsyncConfirmedPrefixDoesNotWaitForStalledNeighbor(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		worker := newOverlapWorker()
		batch, results := confirmationBatch(worker, 3)
		late := controlledAck{reject: make(chan error, 1)}
		go worker.finishAsync(batch, []nats.PubAckFuture{resolvedAck(nil), resolvedAck(nil), late}, nil)
		synctest.Wait()
		for _, result := range results[:2] {
			require.Len(t, result, 1)
			require.NoError(t, <-result)
		}
		require.Empty(t, results[2])
		require.EqualValues(t, 2, worker.owner.completed)
		denied := errors.New("broker refusal")
		late.reject <- denied
		synctest.Wait()
		require.ErrorIs(t, <-results[2], denied)
		require.NoError(t, worker.owner.Flush(t.Context()))
	})
}
