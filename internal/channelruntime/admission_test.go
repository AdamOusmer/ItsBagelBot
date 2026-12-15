// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package channelruntime

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/lifecycle"
	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/internal/testnats"
	"ItsBagelBot/internal/valkeytest"
	"ItsBagelBot/pkg/codec"
	"github.com/nats-io/nats.go"

	"github.com/stretchr/testify/require"
	"github.com/valkey-io/valkey-go"
)

type admissionGate struct {
	valkey.Client
	server *valkeytest.Server
	client *Client
	reads  atomic.Int32
	seen   chan chan struct{}
	stop   <-chan struct{}
}

func newAdmissionGate(t *testing.T) *admissionGate {
	server := valkeytest.New(t)
	gate := &admissionGate{Client: server.Client(), server: server, seen: make(chan chan struct{}), stop: t.Context().Done()}
	gate.client = NewClient(projection.NewStore(gate), nil, "test.owner")
	gate.setBan("0")
	return gate
}

func (g *admissionGate) setBan(value string) {
	g.server.With(func(s *valkeytest.Server) {
		s.Hashes["settings:7"] = map[string]string{"status": "paid", "banned": value, "lifecycle": `{"owned_subscriptions":["a"],"retractions":[{"incident_id":"first"}]}`}
		s.Hashes["settings:8"] = map[string]string{"status": "free", "lifecycle": "{}"}
	})
}

func (g *admissionGate) Do(ctx context.Context, cmd valkey.Completed) valkey.ValkeyResult {
	args := cmd.Commands()
	gated := args[0] == "HMGET" && args[1] == "settings:7"
	result := g.Client.Do(ctx, cmd)
	if !gated {
		return result
	}
	g.reads.Add(1)
	release := make(chan struct{})
	select {
	case g.seen <- release:
	case <-g.stop:
		return result
	}
	select {
	case <-release:
	case <-ctx.Done():
	case <-g.stop:
	}
	return result
}

func (g *admissionGate) waitRead(t *testing.T) chan struct{} {
	t.Helper()
	select {
	case release := <-g.seen:
		return release
	case <-time.After(3 * time.Second):
		t.Fatal("primary read did not start")
	}
	return nil
}

func (g *admissionGate) waitQueue(t *testing.T, n int) {
	t.Helper()
	require.Eventually(t, func() bool {
		g.client.mu.Lock()
		defer g.client.mu.Unlock()
		batch := g.client.pending[7]
		return batch != nil && batch.waiters == n
	}, 3*time.Second, time.Millisecond)
}

type admissionResult struct {
	snapshot Snapshot
	err      error
}

func (g *admissionGate) get(ctx context.Context) <-chan admissionResult {
	done := make(chan admissionResult, 1)
	go func() {
		current, err := g.client.Get(ctx, 7)
		done <- admissionResult{current, err}
	}()
	return done
}

func receiveAdmission(t *testing.T, done <-chan admissionResult) admissionResult {
	t.Helper()
	select {
	case result := <-done:
		return result
	case <-time.After(3 * time.Second):
		t.Fatal("admission did not finish")
	}
	return admissionResult{}
}

func checkBan(t *testing.T, done <-chan admissionResult, banned bool) Snapshot {
	t.Helper()
	got := receiveAdmission(t, done)
	require.NoError(t, got.err)
	require.Equal(t, banned, got.snapshot.ServiceBanned)
	return got.snapshot
}

func TestAdmissionOnlySharesReadsThatHaveNotStarted(t *testing.T) {
	g := newAdmissionGate(t)
	ctx := t.Context()
	first := g.get(ctx)
	release := g.waitRead(t)
	g.setBan("1")
	a, b := g.get(ctx), g.get(ctx)
	g.waitQueue(t, 2)
	close(release)
	checkBan(t, first, false)
	release = g.waitRead(t)
	g.setBan("0")
	later := g.get(ctx)
	g.waitQueue(t, 1)
	close(release)
	left := checkBan(t, a, true)
	right := checkBan(t, b, true)
	left.State.OwnedSubscriptions[0] = "changed"
	left.State.Retractions[0].IncidentID = "changed"
	require.Equal(t, "a", right.State.OwnedSubscriptions[0])
	require.Equal(t, "first", right.State.Retractions[0].IncidentID)
	close(g.waitRead(t))
	checkBan(t, later, false)
	require.EqualValues(t, 3, g.reads.Load())
}

func TestAdmissionCancellationIsPerCaller(t *testing.T) {
	g := newAdmissionGate(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	leader, stop := context.WithCancel(t.Context())
	defer stop()
	first := g.get(leader)
	g.waitRead(t)
	canceled, live := g.get(ctx), g.get(t.Context())
	g.waitQueue(t, 2)
	stop()
	require.ErrorIs(t, receiveAdmission(t, first).err, context.Canceled)
	release := g.waitRead(t)
	cancel()
	require.ErrorIs(t, receiveAdmission(t, canceled).err, context.Canceled)
	other, err := g.client.Get(t.Context(), 8)
	require.NoError(t, err)
	require.True(t, other.Registered)
	close(release)
	checkBan(t, live, false)
}

func TestAdmissionAbandonedQueueSkipsRead(t *testing.T) {
	g := newAdmissionGate(t)
	first := g.get(t.Context())
	release := g.waitRead(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	waiting := g.get(ctx)
	g.waitQueue(t, 1)
	cancel()
	require.ErrorIs(t, receiveAdmission(t, waiting).err, context.Canceled)
	close(release)
	checkBan(t, first, false)
	g.client.mu.Lock()
	defer g.client.mu.Unlock()
	require.Empty(t, g.client.pending)
	require.EqualValues(t, 1, g.reads.Load())
}

func TestAdmissionReleasesChannelAfterReadPanic(t *testing.T) {
	g := newAdmissionGate(t)
	store := g.client.store
	g.client.store = nil
	require.Panics(t, func() { _, _ = g.client.Get(t.Context(), 7) })
	g.client.store = store
	done := g.get(t.Context())
	close(g.waitRead(t))
	checkBan(t, done, false)
}

type admissionReads struct {
	valkey.Client
	count atomic.Int64
}

func (c *admissionReads) Do(ctx context.Context, cmd valkey.Completed) valkey.ValkeyResult {
	if cmd.Commands()[0] == "HMGET" {
		c.count.Add(1)
	}
	return c.Client.Do(ctx, cmd)
}

func TestOwnerHydrationAcceptedWriteDoesNotReadBack(t *testing.T) {
	vk := &admissionReads{Client: valkeytest.Spawn(t)}
	nc := testnats.Connect(t)
	active := lifecycle.State{Version: 1, DesiredEnabled: true, RuntimeState: lifecycle.Active, ChatRestriction: lifecycle.RestrictionNone, GrantHealth: lifecycle.GrantHealthy}
	body, err := codec.Marshal(contract.UserReply{UserID: "42", AccountCreatedAt: 101, StateRevision: 1, Status: "paid", IsActive: true, Banned: true, Lifecycle: &active})
	require.NoError(t, err)
	_, err = nc.Subscribe("test.owner", func(msg *nats.Msg) { _ = msg.Respond(body) })
	require.NoError(t, err)
	require.NoError(t, nc.Flush())
	c := NewClient(projection.NewStore(vk), nc, "test.owner")
	for i := 1; i <= 2; i++ {
		got, err := c.Get(t.Context(), 42)
		require.NoError(t, err)
		require.Equal(t, Snapshot{Registered: true, ServiceBanned: true, AccountCreatedAt: 101, State: active}, got)
		require.EqualValues(t, i, vk.count.Load())
	}
}
