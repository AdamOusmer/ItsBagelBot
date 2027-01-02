// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spans

import (
	"context"
	"log/slog"

	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

type privateExporter struct {
	sdktrace.SpanExporter
	log *slog.Logger
}

func (e privateExporter) ExportSpans(ctx context.Context, batch []sdktrace.ReadOnlySpan) error {
	clean := make([]sdktrace.ReadOnlySpan, len(batch))
	for i, span := range batch {
		clean[i] = redactSpan(span)
	}
	if err := e.SpanExporter.ExportSpans(ctx, clean); err != nil {
		e.log.WarnContext(ctx, "trace export failed", "spans", len(batch))
	}
	return nil
}

type privateSpan struct {
	sdktrace.ReadOnlySpan
	attrs []attribute.KeyValue
	name  string
}

func (s privateSpan) Name() string                     { return s.name }
func (s privateSpan) Attributes() []attribute.KeyValue { return s.attrs }
func (s privateSpan) Events() []sdktrace.Event         { return nil }
func (s privateSpan) Links() []sdktrace.Link           { return nil }
func (s privateSpan) Status() sdktrace.Status {
	return sdktrace.Status{Code: s.ReadOnlySpan.Status().Code}
}
func (s privateSpan) SpanContext() trace.SpanContext {
	return s.ReadOnlySpan.SpanContext().WithTraceState(trace.TraceState{})
}

func redactSpan(span sdktrace.ReadOnlySpan) privateSpan {
	attrs := span.Attributes()
	out := privateSpan{ReadOnlySpan: span, attrs: make([]attribute.KeyValue, 0, len(attrs))}
	var method, route string
	for _, attr := range attrs {
		if !permitted(span.SpanKind(), attr) {
			continue
		}
		switch attr.Key {
		case "http.request.method":
			method = attr.Value.AsString()
		case "http.route":
			route = attr.Value.AsString()
		}
		out.attrs = append(out.attrs, attr)
	}
	out.name = operationName(span, method, route)
	return out
}

func permitted(kind trace.SpanKind, attr attribute.KeyValue) bool {
	switch attr.Key {
	case "http.request.method":
		return standardMethod(attr.Value.AsString())
	case "http.route", "route.id":
		return kind == trace.SpanKindServer
	case "http.response.status_code", "http.request.resend_count", "process.exit.code":
		return attr.Value.Type() == attribute.INT64
	case "enduser.authenticated", "stream", "viewas.started":
		return attr.Value.Type() == attribute.BOOL
	case "viewas.claim":
		return attr.Value.AsString() == "unavailable" || attr.Value.AsString() == "replayed"
	default:
		return false
	}
}

func standardMethod(method string) bool {
	switch method {
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "CONNECT", "TRACE", "_OTHER":
		return true
	default:
		return false
	}
}

func operationName(span sdktrace.ReadOnlySpan, method, route string) string {
	if method != "" && route != "" {
		return method + " " + route
	}
	if method != "" {
		return method
	}
	switch span.Name() {
	case "cache.get", "cache.put", "cache.increment", "cache.remove", "cache.flush", "background":
		return span.Name()
	default:
		return span.SpanKind().String()
	}
}
