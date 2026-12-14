// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/internal/testnats"
	"ItsBagelBot/pkg/health"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
)

func usageOptions(port int, queue string) *server.Options {
	return &server.Options{
		Host: "127.0.0.1", Port: port, NoLog: true, NoSigs: true,
		Users: []*server.User{{Username: "feed", Password: "test", Permissions: &server.Permissions{
			Subscribe: &server.SubjectPermission{Allow: []string{overlaysrpc.UsageSubject + " " + queue, "filler"}},
		}}},
	}
}

func usageBroker(t *testing.T, opts *server.Options) *server.Server {
	t.Helper()
	srv, err := server.NewServer(opts)
	require.NoError(t, err)
	srv.Start()
	t.Cleanup(func() { srv.Shutdown(); srv.WaitForShutdown() })
	require.True(t, srv.ReadyForConnections(5*time.Second))
	return srv
}

type usageFixture struct {
	nc         *nats.Conn
	pub        *nats.Conn
	sub        *CoreSubscription
	denials    atomic.Int64
	deliveries atomic.Int64
	ready      http.Handler
}

func startUsage(t *testing.T, srv *server.Server) *usageFixture {
	t.Helper()
	f := new(usageFixture)
	pub, err := nats.Connect(srv.ClientURL(), nats.UserInfo("feed", "test"), nats.PermissionErrOnSubscribe(true),
		nats.ReconnectWait(50*time.Millisecond), nats.ErrorHandler(func(*nats.Conn, *nats.Subscription, error) {}))
	require.NoError(t, err)
	t.Cleanup(pub.Close)
	f.pub = pub
	f.sub, err = QueueSubscribeCore(t.Context(), CoreQueue{
		Connect: f.connect, URL: srv.ClientURL(), Subject: overlaysrpc.UsageSubject, Queue: overlaysrpc.UsageQueue,
	}, func(subject string, body int) {
		if subject == overlaysrpc.UsageSubject && body == 7 {
			f.deliveries.Add(1)
		}
	})
	require.NoError(t, err)
	t.Cleanup(f.sub.Close)
	f.ready = health.NewSet("overlays", health.NATS("overlay_feed", pub), f.sub.Check("overlay_usage")).Handler()
	return f
}

func (f *usageFixture) connect(url string) (*nats.Conn, error) {
	nc, err := nats.Connect(url, nats.UserInfo("feed", "test"), nats.PermissionErrOnSubscribe(true),
		nats.ReconnectWait(50*time.Millisecond), nats.MaxReconnects(-1),
		nats.ErrorHandler(func(_ *nats.Conn, _ *nats.Subscription, err error) {
			if errors.Is(err, nats.ErrPermissionViolation) {
				f.denials.Add(1)
			}
		}))
	f.nc = nc
	return nc, err
}

func (f *usageFixture) status(path string) int {
	response := httptest.NewRecorder()
	f.ready.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
	return response.Code
}

func (f *usageFixture) verifyDelivery(t *testing.T) {
	t.Helper()
	require.Eventually(t, func() bool { return f.sub.Ready() && f.pub.IsConnected() }, 5*time.Second, time.Millisecond)
	require.Equal(t, http.StatusOK, f.status("/readyz"))
	require.Equal(t, 1, f.nc.NumSubscriptions())
	count := f.deliveries.Load()
	require.NoError(t, f.pub.Publish(overlaysrpc.UsageSubject, []byte("7")))
	require.Eventually(t, func() bool { return f.deliveries.Load() == count+1 }, time.Second, time.Millisecond)
}

func TestCoreQueueRecoversWhenQueuePermissionGrantedAndRevoked(t *testing.T) {
	srv := usageBroker(t, usageOptions(-1, "another-queue"))
	f := startUsage(t, srv)
	require.Eventually(t, func() bool { return f.denials.Load() >= 2 }, 5*time.Second, time.Millisecond)
	require.Zero(t, f.nc.Stats().OutMsgs)
	require.Equal(t, http.StatusServiceUnavailable, f.status("/readyz"))

	require.Equal(t, http.StatusOK, f.status("/healthz"))
	for range 2 {
		require.NoError(t, srv.ReloadOptions(usageOptions(-1, overlaysrpc.UsageQueue)))
		f.verifyDelivery(t)
		require.NoError(t, srv.ReloadOptions(usageOptions(-1, "another-queue")))
		require.Eventually(t, func() bool { return f.status("/readyz") == http.StatusServiceUnavailable }, 5*time.Second, 10*time.Millisecond)
	}
	f.sub.Close()
	require.Zero(t, f.nc.NumSubscriptions())
}

func TestCoreQueueRechecksPermissionAfterDisconnect(t *testing.T) {
	srv := usageBroker(t, usageOptions(-1, overlaysrpc.UsageQueue))
	port := srv.Addr().(*net.TCPAddr).Port
	f := startUsage(t, srv)
	f.verifyDelivery(t)
	srv.Shutdown()
	srv.WaitForShutdown()
	require.Eventually(t, f.nc.IsReconnecting, 5*time.Second, time.Millisecond)
	require.Equal(t, http.StatusServiceUnavailable, f.status("/readyz"))

	replacement := usageBroker(t, usageOptions(port, "another-queue"))
	require.Eventually(t, func() bool { return f.denials.Load() > 0 }, 5*time.Second, time.Millisecond)
	require.Equal(t, http.StatusServiceUnavailable, f.status("/readyz"))
	require.NoError(t, replacement.ReloadOptions(usageOptions(port, overlaysrpc.UsageQueue)))
	f.verifyDelivery(t)
	f.sub.Close()
	require.False(t, f.sub.Ready())
	require.Zero(t, f.nc.NumSubscriptions())
}

func TestCoreQueueRequiresSubscriptionPermissionErrors(t *testing.T) {
	nc := testnats.Connect(t)
	_, err := QueueSubscribeCore(t.Context(), CoreQueue{Connect: func(string) (*nats.Conn, error) { return nc, nil }}, func(string, int) {})
	require.ErrorContains(t, err, "permission reporting")
}

func TestCoreQueueSurvivesPublisherSubscriptionLimit(t *testing.T) {
	opts := usageOptions(-1, overlaysrpc.UsageQueue)
	opts.MaxSubs = 1
	f := startUsage(t, usageBroker(t, opts))
	f.verifyDelivery(t)

	filler, err := f.pub.SubscribeSync("filler")
	require.NoError(t, err)
	_, err = f.pub.SubscribeSync("filler")
	require.NoError(t, err)
	require.NoError(t, f.pub.Flush())
	require.ErrorIs(t, f.pub.LastError(), nats.ErrMaxSubscriptionsExceeded)

	denied, err := f.pub.QueueSubscribeSync(overlaysrpc.UsageSubject, "other")
	require.NoError(t, err)
	_, err = denied.NextMsg(time.Second)
	require.ErrorIs(t, err, nats.ErrPermissionViolation)

	f.verifyDelivery(t)
	require.NoError(t, f.pub.Publish("filler", nil))
	_, err = filler.NextMsg(time.Second)
	require.NoError(t, err)
	require.Zero(t, f.pub.Stats().Reconnects)
	require.Zero(t, f.nc.Stats().Reconnects)
}

func TestCoreQueueKeepsDeliveryAcrossAllowedReconnects(t *testing.T) {
	srv := usageBroker(t, usageOptions(-1, overlaysrpc.UsageQueue))
	f := startUsage(t, srv)
	f.verifyDelivery(t)
	for range 2 {
		before := f.nc.Stats().Reconnects
		require.NoError(t, f.nc.ForceReconnect())
		require.Eventually(t, func() bool { return f.nc.Stats().Reconnects > before }, 5*time.Second, time.Millisecond)
		f.verifyDelivery(t)
	}
	f.nc.Close()
	select {
	case <-f.sub.Done():
		require.False(t, f.sub.Ready())
	case <-time.After(time.Second):
		t.Fatal("subscription did not stop after permanent connection close")
	}
}

func TestCoreQueueStopsWhileDisconnected(t *testing.T) {
	srv := usageBroker(t, usageOptions(-1, overlaysrpc.UsageQueue))
	f := startUsage(t, srv)
	f.verifyDelivery(t)
	srv.Shutdown()
	srv.WaitForShutdown()
	require.Eventually(t, f.nc.IsReconnecting, time.Second, time.Millisecond)
	f.sub.Close()
	require.True(t, f.nc.IsClosed())
	require.False(t, f.sub.Ready())
}

func TestCoreQueueDeliversBufferedMessagesAcrossReconnect(t *testing.T) {
	srv := usageBroker(t, usageOptions(-1, overlaysrpc.UsageQueue))
	pub, err := nats.Connect(srv.ClientURL(), nats.UserInfo("feed", "test"))
	require.NoError(t, err)
	defer pub.Close()
	deliveries := make(chan int)
	f := new(usageFixture)
	sub, err := QueueSubscribeCore(t.Context(), CoreQueue{
		URL: pub.ConnectedUrl(), Connect: f.connect, Subject: overlaysrpc.UsageSubject, Queue: overlaysrpc.UsageQueue,
	}, func(_ string, body int) {
		f.deliveries.Add(1)
		select {
		case deliveries <- body:
		case <-t.Context().Done():
		}
	})
	require.NoError(t, err)
	t.Cleanup(sub.Close)
	require.Eventually(t, sub.Ready, time.Second, time.Millisecond)
	for _, body := range []string{"1", "2"} {
		require.NoError(t, pub.Publish(overlaysrpc.UsageSubject, []byte(body)))
	}
	require.Eventually(t, func() bool {
		return f.deliveries.Load() == 1 && f.nc.Stats().InMsgs == 2
	}, time.Second, time.Millisecond)
	require.NoError(t, f.nc.ForceReconnect())
	require.Eventually(t, func() bool { return f.nc.IsConnected() && f.nc.Stats().Reconnects > 0 }, 3*time.Second, time.Millisecond)
	require.False(t, sub.Ready())
	verifyBufferedDeliveries(t, deliveries)
	require.Eventually(t, sub.Ready, time.Second, time.Millisecond)
}

func verifyBufferedDeliveries(t *testing.T, deliveries <-chan int) {
	t.Helper()
	for _, want := range []int{1, 2} {
		select {
		case got := <-deliveries:
			require.Equal(t, want, got)
		case <-time.After(time.Second):
			t.Fatal("lost buffered delivery across reconnect")
		}
	}
}
