// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDurableRebindRestoresDelivery(t *testing.T) {
	timing := deadlineTestTiming()
	nc, js := deadlineTestJetStream(t, timing.ackWait)
	sub, deliveries := deadlineTestSubscriber(t, nc, js, timing)
	fleet := &fleetSubscriber{subs: []Subscriber{sub}}
	info, err := js.ConsumerInfo("TEST", "worker")
	require.NoError(t, err)
	require.NoError(t, js.DeleteConsumer("TEST", "worker"))
	sub.mu.Lock()
	for binding := range sub.subs {
		_ = binding.Unsubscribe()
	}
	sub.mu.Unlock()
	require.Never(t, fleet.Healthy, 220*time.Millisecond, 10*time.Millisecond)
	_, err = js.AddConsumer("TEST", &info.Config)
	require.NoError(t, err)
	_, err = js.Publish("test.deadline", []byte("queued"))
	require.NoError(t, err)
	msg := receiveDeadlineMessage(t, deliveries, 3*time.Second)
	require.True(t, msg.Ack())
	require.Eventually(t, fleet.Healthy, time.Second, 10*time.Millisecond)
	require.NoError(t, sub.Close())
	_, open := <-deliveries
	require.False(t, open)
}
