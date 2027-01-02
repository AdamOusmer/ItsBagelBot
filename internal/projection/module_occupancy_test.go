// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package projection

import (
	"strings"
	"testing"
	"time"

	"ItsBagelBot/internal/valkeytest"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestModuleCacheAccountsForRetainedConfigs(t *testing.T) {
	store, _ := newTestStore(t)
	cfg := []byte(`{"content":"` + strings.Repeat("a", 8192) + `"}`)
	require.NoError(t, store.SetModules(t.Context(), 42, []ModuleView{
		{Name: "timers", Configs: cfg}, {Name: "music", Configs: cfg},
	}))

	core, logs := observer.New(zap.InfoLevel)
	client := NewClient(Config{Store: store, TTL: time.Minute, Log: zap.New(core)})
	t.Cleanup(client.Close)
	views, err := client.Modules(t.Context(), 42)
	require.NoError(t, err)
	require.Len(t, views, 2)

	client.StartOccupancyLogger(t.Context(), 5*time.Millisecond)
	payload := int64(cap(views["timers"].Configs) + cap(views["music"].Configs))
	require.GreaterOrEqual(t, payload, int64(2*len(cfg)))
	require.Eventually(t, func() bool {
		entries := logs.TakeAll()
		if len(entries) == 0 {
			return false
		}
		fields := entries[len(entries)-1].ContextMap()
		used, _ := fields["projection_modules_estimated_bytes"].(int64)
		if used <= payload {
			return false
		}
		return fields["projection_modules_entries"] == int64(1) && fields["projection_modules_capacity_bytes"] == moduleCacheBytes
	}, time.Second, 5*time.Millisecond)
}

func TestNamedCacheOccupancyIncludesPayloads(t *testing.T) {
	store := NewStore(valkeytest.Spawn(t))
	payload := strings.Repeat("x", 8192)
	applyCommand(t, store, commandDTO(81, "hello", payload, "hi"))
	fetch := fetchDTO(81, "weather", false)
	fetch.JSONPath = []string{payload}
	require.NoError(t, store.SetFetch(t.Context(), fetch))
	core, logs := observer.New(zap.InfoLevel)
	c := NewClient(Config{Store: store, Log: zap.New(core)})
	t.Cleanup(c.Close)
	_, _, err := c.Command(t.Context(), 81, "hi")
	require.NoError(t, err)
	_, _, err = c.FetchDefs(t.Context(), 81, "weather")
	require.NoError(t, err)
	c.StartOccupancyLogger(t.Context(), 5*time.Millisecond)
	require.Eventually(t, func() bool {
		entries := logs.TakeAll()
		if len(entries) == 0 {
			return false
		}
		fields := entries[len(entries)-1].ContextMap()
		commands, _ := fields["projection_commands_estimated_bytes"].(int64)
		fetches, _ := fields["projection_fetches_estimated_bytes"].(int64)
		return min(commands, fetches) > int64(len(payload))
	}, time.Second, 5*time.Millisecond)
}
