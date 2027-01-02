// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package monitor

import (
	"math/bits"
	"runtime/metrics"
	"sync"
	"sync/atomic"
	"time"

	"ItsBagelBot/pkg/env"
	"go.uber.org/zap"
)

type Stage struct {
	name    string
	buckets [2][64]atomic.Uint64
}

var profiles sync.Map

func NewStage(name string) *Stage {
	value, _ := profiles.LoadOrStore(name, &Stage{name: name})
	return value.(*Stage)
}

func (s *Stage) Name() string { return s.name }

func (s *Stage) Observe(elapsed time.Duration, exceptional bool) {
	row := 0
	if exceptional {
		row = 1
	}
	s.buckets[row][bits.Len64(uint64(max(elapsed.Microseconds(), 0)))].Add(1)
}

type distribution struct {
	count, exceptional uint64
	bins               [64]uint64
}

func (s *Stage) drain() distribution {
	var d distribution
	for i := range d.bins {
		other := s.buckets[1][i].Swap(0)
		d.bins[i] = s.buckets[0][i].Swap(0) + other
		d.exceptional += other
		d.count += d.bins[i]
	}
	return d
}

func (d *distribution) upperUS(percent uint64) uint64 {
	var total uint64
	for i, n := range d.bins {
		total += n
		if total*100 >= d.count*percent {
			return 1 << i
		}
	}
	return 0
}

func reportStages(log *zap.Logger, window time.Duration) {
	profiles.Range(func(_, v any) bool {
		stage := v.(*Stage)
		d := stage.drain()
		if d.count != 0 {
			log.Info("stage profile", zap.String("stage", stage.name), zap.Duration("window", window),
				zap.Uint64("count", d.count), zap.Uint64("non_ok", d.exceptional),
				zap.Uint64("p50_upper_us", d.upperUS(50)), zap.Uint64("p95_upper_us", d.upperUS(95)), zap.Uint64("p99_upper_us", d.upperUS(99)))
			Resolve(nil).RecordCustomEvent("StageProfile", map[string]any{
				"stage": stage.name, "window": window.Seconds(), "count": d.count, "non_ok": d.exceptional,
				"p50_upper_us": d.upperUS(50), "p95_upper_us": d.upperUS(95), "p99_upper_us": d.upperUS(99),
			})
		}
		return true
	})
}

func runtimeSamples() []metrics.Sample {
	samples := []metrics.Sample{
		{Name: "/gc/heap/live:bytes"}, {Name: "/gc/heap/allocs:bytes"}, {Name: "/gc/cycles/total:gc-cycles"},
		{Name: "/sched/goroutines:goroutines"}, {Name: "/cpu/classes/gc/total:cpu-seconds"},
		{Name: "/cpu/classes/total:cpu-seconds"}, {Name: "/cpu/classes/idle:cpu-seconds"},
	}
	metrics.Read(samples)
	return samples
}

func reportRuntime(log *zap.Logger, prev, now []metrics.Sample, window time.Duration) {
	cpu := func(i int) float64 { return now[i].Value.Float64() - prev[i].Value.Float64() }
	log.Info("runtime profile", zap.Duration("window", window), zap.Uint64("live_bytes", now[0].Value.Uint64()),
		zap.Uint64("allocated_bytes", now[1].Value.Uint64()-prev[1].Value.Uint64()),
		zap.Uint64("gc_cycles", now[2].Value.Uint64()-prev[2].Value.Uint64()),
		zap.Uint64("goroutines", now[3].Value.Uint64()), zap.Float64("gc_cpu_seconds", cpu(4)),
		zap.Float64("busy_cpu_seconds", max(0, cpu(5)-cpu(6))))
}

func StartProfiles(log *zap.Logger) func() {
	stop, done := make(chan struct{}), make(chan struct{})
	captures := make(chan struct{})
	if env.GetBool("PROFILE_HOTSPOTS", false) {
		go captureLoop(log, stop, captures)
	} else {
		close(captures)
	}
	go func() {
		defer close(done)
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		prev, start := runtimeSamples(), time.Now()
		for {
			select {
			case <-stop:
				reportStages(log, time.Since(start))
				return
			case <-ticker.C:
				now, end := runtimeSamples(), time.Now()
				reportRuntime(log, prev, now, end.Sub(start))
				reportStages(log, end.Sub(start))
				prev, start = now, end
			}
		}
	}()
	return sync.OnceFunc(func() { close(stop); <-done; <-captures })
}
