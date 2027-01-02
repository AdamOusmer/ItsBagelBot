// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"testing"

	"ItsBagelBot/app/gossip/internal/config"
	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/internal/testnats"
	"ItsBagelBot/internal/valkeytest"
	"ItsBagelBot/pkg/bus"

	"github.com/stretchr/testify/require"
)

func TestGossipProjectionUsesTheSharedInvalidationHub(t *testing.T) {
	vc := valkeytest.Client(t)
	nc := testnats.Connect(t)
	h := bus.NewInvalidations(nc, "cache.invalidate", nil)
	w := gossipWiring{cfg: &config.Config{FetchProjectionSubject: "rpc.test.fetches"}, nc: nc, vc: vc, invalidations: h}
	deps := buildDeps(w)
	t.Cleanup(deps.FetchDefs.(fetchDefSource).client.Close)
	store := projection.NewStore(vc)
	for _, target := range []string{"https://example.com/old", "https://example.com/new"} {
		require.NoError(t, store.SetFetches(t.Context(), 42, []projection.FetchView{{Name: "weather", URL: target, IsActive: true}}))
		require.NoError(t, h.Publish(invalidate.ScopeFetches, 42, "weather"))
		got, found, err := deps.FetchDefs.FetchDef(context.Background(), "42", "weather")
		require.NoError(t, err)
		require.True(t, found)
		require.Equal(t, target, got.URL)
	}
}
