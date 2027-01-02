// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package gossiprpc_test

import (
	"testing"
	"time"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"github.com/stretchr/testify/assert"
)

func TestRoutePolicy(t *testing.T) {
	for _, tc := range []struct {
		name         string
		route        gossiprpc.Route
		timeout      time.Duration
		decodesError bool
	}{
		{"skip outlives its handler", gossiprpc.Route{Provider: gossiprpc.ProviderSpotify, Endpoint: gossiprpc.EndpointNext}, 17 * time.Second, true},
		{"player queue", gossiprpc.Route{Provider: gossiprpc.ProviderSpotify, Endpoint: gossiprpc.EndpointPlayerQueue}, 12 * time.Second, true},
		{"default", gossiprpc.Route{Provider: gossiprpc.ProviderMCSR, Endpoint: gossiprpc.EndpointUser}, 12 * time.Second, false},
	} {
		assert.Equal(t, tc.timeout, tc.route.CallTimeout(), tc.name)
		assert.Equal(t, tc.decodesError, tc.route.DecodesErrorReply(), tc.name)
	}
	assert.Equal(t, "rpc.gossip.mcsr.user", gossiprpc.Route{Provider: "mcsr", Endpoint: "user"}.Subject("rpc.gossip"))
}
