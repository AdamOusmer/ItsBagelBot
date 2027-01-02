// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	jsapi "github.com/nats-io/nats.go/jetstream"
	"github.com/stretchr/testify/require"
)

func TestPushLaneResumesWhileAHandlerIsStillHeld(t *testing.T) {
	forPushStreams(t, func(t *testing.T, f pushFixture) {
		t.Setenv("NATS_PULL_ACK_WAIT", "3s")
		_, inbox := f.open(t)
		f.publishIDs(t, 0, 5)
		held := receive(t, inbox)
		time.Sleep(2 * time.Second)
		var handled atomic.Int64
		go func() {
			for m := range inbox {
				handled.Add(1)
				m.Ack()
			}
		}()
		f.publishIDs(t, 5, 25)
		require.Eventually(t, func() bool { return handled.Load() >= 20 }, 8*time.Second, 25*time.Millisecond)
		held.Ack()
	})
}

func TestPushLaneFlowCreditFollowsHandoff(t *testing.T) {
	forPushStreams(t, func(t *testing.T, f pushFixture) {
		t.Setenv("NATS_PULL_ACK_WAIT", "12s")
		member, inbox := f.open(t)
		lane := f.pushMember(member)
		for i := range 2 {
			f.publishIDs(t, i, i+1)
			require.Eventually(t, func() bool {
				lane.mu.Lock()
				defer lane.mu.Unlock()
				return lane.head.wire != nil
			}, 2*time.Second, 10*time.Millisecond)

			replies := f.requestCredit(t, lane.desired.DeliverSubject, i == 0)
			_, err := replies.NextMsg(100 * time.Millisecond)
			require.ErrorIs(t, err, nats.ErrTimeout)
			first := receive(t, inbox)
			reply, err := replies.NextMsg(time.Second)
			require.NoError(t, err)
			require.Empty(t, reply.Data)
			first.Ack()
			f.awaitEmpty(t)
		}
	})
}

func (f pushFixture) requestCredit(t *testing.T, subject string, withControl bool) *nats.Subscription {
	t.Helper()
	reply := nats.NewInbox()
	sub, err := f.nc.SubscribeSync(reply)
	require.NoError(t, err)
	t.Cleanup(func() { _ = sub.Unsubscribe() })
	if withControl {
		control := nats.NewMsg(subject)
		control.Header.Set(statusHeader, controlStatus)
		control.Reply = reply
		require.NoError(t, f.nc.PublishMsg(control))
	}
	heartbeat := nats.NewMsg(subject)
	heartbeat.Header.Set(statusHeader, controlStatus)
	heartbeat.Header.Set(consumerStalledHeader, reply)
	require.NoError(t, f.nc.PublishMsg(heartbeat))
	require.NoError(t, f.nc.Flush())
	return sub
}

func TestPushInspectionDefersFaultRecoveryUntilDrainFinishes(t *testing.T) {
	s := &pullSubscriber{}
	lane := newPushLane(s)
	s.push = lane
	lane.head = pushQueued{wire: &pushWire{}}
	info := &jsapi.ConsumerInfo{NumPending: 1}
	require.False(t, lane.noProgress(info))
	lane.shedding = true
	lane.done = make(chan struct{})
	close(lane.interrupt)
	lane.fault.Store(true)
	binding := &hotLaneBinding{pullSubscriber: s}
	binding.inspectQueue()
	binding.inspectPush(info)
	require.True(t, lane.fault.Load())
	lane.head = pushQueued{}
	close(lane.done)
	require.NoError(t, lane.inspectQueue())
	require.True(t, lane.needsSubscription())
	select {
	case <-lane.interrupt:
		t.Fatal("the next shed would close an already closed interrupt")
	default:
	}
}

func TestPushQueuePressureBeforeHandoff(t *testing.T) {
	forPushStreams(t, func(t *testing.T, f pushFixture) {
		t.Setenv("NATS_PULL_ACK_WAIT", "30s")
		member, inbox := f.open(t)
		lane := f.pushMember(member)
		f.publishIDs(t, 0, 48)
		require.Eventually(t, func() bool {
			return lane.sampleQueue().depth == 48
		}, 2*time.Second, 10*time.Millisecond)
		replies := f.requestCredit(t, lane.desired.DeliverSubject, true)
		peak := pendingPushStorage(t, lane, 48)
		verifyPushPressure(t, lane, 48)

		ackIDs(t, inbox, 0, 46)
		remaining := pendingPushStorage(t, lane, 2)
		verifyPushPressure(t, lane, 2)
		require.Less(t, remaining, peak)
		_, err := replies.NextMsg(50 * time.Millisecond)
		require.ErrorIs(t, err, nats.ErrTimeout)
		ackIDs(t, inbox, 46, 48)
		_, err = replies.NextMsg(time.Second)
		require.NoError(t, err)
		f.awaitEmpty(t)
		require.Eventually(t, func() bool {
			return lane.sampleQueue() == (pushQueueSample{})
		}, time.Second, 10*time.Millisecond)
	})
}

func pendingPushStorage(t *testing.T, lane *pushLane, depth int) int {
	t.Helper()
	var capacity int
	require.Eventually(t, func() bool {
		sample := lane.sampleQueue()
		lane.mu.Lock()
		defer lane.mu.Unlock()
		capacity = cap(lane.queue)
		return sample.depth == depth && lane.controls != 0
	}, 2*time.Second, 10*time.Millisecond)
	return capacity
}

func verifyPushPressure(t *testing.T, lane *pushLane, depth int) {
	t.Helper()
	stats := consumeTelemetry.register(nil, lane.subject, consumeNRSampleRate)
	stats.drain()
	lane.refreshPending()
	params, _ := stats.drain()
	require.Equal(t, [2]any{float64(0), float64(depth)}, [2]any{params["processed"], params["push_queue_depth.max"]})
	require.Greater(t, params["push_queue_bytes.max"], float64(depth))
	require.Greater(t, params["push_queue_oldest_ms.max"], float64(0))
}
