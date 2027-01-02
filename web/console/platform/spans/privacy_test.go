// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spans_test

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/tracing"
	"go.laravel.com/web"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"ItsBagelBot/web/console/platform/spans"
)

const privateValue = "private-message-sentinel"

func failure(r *web.Request) *web.Response {
	span := trace.SpanFromContext(r.Context())
	span.SetAttributes(attribute.String("cache.key", privateValue))
	span.AddEvent(privateValue)
	_, child := tracing.Start(r.Context(), privateValue, "http.request.method", privateValue, "http.route", privateValue)
	child.End()
	return web.Fail(errors.New(privateValue))
}

func probe(r *web.Request) *web.Response {
	_, child := tracing.Start(r.Context(), "probe.dependency")
	child.End()
	return web.NoContent()
}

func requestOptions(endpoint string, logs io.Writer) laravel.Options {
	cfg := laraveltest.Config()
	cfg.Tracing = config.Tracing{
		Endpoint: endpoint + "/v1/traces", ServiceName: "console-test",
		Headers: map[string]string{"x-export": "test"}, Sampler: "parentbased_traceidratio",
	}
	return spans.Protect(laravel.Options{
		Config: cfg, Env: config.NewEnv(nil), Logger: slog.New(slog.NewJSONHandler(logs, nil)),
		Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(spans.Middleware()) },
		Routes: laravel.Routes{Web: func(r *routing.Router, _ *config.Config) {
			r.Get("/u/{token}", failure)
			r.Get("/readyz", probe)
		}},
	})
}

func TestLogsAndTracesKeepRoutesWithoutRequestsOrErrors(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_TRACES_COMPRESSION", "none")
	var logs, traces bytes.Buffer
	var mu sync.Mutex
	collector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/traces" || r.Header.Get("x-export") != "test" {
			t.Error("trace export did not preserve destination and header")
		}
		mu.Lock()
		defer mu.Unlock()
		if _, err := io.Copy(&traces, r.Body); err != nil {
			t.Error(err)
		}
	}))
	defer collector.Close()
	opts := requestOptions(collector.URL, &logs)
	t.Run("requests", func(t *testing.T) {
		client := laraveltest.New(t, opts)
		client.WithHeader("traceparent", "00-5bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01").Get("/readyz").AssertStatus(http.StatusNoContent)
		path := "/u/" + privateValue
		client.Get(path).AssertStatus(500)
		client.WithHeader("traceparent", "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01").WithHeader("tracestate", "test="+privateValue).Get(path).AssertStatus(500)
	})
	assertShutdown(t, opts)
	mu.Lock()
	defer mu.Unlock()
	assertNoContent(t, &logs, &traces)
}

func assertShutdown(t *testing.T, opts laravel.Options) {
	t.Helper()
	_, afterClose := opts.TracerProvider.Tracer("shutdown-check").Start(t.Context(), "closed")
	afterClose.End()
	if afterClose.SpanContext().IsValid() {
		t.Fatal("framework close left the tracer provider active")
	}
}

func assertNoContent(t *testing.T, logs, traces *bytes.Buffer) {
	t.Helper()
	if logs.Len() == 0 || bytes.Contains(logs.Bytes(), []byte(privateValue)) {
		t.Fatal("expected sanitized server logs")
	}
	if bytes.Contains(traces.Bytes(), []byte(privateValue)) || !bytes.Contains(traces.Bytes(), []byte("console-test")) {
		t.Fatal("exported spans must carry the service name without user data")
	}
	if bytes.Contains(traces.Bytes(), []byte("/readyz")) {
		t.Fatal("readiness probes must not be traced")
	}
	if n := bytes.Count(traces.Bytes(), []byte("GET /u/{token}")); n != 1 {
		t.Fatalf("expected exactly one sampled route, got %d", n)
	}
}

func TestDisabledExportStillFiltersStructuredLogs(t *testing.T) {
	opts := spans.Protect(laravel.Options{Env: config.NewEnv(map[string]string{"OTEL_SDK_DISABLED": "true"})})
	if opts.TracerProvider != nil {
		t.Fatal("disabled exporter created a tracer")
	}
	var buf bytes.Buffer
	handler, err := opts.LogHandler(slog.NewJSONHandler(&buf, nil), opts.Env)
	if err != nil {
		t.Fatal(err)
	}
	slog.New(handler).With("user", privateValue).WithGroup("request").Error(privateValue, "status", 500, "path", privateValue)
	if bytes.Contains(buf.Bytes(), []byte(privateValue)) || !bytes.Contains(buf.Bytes(), []byte(`"status":500`)) {
		t.Fatal("expected status without log text, user identity or path")
	}
}
