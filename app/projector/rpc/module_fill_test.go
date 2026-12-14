// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"testing"
	"time"

	"ItsBagelBot/app/projector/hydration"
	rpcprojection "ItsBagelBot/internal/domain/rpc/projection"
	projectorrpc "ItsBagelBot/internal/domain/rpc/projector"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestModuleColdReadPreservesConcurrentEvents(t *testing.T) {
	for _, tc := range []struct {
		name           string
		event          projection.ModuleView
		snapshot       string
		changedAccount bool
	}{
		{"concurrent toggle", projection.ModuleView{Name: "queue", Revision: 5, IsEnabled: true}, `{"modules":[{"name":"queue","revision":3},{"name":"greet","revision":1}]}`, false},
		{"different accounts", projection.ModuleView{Name: "loyalty", Revision: 1, AccountCreatedAt: 200}, `{"modules":[{"name":"loyalty","account_created_at":100,"revision":9},{"name":"greet","revision":1}]}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reply, err := readDuringModuleEvent(t, tc.event, tc.snapshot)
			if tc.changedAccount {
				require.Error(t, err)
				require.Empty(t, reply.Modules)
				return
			}
			require.NoError(t, err)
			require.ElementsMatch(t, []projection.ModuleView{tc.event, {Name: "greet", Revision: 1}}, reply.Modules)
		})
	}
}

func readDuringModuleEvent(t *testing.T, event projection.ModuleView, snapshot string) (rpcprojection.ModulesReply, error) {
	t.Helper()
	nc := bustest.NATS(t)
	store := projection.NewStore(moduleTestValkey(t))
	ctx := t.Context()
	require.NoError(t, store.SetUser(ctx, 42, projection.UserProjection{Status: "free", AccountCreatedAt: 200}))
	require.NoError(t, store.SetCommandsWithTTL(ctx, 42, rpcprojection.CommandsReply{}, time.Minute))

	cfg := DashboardConfig{Store: store, Prefix: "dashboard", ModulesTopic: "modules", CommandsTopic: "commands", Invalidations: bus.NewInvalidations(nc, "cache", nil),
		Hydrator: hydration.New(store, nc, projection.Subjects{}, time.Minute, time.Hour, 1, zap.NewNop())}
	require.NoError(t, SubscribeDashboard(bus.RPCWiring{NC: nc, Queue: "test", Log: zap.NewNop()}, cfg))
	_, err := nc.Subscribe(cfg.ModulesTopic, func(m *nats.Msg) {
		if err := store.SetModule(ctx, 42, event); err != nil {
			t.Errorf("project concurrent update: %v", err)
		}
		_ = m.Respond([]byte(snapshot))
	})
	require.NoError(t, err)
	return bus.RequestJSONTimeout[rpcprojection.ModulesReply](ctx, nc, "dashboard.modules.get", projectorrpc.DashboardRequest{UserID: "42"}, 2*time.Second)
}
