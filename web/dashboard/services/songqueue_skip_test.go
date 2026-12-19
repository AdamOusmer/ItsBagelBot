// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"testing"

	"ItsBagelBot/pkg/bus/bustest"

	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/services"
	"github.com/stretchr/testify/require"
)

func TestSpotifyNextDelegatesToGossip(t *testing.T) {
	nc := bustest.NATS(t)
	writes := bustest.Respond(t, nc, "t.spotify.next", `{"error":"playback changed","code":"queue_changed"}`, `{}`)
	svc := services.Services{RPC: rpc.NewClient(nc), Config: services.Config{Subjects: services.Subjects{Gossip: "t"}}}
	for _, code := range []string{"queue_changed", ""} {
		reply, err := svc.SpotifyNext(t.Context(), "42")
		require.NoError(t, err)
		require.Equal(t, code, reply.Code)
	}
	require.Equal(t, int32(2), writes.Load())
}
