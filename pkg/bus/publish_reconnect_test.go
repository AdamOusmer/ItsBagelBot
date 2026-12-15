// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
)

func offlinePublisher(t *testing.T) (Publisher, *server.Options) {
	t.Helper()
	t.Setenv("NATS_PUBLISH_CONNECTIONS", "1")
	t.Setenv("NATS_PUBLISH_ACK_WAIT", "2s")
	opts := &server.Options{
		Host: "127.0.0.1", Port: -1, NoLog: true, NoSigs: true,
		JetStream: true, JetStreamDomain: "hub", StoreDir: t.TempDir(),
	}
	srv := usageBroker(t, opts.Clone())
	opts.Port = srv.Addr().(*net.TCPAddr).Port
	pub := openPublisher(t, srv.ClientURL())
	js := jetStreamOf(t, srv.ClientURL())
	_, err := js.AddStream(&nats.StreamConfig{Name: DataStream.Name, Subjects: DataStream.Subjects, Storage: nats.FileStorage})
	require.NoError(t, err)
	srv.Shutdown()
	srv.WaitForShutdown()
	nc := pub.(*publisherPool).members[0].nc
	require.Eventually(t, nc.IsReconnecting, time.Second, time.Millisecond)
	return pub, opts
}

func TestPublisherReconnectSendsOnlyFreshQueuedWork(t *testing.T) {
	pub, opts := offlinePublisher(t)
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	expired, err := BeginConfirmed(ctx, pub, Publication{Subject: publishBurstSubject, ID: "expired", Payload: []byte("old")})
	require.NoError(t, err)
	fresh, err := BeginConfirmed(t.Context(), pub, Publication{Subject: publishBurstSubject, ID: "fresh", Payload: []byte("new")})
	require.NoError(t, err)
	require.ErrorIs(t, expired.Await(t.Context()), context.DeadlineExceeded)

	srv := usageBroker(t, opts)
	require.NoError(t, fresh.Await(t.Context()))
	require.NoError(t, flush(t, pub))
	js := jetStreamOf(t, srv.ClientURL())
	info, err := js.StreamInfo(DataStream.Name)
	require.NoError(t, err)
	require.EqualValues(t, 1, info.State.Msgs)
	msg, err := js.GetLastMsg(DataStream.Name, publishBurstSubject)
	require.NoError(t, err)
	require.Equal(t, "fresh", msg.Header.Get(messageIDHeader))
}

func TestPublisherReconnectReportsExpiredUnconfirmedWorkOnce(t *testing.T) {
	pub, _ := offlinePublisher(t)
	require.NoError(t, PublishRaw(t.Context(), pub, publishBurstSubject, []byte("old")))
	require.ErrorIs(t, flush(t, pub), context.DeadlineExceeded)
	require.NoError(t, flush(t, pub))
}
