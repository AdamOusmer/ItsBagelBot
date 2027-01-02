// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spans

import (
	"context"
	"log/slog"
	"path/filepath"
	"runtime"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

type privateLogs struct{ slog.Handler }

func (h privateLogs) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h privateLogs) WithGroup(string) slog.Handler      { return h }

func (h privateLogs) Handle(ctx context.Context, record slog.Record) error {
	out := slog.NewRecord(record.Time, record.Level, "console framework", record.PC)
	addRequestContext(ctx, &out)
	if record.PC != 0 {
		frame, _ := runtime.CallersFrames([]uintptr{record.PC}).Next()
		out.AddAttrs(slog.String("source", filepath.Base(frame.File)), slog.Int("line", frame.Line), slog.String("operation", frame.Function))
	}
	record.Attrs(func(a slog.Attr) bool {
		switch a.Key {
		case "status", "duration_ms":
			out.Message = "HTTP request"
		case "spans":
			out.Message = "trace export failed"
		default:
			return true
		}
		if a.Value.Kind() == slog.KindInt64 || a.Value.Kind() == slog.KindFloat64 {
			out.AddAttrs(a)
		}
		return true
	})
	sc := trace.SpanContextFromContext(ctx)
	return h.Handler.Handle(trace.ContextWithSpanContext(context.Background(), sc), out)
}

func addRequestContext(ctx context.Context, out *slog.Record) {
	span, ok := trace.SpanFromContext(ctx).(sdktrace.ReadOnlySpan)
	if !ok || span.SpanKind() != trace.SpanKindServer {
		return
	}
	for _, attr := range span.Attributes() {
		if !permitted(trace.SpanKindServer, attr) {
			continue
		}
		switch attr.Key {
		case "route.id", "http.request.method":
			out.AddAttrs(slog.String(string(attr.Key), attr.Value.AsString()))
		}
	}
}
