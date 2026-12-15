// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package logger

import (
	"ItsBagelBot/pkg/monitor"
	"strings"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type privateCore struct{ zapcore.Core }

func (c privateCore) With(fields []zap.Field) zapcore.Core {
	return privateCore{c.Core.With(publicFields(fields))}
}

func (c privateCore) Check(entry zapcore.Entry, checked *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(entry.Level) {
		return checked.AddCore(entry, c)
	}
	return checked
}

func (c privateCore) Write(entry zapcore.Entry, fields []zap.Field) error {
	return c.Core.Write(entry, monitor.LinkedFields(publicFields(fields)))
}

func privacy(production bool) zap.Option {
	return zap.WrapCore(func(core zapcore.Core) zapcore.Core {
		safe := privateCore{core}
		if !production {
			return safe
		}
		return zapcore.NewSamplerWithOptions(safe, time.Second, 100, 100)
	})
}

func publicFields(fields []zap.Field) []zap.Field {
	for i, field := range fields {
		if publicField(field) {
			continue
		}
		out := make([]zap.Field, i, len(fields))
		copy(out, fields[:i])
		return filterFields(out, fields[i:])
	}
	return fields
}

func filterFields(out, fields []zap.Field) []zap.Field {
	for _, field := range fields {
		if publicField(field) {
			out = append(out, field)
			continue
		}
		if field.Type == zapcore.ErrorType {
			err, _ := field.Interface.(error)
			out = append(out, zap.String("error_class", monitor.ErrorClass(err)))
		}
	}
	return out
}

func publicField(f zap.Field) bool {
	switch f.Type {
	case zapcore.StringType:
		switch f.Key {
		case "profile_site", "trace.id", "span.id", "stage", "destination":
			return true
		}
	case zapcore.Int64Type, zapcore.Int32Type, zapcore.Int16Type, zapcore.Int8Type, zapcore.Uint64Type, zapcore.Uint32Type, zapcore.Uint16Type, zapcore.Uint8Type, zapcore.Float64Type, zapcore.Float32Type, zapcore.DurationType, zapcore.BoolType:
		return metricField(f.Key)
	}
	return false
}

func metricField(key string) bool {
	switch key {
	case "consumers", "routines", "cpu_ns", "heap_bytes", "flow_consume", "min_routines", "max_routines", "min_consumers", "max_consumers", "premium_reserve_percent",
		"special_users", "live_ttl", "provider_codes", "failed_providers", "queue_wait", "providers", "suppressed",
		"tebex_checkout_username_configured", "tebex_checkout_auth_configured",
		"count", "malformed_total", "unconfirmed_updates", "non_ok", "window", "p50_upper_us", "p95_upper_us", "p99_upper_us",
		"live_bytes", "allocated_bytes", "gc_cycles", "goroutines", "gc_cpu_seconds", "busy_cpu_seconds",
		"attempt", "attempts", "batch", "batch_size", "bytes", "capacity", "duration", "elapsed", "elapsed_ms",
		"failed", "failures", "inflight", "latency", "latency_ms", "pending", "processed", "queued", "queue_ms",
		"remaining", "retries", "retry_in", "retry_after", "size", "spans", "status", "status_code", "success",
		"timeout", "total", "wait", "workers", "dropped", "lag", "lag_ms", "delay", "backoff", "age", "errors", "limit", "loaded":
		return true
	}
	return projectionMetric(key)
}

func projectionMetric(key string) bool {
	for _, suffix := range []string{"_entries", "_capacity", "_capacity_bytes", "_estimated_bytes"} {
		name, ok := strings.CutSuffix(key, suffix)
		if !ok {
			continue
		}
		switch name {
		case "projection_users", "projection_modules", "projection_commands", "projection_fetches", "projection_automations", "projection_module_outages":
			return true
		}
	}
	return false
}
