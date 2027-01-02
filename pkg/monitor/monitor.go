// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package monitor

import (
	"context"
	"sync/atomic"
	"time"

	"ItsBagelBot/pkg/env"

	"github.com/newrelic/go-agent/v3/newrelic"

	"go.uber.org/zap"
)

const shutdownTimeout = 10 * time.Second

var processApp atomic.Pointer[newrelic.Application]

func Install(app *newrelic.Application) {
	processApp.Store(app)
}

func Resolve(app *newrelic.Application) *newrelic.Application {
	if app != nil {
		return app
	}
	return processApp.Load()
}

func New(service string, log *zap.Logger) (*newrelic.Application, error) {
	key := env.Get("NEW_RELIC_LICENSE_KEY", "")
	if key == "" {
		log.Info("new relic disabled: no license key configured")
		return nil, nil
	}
	exporter := NewSpanExporter(TraceAPIEndpoint, key, log)
	InstallExporter(exporter)
	go exporter.Run(context.Background())

	app, err := newrelic.NewApplication(
		newrelic.ConfigAppName("ItsBagelBot-"+service),
		newrelic.ConfigDistributedTracerEnabled(true),
		newrelic.ConfigRemoteParentSampled(newrelic.AlwaysOn),
		newrelic.ConfigAppLogMetricsEnabled(true),
		newrelic.ConfigFromEnvironment(),
		newrelic.ConfigAppLogForwardingEnabled(false),
		excludeIdentifyingAttributes,
	)
	if err != nil {
		return nil, err
	}

	return app, nil
}

func LinkedFields(fields []zap.Field) []zap.Field {
	app := processApp.Load()
	if app == nil {
		return fields
	}
	md := app.GetLinkingMetadata()
	fields = append(fields, zap.String("entity.name", md.EntityName), zap.String("hostname", md.Hostname))
	if md.EntityGUID != "" {
		fields = append(fields, zap.String("entity.guid", md.EntityGUID))
	}
	return fields
}

func excludeIdentifyingAttributes(cfg *newrelic.Config) {
	cfg.Attributes.Exclude = append(cfg.Attributes.Exclude, SpanAttributeExcludes()...)
	cfg.DatastoreTracer.QueryParameters.Enabled = false
	cfg.DatastoreTracer.RawQuery.Enabled = false
}

func TxnLogger(ctx context.Context, log *zap.Logger) *zap.Logger {
	return TraceLogger(newrelic.FromContext(ctx), log)
}

func TraceLogger(txn *newrelic.Transaction, log *zap.Logger) *zap.Logger {

	if txn == nil {
		return log
	}

	md := txn.GetTraceMetadata()
	if md.TraceID == "" {
		return log
	}

	return log.With(zap.String("trace.id", md.TraceID), zap.String("span.id", md.SpanID))
}

func Shutdown(app *newrelic.Application) {

	if app == nil {
		return
	}

	app.Shutdown(shutdownTimeout)
}
