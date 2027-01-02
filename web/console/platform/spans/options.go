// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spans

import (
	"cmp"
	"context"
	"log/slog"
	"slices"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func Protect(opts laravel.Options) laravel.Options {
	if opts.Env == nil {
		opts.Env = config.ReadEnv(config.Root())
	}
	if opts.Config == nil {
		opts.Config = config.FromEnv(opts.Env)
	}
	provider := &traceProvider{}
	if opts.Config.Tracing.Endpoint != "" {
		opts.TracerProvider = provider
	}
	cfg := opts.Config
	opts.LogHandler = func(next slog.Handler, _ *config.Env) (slog.Handler, error) {
		out := privateLogs{Handler: next}
		if cfg.Tracing.Endpoint == "" {
			return out, nil
		}
		return out, provider.start(cfg, slog.New(out))
	}
	return opts
}

type traceProvider struct{ *sdktrace.TracerProvider }

func (p *traceProvider) start(cfg *config.Config, log *slog.Logger) error {
	exporter, err := otlptracehttp.New(context.Background(),
		otlptracehttp.WithEndpointURL(cfg.Tracing.Endpoint),
		otlptracehttp.WithHeaders(cfg.Tracing.Headers))
	if err != nil {
		return err
	}
	p.TracerProvider = sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(privateExporter{SpanExporter: exporter, log: log}),
		sdktrace.WithResource(serviceResource(cfg)),
		sdktrace.WithSampler(skipProbes{sampler(cfg.Tracing)}),
	)
	return nil
}

func serviceResource(cfg *config.Config) *resource.Resource {
	attrs := make([]attribute.KeyValue, 0, len(cfg.Tracing.ResourceAttributes)+1)
	for key, value := range cfg.Tracing.ResourceAttributes {
		attrs = append(attrs, attribute.String(key, value))
	}
	name := cmp.Or(cfg.Tracing.ServiceName, cfg.Tracing.ResourceAttributes["service.name"], cfg.App.Name)
	service := resource.NewSchemaless(append(attrs, attribute.String("service.name", name))...)
	merged, err := resource.Merge(resource.Default(), service)
	if err != nil {
		return service
	}
	return merged
}

type skipProbes struct{ sdktrace.Sampler }

func (s skipProbes) ShouldSample(p sdktrace.SamplingParameters) sdktrace.SamplingResult {
	if slices.Contains(p.Attributes, attribute.String("url.path", "/readyz")) {
		return sdktrace.NeverSample().ShouldSample(p)
	}
	return s.Sampler.ShouldSample(p)
}

func sampler(cfg config.Tracing) sdktrace.Sampler {
	ratio := sdktrace.TraceIDRatioBased(cfg.SamplerRatio)
	switch cfg.Sampler {
	case "always_on":
		return sdktrace.AlwaysSample()
	case "always_off":
		return sdktrace.NeverSample()
	case "traceidratio":
		return ratio
	case "parentbased_always_off":
		return sdktrace.ParentBased(sdktrace.NeverSample())
	case "parentbased_traceidratio":
		return sdktrace.ParentBased(ratio)
	default:
		return sdktrace.ParentBased(sdktrace.AlwaysSample())
	}
}
