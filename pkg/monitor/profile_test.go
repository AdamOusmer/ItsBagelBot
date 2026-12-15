// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package monitor_test

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"ItsBagelBot/pkg/monitor"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestProfilesFlushUnsampledPasses(t *testing.T) {
	core, logs := observer.New(zap.InfoLevel)
	stop := monitor.StartProfiles(zap.New(core))
	stage := monitor.NewStage("test.pass")
	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			for range 99 {
				stage.Observe(3*time.Microsecond, false)
			}
			stage.Observe(time.Second, true)
		})
	}
	group.Wait()
	stop()
	stop()
	records := logs.FilterField(zap.String("stage", stage.Name())).All()
	require.Len(t, records, 1)
	got := records[0].ContextMap()
	for key, want := range map[string]uint64{"count": 400, "non_ok": 4, "p50_upper_us": 4, "p95_upper_us": 4, "p99_upper_us": 4} {
		require.Equal(t, want, got[key], key)
	}
}

func TestRuntimeProfileReportsOneWindow(t *testing.T) {
	t.Setenv("PROFILE_HOTSPOTS", "false")
	synctest.Test(t, func(t *testing.T) {
		core, logs := observer.New(zap.InfoLevel)
		stop := monitor.StartProfiles(zap.New(core))
		synctest.Wait()
		time.Sleep(time.Minute)
		synctest.Wait()
		stop()
		entries := logs.FilterMessage("runtime profile").All()
		require.Len(t, entries, 1)
		for _, key := range []string{"live_bytes", "allocated_bytes", "gc_cycles", "goroutines", "gc_cpu_seconds", "busy_cpu_seconds"} {
			require.Contains(t, entries[0].ContextMap(), key)
		}
	})
}
