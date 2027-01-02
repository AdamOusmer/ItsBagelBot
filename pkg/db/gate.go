// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package db

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"ItsBagelBot/pkg/env"

	"github.com/newrelic/go-agent/v3/newrelic"
)

var (
	queryGateOnce sync.Once
	queryGate     chan struct{}
)

func newGate(size int) chan struct{} {
	if size <= 0 {
		size = defaultMaxConns
	}
	return make(chan struct{}, size)
}

func gate() chan struct{} {
	queryGateOnce.Do(func() {
		size := env.GetInt("DB_QUERY_CONCURRENCY", env.GetInt("DB_MAX_OPEN_CONNS", defaultMaxConns))
		queryGate = newGate(size)
	})
	return queryGate
}

func QueryConcurrency() int { return cap(gate()) }

func WithQuery[T any](ctx context.Context, fn func(context.Context) (T, error)) (T, error) {
	var zero T
	slots := gate()
	if err := acquire(ctx, slots); err != nil {
		return zero, err
	}
	defer func() { <-slots }()
	if err := ctx.Err(); err != nil {
		return zero, fmt.Errorf("db concurrency gate: %w", err)
	}
	return fn(ctx)
}

func WithExec(ctx context.Context, fn func(context.Context) error) error {
	_, err := WithQuery(ctx, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, fn(ctx)
	})
	return err
}

const gateWaitSegment = "db.gate.wait"

type gateResult string

const (
	gateAcquired gateResult = "acquired"
	gateTimedOut gateResult = "timeout"
)

var gatePressure struct {
	waiting   atomic.Int64
	completed atomic.Int64
	canceled  atomic.Int64
	waitNS    atomic.Int64
}

func acquire(ctx context.Context, slots chan struct{}) error {
	select {
	case slots <- struct{}{}:
		return nil
	default:
	}
	start := time.Now()
	gatePressure.waiting.Add(1)
	segment := startGateSegment(ctx)
	select {
	case slots <- struct{}{}:
		endGateSegment(segment, gateAcquired, start)
		return nil
	case <-ctx.Done():
		endGateSegment(segment, gateTimedOut, start)
		return fmt.Errorf("db concurrency gate: %w", ctx.Err())
	}
}

func startGateSegment(ctx context.Context) *newrelic.Segment {
	txn := newrelic.FromContext(ctx)
	if txn == nil {
		return nil
	}
	return txn.StartSegment(gateWaitSegment)
}

func endGateSegment(segment *newrelic.Segment, result gateResult, start time.Time) {
	gatePressure.waitNS.Add(time.Since(start).Nanoseconds())
	gatePressure.waiting.Add(-1)
	gatePressure.completed.Add(1)
	if result == gateTimedOut {
		gatePressure.canceled.Add(1)
	}
	if segment == nil {
		return
	}
	segment.AddAttribute("result", string(result))
	segment.End()
}

func WriterConcurrency(driver string) int {
	if driver == "mysql" {
		return max(1, QueryConcurrency()/2)
	}
	return 1
}
