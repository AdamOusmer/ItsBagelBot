// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
)

func TestDurableRecoversAfterSubscriptionPermissionChange(t *testing.T) {
	dir := t.TempDir()
	options := func(queue string) *server.Options {
		opts := usageOptions(-1, queue)
		opts.JetStream, opts.StoreDir = true, dir
		opts.Users[0].Permissions.Subscribe.Allow = []string{"_INBOX.>", "test.delivery " + queue}
		return opts
	}
	srv := usageBroker(t, options("other"))
	var denials atomic.Uint64
	nc, err := nats.Connect(srv.ClientURL(), nats.UserInfo("feed", "test"),
		nats.ErrorHandler(func(_ *nats.Conn, _ *nats.Subscription, err error) {
			if errors.Is(err, nats.ErrPermissionViolation) {
				denials.Add(1)
			}
		}))
	require.NoError(t, err)
	t.Cleanup(nc.Close)
	js, err := nc.JetStream()
	require.NoError(t, err)
	_, err = js.AddStream(&nats.StreamConfig{Name: "TEST", Subjects: []string{"test.deadline"}, Storage: nats.MemoryStorage})
	require.NoError(t, err)
	_, err = js.AddConsumer("TEST", &nats.ConsumerConfig{Durable: "worker", DeliverGroup: "worker", DeliverSubject: "test.delivery", AckPolicy: nats.AckExplicitPolicy})
	require.NoError(t, err)
	sub, deliveries := deadlineTestSubscriber(t, nc, js, deadlineTestTiming())
	for cycle := range 2 {
		if cycle > 0 {
			require.NoError(t, srv.ReloadOptions(options("other")))
		}
		require.Eventually(t, func() bool { return denials.Load() >= uint64(2*cycle+2) }, 5*time.Second, 10*time.Millisecond)
		require.Never(t, sub.Healthy, 100*time.Millisecond, time.Millisecond)
		require.NoError(t, srv.ReloadOptions(options("worker")))
		require.Eventually(t, sub.Healthy, 5*time.Second, 10*time.Millisecond)
		_, err = js.Publish("test.deadline", []byte("fresh"))
		require.NoError(t, err)
		msg := receiveDeadlineMessage(t, deliveries, 2*time.Second)
		require.True(t, msg.Ack())
	}
	require.NoError(t, sub.Close())
	require.False(t, sub.Healthy())
}
