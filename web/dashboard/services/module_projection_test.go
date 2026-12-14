// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"context"
	"testing"

	"ItsBagelBot/internal/domain/invalidate"
	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/platform/edgepurge"
	"ItsBagelBot/web/dashboard/services"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func projectionServices(t *testing.T) (*services.Services, *nats.Conn) {
	t.Helper()
	nc := bustest.NATS(t)
	log := zap.NewNop()
	return &services.Services{
		Config:     services.Config{Subjects: services.Subjects{Modules: "modules", Commands: "commands", Projector: "projector"}},
		RPC:        rpc.NewClient(nc),
		Fabric:     fabric.New(4, "", nil, fabric.DashboardScopes()),
		Log:        log,
		EdgePurger: edgepurge.New(func(context.Context, string) (string, error) { return "", nil }, edgepurge.Zone{}, log),
	}, nc
}

func TestModuleWriteDoesNotCacheADelayedReply(t *testing.T) {
	for _, tc := range []struct {
		name       string
		projection string
		revision   int
		synced     bool
	}{
		{"newer accepted snapshot", `{"modules":[{"name":"queue","revision":3}]}`, 3, true},
		{"projection unavailable after commit", `{"error":"offline","code":"unavailable"}`, 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc, nc := projectionServices(t)
			fab := svc.Fabric
			writes := bustest.Respond(t, nc, "modules.patch", `{"rev":2,"modules":[{"name":"queue","revision":2}]}`)
			consoletest.NewReplies(nc).AnswerFunc(t, "projector.modules.replace", func([]byte) string {
				fab.Apply(bus.InvalidationMessage{Scope: invalidate.ScopeModules, BroadcasterID: "42"})
				return tc.projection
			})
			result, err := svc.PatchModule(t.Context(), services.ModulePatch{UserID: "42", Name: "queue", Partial: map[string]any{}})
			require.NoError(t, err)
			require.Equal(t, int32(1), writes.Load())
			want := services.ModulePatchResult{Rev: 2, Synced: tc.synced, Modules: []contract.ModuleView{{Name: "queue", Revision: tc.revision}}}
			require.Equal(t, want, result)

			key := fabric.Key[[]contract.ModuleView]{Prefix: "modules", Policy: fabric.PolicyProjected}
			latest := []contract.ModuleView{{Name: "queue", Revision: 4}}
			rows, err := fabric.Read(t.Context(), fab, key, "42", func(context.Context) ([]contract.ModuleView, error) { return latest, nil })
			require.NoError(t, err)
			require.Equal(t, latest, rows)
		})
	}
}

func TestCommandMutationCannotOverwriteANewerList(t *testing.T) {
	key := fabric.Key[[]contract.CommandView]{Prefix: "commands", Policy: fabric.PolicyProjected}
	target := contract.CommandView{Name: "hello", CommandID: 7, Revision: 1}
	for _, tc := range []struct {
		name        string
		newer       contract.CommandView
		duringWrite bool
	}{
		{"new revision", contract.CommandView{Name: "hello", CommandID: 7, Revision: 4}, false},
		{"reused name", contract.CommandView{Name: "hello", CommandID: 8, Revision: 1}, false},
		{"renamed again", contract.CommandView{Name: "goodbye", CommandID: 7, Revision: 4}, false},
		{"concurrent independent edit", contract.CommandView{Name: "other", CommandID: 9, Revision: 1}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc, nc := projectionServices(t)
			latest := []contract.CommandView{tc.newer}
			seed := latest
			if tc.duringWrite {
				seed = []contract.CommandView{target}
			}
			fabric.Commit(svc.Fabric, key, "42", seed)
			consoletest.NewReplies(nc).AnswerFunc(t, "commands.set_active", func([]byte) string {
				if tc.duringWrite {
					svc.Fabric.Apply(bus.InvalidationMessage{Scope: invalidate.ScopeCommands, BroadcasterID: "42"})
					fabric.Commit(svc.Fabric, key, "42", latest)
				}
				return `{"command":{"command_id":7,"name":"hello","revision":2,"is_active":true}}`
			})
			updated, err := svc.SetCommandActive(t.Context(), "42", target, true)
			require.NoError(t, err)
			require.Equal(t, 2, updated.Revision)
			rows, err := svc.ListCommands(t.Context(), "42")
			require.NoError(t, err)
			require.Equal(t, latest, rows)
		})
	}
}
