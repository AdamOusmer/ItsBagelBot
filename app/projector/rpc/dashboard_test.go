// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/app/projector/hydration"
	"ItsBagelBot/internal/domain/event/data"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	rpcprojection "ItsBagelBot/internal/domain/rpc/projection"
	projectorrpc "ItsBagelBot/internal/domain/rpc/projector"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestDashboardRefusesMalformedUserIDAsInvalid(t *testing.T) {
	nc := bustest.NATS(t)
	require.NoError(t, SubscribeDashboard(bus.RPCWiring{NC: nc, Queue: "dashboard-invalid-id", Log: zap.NewNop()}, DashboardConfig{Prefix: "test.dashboard", CommandsTopic: "test.commands", ModulesTopic: "test.modules", Invalidations: bus.NewInvalidations(nil, "", nil)}))

	for _, verb := range []string{"commands.get", "modules.get", "modules.replace"} {
		for _, userID := range []string{"", "abc", "0"} {
			_, err := bus.RequestJSONTimeout[rpcprojection.CommandsReply](context.Background(), nc, "test.dashboard."+verb, projectorrpc.DashboardRequest{UserID: userID}, time.Second)

			var refusal bus.RPCReplyError
			require.ErrorAs(t, err, &refusal, "%s user_id %q", verb, userID)
			require.Equal(t, domainrpc.CodeInvalid, refusal.Code, "%s user_id %q", verb, userID)
		}
	}
}

func TestDashboardCommandFillPreservesConcurrentDelete(t *testing.T) {
	nc := bustest.NATS(t)
	store := projection.NewStore(moduleTestValkey(t))
	ctx := t.Context()
	require.NoError(t, store.SetUser(ctx, 42, projection.UserProjection{Status: "free"}))
	require.NoError(t, store.SetModules(ctx, 42, nil))
	cfg := DashboardConfig{Store: store, Prefix: "dashboard", CommandsTopic: "commands", ModulesTopic: "modules",
		Hydrator: hydration.New(store, nc, projection.Subjects{}, time.Minute, time.Hour, 1, zap.NewNop())}
	require.NoError(t, SubscribeDashboard(bus.RPCWiring{NC: nc, Queue: "test", Log: zap.NewNop()}, cfg))
	_, err := nc.Subscribe(cfg.CommandsTopic, func(m *nats.Msg) {
		deleted := data.CommandChangedDTO{UserID: 42, CommandID: 1, Name: "gone", Revision: 2, ChangeID: 2, Deleted: true}
		if _, err := store.SetCommand(ctx, deleted); err != nil {
			t.Errorf("delete during fill: %v", err)
		}
		_ = m.Respond([]byte(`{"change_id":1,"commands":[{"command_id":1,"revision":1,"name":"gone"},{"command_id":2,"revision":1,"name":"keep"}]}`))
	})
	require.NoError(t, err)
	for range 2 {
		reply, err := bus.RequestJSONTimeout[rpcprojection.CommandsReply](ctx, nc, "dashboard.commands.get", projectorrpc.DashboardRequest{UserID: "42"}, 2*time.Second)
		require.NoError(t, err)
		require.Equal(t, []projection.CommandView{{CommandID: 2, Revision: 1, Name: "keep"}}, reply.Commands)
	}
	_, err = nc.Request("dashboard.commands.replace", []byte("{}"), time.Second)
	require.ErrorIs(t, err, nats.ErrNoResponders)
}

type waitingCaller struct {
	context.Context
	joined chan struct{}
}

func (c waitingCaller) Done() <-chan struct{} {
	select {
	case c.joined <- struct{}{}:
	default:
	}
	return c.Context.Done()
}

func TestSharedCommandFillSurvivesFirstCallerCancellation(t *testing.T) {
	nc := bustest.NATS(t)
	store := projection.NewStore(moduleTestValkey(t))
	d := Dashboard{hydrator: hydration.New(store, nc, projection.Subjects{}, time.Minute, time.Hour, 1, zap.NewNop())}
	flight := sectionFlight[rpcprojection.CommandsReply, struct{}]{nc: nc, topic: "commands", pick: d.commandFill}
	requests, err := nc.SubscribeSync(flight.topic)
	require.NoError(t, err)
	req := projectorrpc.DashboardRequest{UserID: "42"}
	load := func(ctx context.Context, result chan string) {
		_, failure := flight.load(ctx, 42, req)
		result <- failure
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	first, second := make(chan string, 1), make(chan string, 1)
	go load(ctx, first)
	m, err := requests.NextMsg(time.Second)
	require.NoError(t, err)
	other := waitingCaller{t.Context(), make(chan struct{}, 1)}
	go load(other, second)
	select {
	case <-other.joined:
	case <-time.After(time.Second):
		t.Fatal("second caller did not join")
	}
	cancel()
	require.Equal(t, context.Canceled.Error(), <-first)
	require.NoError(t, m.Respond([]byte(`{"change_id":1,"commands":[{"command_id":1,"revision":1,"name":"keep"}]}`)))
	require.Empty(t, <-second)

	rows, ready, err := store.GetCommandsPrimary(t.Context(), 42)
	require.NoError(t, err)
	require.True(t, ready)
	require.Equal(t, []projection.CommandView{{CommandID: 1, Revision: 1, Name: "keep"}}, rows)
}
