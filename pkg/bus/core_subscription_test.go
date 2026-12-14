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
	sub        *CoreSubscription
	denials    atomic.Int64
	deliveries atomic.Int64
	ready      http.Handler
}

func startUsage(t *testing.T, srv *server.Server) *usageFixture {
	t.Helper()
	return connectUsage(t, srv, nil)
}

func connectUsage(t *testing.T, srv *server.Server, before func(*nats.Conn)) *usageFixture {
	t.Helper()
	f := new(usageFixture)
	nc, err := nats.Connect(srv.ClientURL(), nats.UserInfo("feed", "test"), nats.PermissionErrOnSubscribe(true),
		nats.ReconnectWait(50*time.Millisecond), nats.MaxReconnects(-1),
		nats.ErrorHandler(func(_ *nats.Conn, _ *nats.Subscription, err error) {
			if errors.Is(err, nats.ErrPermissionViolation) {
				f.denials.Add(1)
			}
		}))
	require.NoError(t, err)
	t.Cleanup(nc.Close)
	if before != nil {
		before(nc)
	}
	f.nc = nc
	f.sub, err = QueueSubscribeCore(t.Context(), CoreQueue{NC: nc, Subject: overlaysrpc.UsageSubject, Queue: overlaysrpc.UsageQueue}, func(subject string, body int) {
		if subject == overlaysrpc.UsageSubject && body == 7 {
			f.deliveries.Add(1)
		}
	})
	require.NoError(t, err)
	t.Cleanup(f.sub.Close)
	f.ready = health.NewSet("overlays", health.NATS("overlay_feed", nc), health.Bool("overlay_usage", f.sub.Ready)).Handler()
	return f
}

func (f *usageFixture) status(path string) int {
	response := httptest.NewRecorder()
	f.ready.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
	return response.Code
}

func (f *usageFixture) verifyDelivery(t *testing.T) {
	t.Helper()
	require.Eventually(t, f.sub.Ready, 5*time.Second, time.Millisecond)
	require.Equal(t, http.StatusOK, f.status("/readyz"))
	require.Equal(t, 1, f.nc.NumSubscriptions())
	count := f.deliveries.Load()
	require.NoError(t, f.nc.Publish(overlaysrpc.UsageSubject, []byte("7")))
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
	_, err := QueueSubscribeCore(t.Context(), CoreQueue{NC: nc, Subject: overlaysrpc.UsageSubject, Queue: overlaysrpc.UsageQueue}, func(string, int) {})
	require.ErrorContains(t, err, "permission reporting")
}

func TestCoreQueueRecoversFromSubscriptionLimit(t *testing.T) {
	opts := usageOptions(-1, overlaysrpc.UsageQueue)
	opts.MaxSubs = 1
	srv := usageBroker(t, opts)
	var filler *nats.Subscription
	f := connectUsage(t, srv, func(nc *nats.Conn) {
		var err error
		filler, err = nc.SubscribeSync("filler")
		require.NoError(t, err)
		require.NoError(t, nc.Flush())
	})
	require.Eventually(t, func() bool { return f.nc.Stats().Reconnects > 0 }, 5*time.Second, 10*time.Millisecond)
	require.Equal(t, http.StatusServiceUnavailable, f.status("/readyz"))
	require.NoError(t, filler.Unsubscribe())
	f.verifyDelivery(t)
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

func TestCoreQueueIgnoresDenialForOtherQueueOnSameSubject(t *testing.T) {
	srv := usageBroker(t, usageOptions(-1, overlaysrpc.UsageQueue))
	f := startUsage(t, srv)
	f.verifyDelivery(t)
	other, err := f.nc.QueueSubscribeSync(overlaysrpc.UsageSubject, "other")
	require.NoError(t, err)
	_, err = other.NextMsg(time.Second)
	require.ErrorIs(t, err, nats.ErrPermissionViolation)
	require.NoError(t, other.Unsubscribe())
	f.verifyDelivery(t)
	require.Zero(t, f.nc.Stats().Reconnects)
}
