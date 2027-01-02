// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"time"

	"ItsBagelBot/pkg/monitor"

	"github.com/newrelic/go-agent/v3/newrelic"
)

const telemetryResultAttribute = "result"

type traceKey struct{}

func withTrace(ctx context.Context) context.Context {
	return context.WithValue(ctx, traceKey{}, newrelic.FromContext(ctx))
}

func traceFrom(ctx context.Context) *newrelic.Transaction {
	if txn, ok := ctx.Value(traceKey{}).(*newrelic.Transaction); ok {
		return txn
	}
	return newrelic.FromContext(ctx)
}

func continueTrace(ctx context.Context, link monitor.Link, name string) (context.Context, *newrelic.Transaction) {
	ctx, txn := link.Start(ctx, name)
	return withTrace(ctx), txn
}

func concurrentTrace(ctx context.Context) context.Context {
	if traceFrom(ctx) == nil {
		return ctx
	}
	return withTrace(monitor.Concurrent(ctx))
}

var (
	stageDependencyProjection = monitor.NewStage("sesame.dependency.projection")
	stageOutputEncode         = monitor.NewStage("sesame.output.encode")
	stageUrlfetch             = monitor.NewStage("sesame.urlfetch")
	stageDecode               = monitor.NewStage("sesame.decode")
	stageAdmission            = monitor.NewStage("sesame.admission")
	stageTotal                = monitor.NewStage("sesame.total")
	stageEngine               = monitor.NewStage("sesame.engine")
	stageOutputFlush          = monitor.NewStage("sesame.output.flush")
	stageHandlers             = monitor.NewStage("sesame.handlers")
	stageAutomations          = monitor.NewStage("sesame.automations")
	stageDispatch             = monitor.NewStage("sesame.dispatch")
)

type stageSample struct {
	profile *monitor.Stage
	start   time.Time
	segment *newrelic.Segment
}

func startStage(ctx context.Context, profile *monitor.Stage) stageSample {
	sample := stageSample{profile: profile, start: time.Now()}
	if txn := traceFrom(ctx); txn != nil {
		sample.segment = txn.StartSegment(profile.Name())
	}
	return sample
}

func endStage(sample stageSample, result string) {
	sample.profile.Observe(time.Since(sample.start), result != "ok")
	if sample.segment != nil {
		sample.segment.AddAttribute(telemetryResultAttribute, result)
		sample.segment.End()
	}
}

func traceDecision(ctx context.Context, decision string, outputs int) {
	if txn := traceFrom(ctx); txn != nil {
		txn.AddAttribute("sesame.decision", decision)
		txn.AddAttribute("sesame.outputs", outputs)
	}
}

func traceResult(ctx context.Context, result string) {
	if txn := traceFrom(ctx); txn != nil {
		txn.AddAttribute(telemetryResultAttribute, result)
	}
}
