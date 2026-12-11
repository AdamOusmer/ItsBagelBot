// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestHubLaneAliasesRoundTrip(t *testing.T) {
	f := newBusFixture(t)
	hub, err := newHub(f.nc)
	require.NoError(t, err)
	hub.aliasReplicas = 1
	ctx := t.Context()
	require.NoError(t, hub.EnsureLaneAliasStore(ctx))

	cases := []struct {
		name  string
		key   string
		alias string
		want  map[string]string
	}{
		{"set", "S.c1", "Front door", map[string]string{"S.c1": "Front door"}},
		{"second key", "S.c2", "Back door", map[string]string{"S.c1": "Front door", "S.c2": "Back door"}},
		{"empty alias deletes", "S.c1", "", map[string]string{"S.c2": "Back door"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.NoError(t, hub.SetLaneAlias(ctx, c.key, c.alias))
			got, err := hub.LaneAliases(ctx)
			require.NoError(t, err)
			require.Equal(t, c.want, got)
		})
	}
}

func TestHubStatusReplayAndSubscribe(t *testing.T) {
	f := newBusFixture(t)
	hub, err := newHub(f.nc)
	require.NoError(t, err)
	prefix := "twitch.ingress.status"
	since := time.Now().Add(-time.Minute)
	live := make(chan StatusMessage, 1)
	subscription, err := hub.SubscribeStatus(prefix, func(message StatusMessage) { live <- message })
	require.NoError(t, err)
	require.True(t, subscription.Active())
	defer subscription.Stop()
	require.NoError(t, hub.FlushStatus(t.Context()))
	require.NoError(t, f.nc.Publish(prefix+".shard.up", []byte("ready")))
	require.NoError(t, f.nc.Flush())

	select {
	case message := <-live:
		require.Equal(t, prefix+".shard.up", message.Subject)
	case <-time.After(2 * time.Second):
		t.Fatal("no live status message")
	}
	replay, err := hub.ReplayStatus(t.Context(), prefix, since)
	require.NoError(t, err)
	require.Len(t, replay, 1)
	require.Equal(t, "ready", string(replay[0].Data))
}
