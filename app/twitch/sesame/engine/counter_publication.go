// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/idempotency"

	"go.uber.org/zap"
)

// Never mutate a pending payload or batch ID: an uncertain publish may already have committed.
type counterPublication struct {
	handoffs     []*idempotency.Handoff
	id           string
	subject      string
	payload      any
	entries      int
	firstAttempt time.Time
	nextAttempt  time.Time
	retryDelay   time.Duration
	nextLog      time.Time
}

func (p *counterPublication) resolve(err error) {
	for _, h := range p.handoffs {
		if h != nil {
			h.Resolve(err)
		}
	}
	p.handoffs = nil
}

type counterPublications []counterPublication

const counterPublicationLogInterval = time.Minute

type counterPublicationAttempt struct {
	clock      func() time.Time
	now        time.Time
	final      bool
	background bool
	closing    bool
}

func (pending counterPublications) retry(ctx context.Context, pub bus.Publisher, log *zap.Logger, attempt counterPublicationAttempt) counterPublications {
	first := pending[0]
	if !attempt.final && attempt.now.Before(first.nextAttempt) {
		return pending
	}
	timeout := 5 * time.Second
	if !first.firstAttempt.IsZero() {
		timeout = min(timeout, bus.DuplicateWindow-attempt.now.Sub(first.firstAttempt))
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	started := pending.begin(bus.WithPublishDeduplication(ctx), pub, attempt)
	remaining := pending[:0]
	for i, publication := range pending {
		if publication.finish(ctx, started[i], log, attempt.clock) {
			publication.resolve(nil)
			continue
		}
		remaining = append(remaining, publication)
	}
	clear(pending[len(remaining):])
	if len(remaining) == 0 {
		return nil
	}
	return remaining
}

func (p counterPublication) expired(now time.Time) bool {
	return now.Sub(p.firstAttempt) >= bus.DuplicateWindow
}

func (pending counterPublications) dropExpired(log *zap.Logger, now time.Time) (counterPublications, int) {
	remaining := pending[:0]
	for _, publication := range pending {
		if !publication.expired(now) {
			remaining = append(remaining, publication)
			continue
		}
		publication.resolve(errCounterExpired)
		log.Error("loyalty batch dropped after duplicate window", zap.String("subject", publication.subject), zap.String("batch_id", publication.id), zap.Int("entries", publication.entries), zap.Duration("age", now.Sub(publication.firstAttempt)))
	}
	dropped := len(pending) - len(remaining)
	clear(pending[len(remaining):])
	if len(remaining) == 0 {
		return nil, dropped
	}
	return remaining, dropped
}

type counterFuture struct {
	future bus.PublishFuture
	err    error
}

func (pending counterPublications) begin(ctx context.Context, pub bus.Publisher, attempt counterPublicationAttempt) []counterFuture {
	started := make([]counterFuture, 0, len(pending))
	for i := range pending {
		p := &pending[i]
		if p.firstAttempt.IsZero() {
			p.firstAttempt = attempt.now
		}
		started = append(started, p.begin(ctx, pub))
	}
	return started
}

func (p *counterPublication) begin(ctx context.Context, pub bus.Publisher) counterFuture {
	body, err := codec.FastMarshal(p.payload)
	if err != nil {
		return counterFuture{err: err}
	}
	if err := ctx.Err(); err != nil {
		return counterFuture{err: err}
	}
	future, err := bus.BeginConfirmed(ctx, pub, bus.Publication{Subject: p.subject, ID: p.id, Payload: body})
	return counterFuture{future: future, err: err}
}

func (p *counterPublication) finish(ctx context.Context, started counterFuture, log *zap.Logger, clock func() time.Time) bool {
	err := started.err
	if err == nil {
		err = started.future.Await(ctx)
	}
	if err == nil {
		return true
	}
	now := clock()
	p.scheduleRetry(now)
	p.logRetry(log, now, err)
	return false
}

func (p *counterPublication) scheduleRetry(now time.Time) {
	p.retryDelay = min(max(5*time.Second, 2*p.retryDelay), 30*time.Second)
	p.nextAttempt = now.Add(p.retryDelay)
}

func (p *counterPublication) logRetry(log *zap.Logger, now time.Time, err error) {
	if now.Before(p.nextLog) {
		return
	}
	p.nextLog = now.Add(counterPublicationLogInterval)
	log.Error("loyalty batch retained for retry", zap.String("subject", p.subject), zap.String("batch_id", p.id), zap.Int("entries", p.entries), zap.Duration("age", now.Sub(p.firstAttempt)), zap.String("error_class", counterPublishErrorClass(err)), zap.Error(err))
}

func counterPublishErrorClass(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "canceled"
	default:
		return fmt.Sprintf("%T", err)
	}
}

type counterReporterWake struct {
	pending atomic.Bool
}

func (w *counterReporterWake) nudge(wake chan struct{}) {
	if w.pending.Load() {
		return
	}
	select {
	case wake <- struct{}{}:
	default:
	}
}

func (w *counterReporterWake) flush(flush func(context.Context)) {
	if w.pending.Load() {
		return
	}
	flush(context.Background())
}

type counterReporterBacklog struct {
	bumps, earn, uses, pending, dropped int
}

func (b counterReporterBacklog) fields() []zap.Field {
	return []zap.Field{zap.Int("bumps", b.bumps), zap.Int("earn", b.earn), zap.Int("uses", b.uses), zap.Int("pending", b.pending), zap.Int("dropped", b.dropped)}
}

func (b counterReporterBacklog) log(log *zap.Logger, nextLog *time.Time, now time.Time) {
	if b.pending == 0 || now.Before(*nextLog) {
		return
	}
	*nextLog = now.Add(counterPublicationLogInterval)
	log.Warn("counter reporter backlog", b.fields()...)
}

func (b counterReporterBacklog) shutdown(log *zap.Logger) {
	if b.bumps+b.earn+b.uses+b.pending == 0 {
		return
	}
	log.Error("counter reporter work remains unconfirmed at shutdown", b.fields()...)
}
