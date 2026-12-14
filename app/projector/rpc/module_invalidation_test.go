// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"testing"

	"ItsBagelBot/internal/domain/invalidate"
	projectorrpc "ItsBagelBot/internal/domain/rpc/projector"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/cache"

	"github.com/stretchr/testify/require"
)

func TestModuleReplaceInvalidatesBeforeReadback(t *testing.T) {
	store := projection.NewStore(moduleTestValkey(t))
	h := bus.NewInvalidations(nil, "", nil)
	d := Dashboard{store: store, invalidations: h}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var committed int
	h.Watch(invalidate.ScopeModules, func(e cache.Event) {
		rows, _, err := store.GetModulesPrimary(t.Context(), e.ID)
		require.NoError(t, err)
		committed = rows["queue"].Revision
		cancel()
	})
	reply := d.handleModulesReplace(ctx, projectorrpc.DashboardRequest{UserID: "42", Modules: []projection.ModuleView{{Name: "queue", Revision: 4}}})
	require.Equal(t, 4, committed)
	require.NotEmpty(t, reply.Error)
}

func TestModuleReplaceDoesNotAcknowledgeFailedInvalidation(t *testing.T) {
	nc := bustest.NATS(t)
	h := bus.NewInvalidations(nc, "cache", nil)
	nc.Close()
	store := projection.NewStore(moduleTestValkey(t))
	d := Dashboard{store: store, invalidations: h}
	reply := d.handleModulesReplace(t.Context(), projectorrpc.DashboardRequest{UserID: "42", Modules: []projection.ModuleView{{Name: "queue", Revision: 4}}})
	require.NotEmpty(t, reply.Error)
	rows, _, err := store.GetModulesPrimary(t.Context(), 42)
	require.NoError(t, err)
	require.Equal(t, 4, rows["queue"].Revision)
}
