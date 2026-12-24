// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"errors"
	"sync"
	"time"

	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/idempotency"

	"go.uber.org/zap"
)

var errCounterExpired = errors.New("DATA handoff unconfirmed at duplicate window expiry")
var errCounterUnsent = errors.New("DATA aggregate never submitted before shutdown")
var errCounterClosed = errors.New("DATA handoff unconfirmed at shutdown")

type counterPartition[K comparable, V any] struct {
	flushMu   sync.Mutex
	aggregate map[K]V
	queued    int
	joins     map[K]*idempotency.Handoff
	pending   counterPublications
}

type counterQueue[K comparable, V any] struct {
	mu                     sync.Mutex
	partitions             map[string]*counterPartition[K, V]
	keys, pending, dropped int
	closed                 bool
}

func (q *counterQueue[K, V]) partition(subject string) *counterPartition[K, V] {
	if q.partitions == nil {
		q.partitions = make(map[string]*counterPartition[K, V])
	}
	p := q.partitions[subject]
	if p == nil {
		p = &counterPartition[K, V]{aggregate: make(map[K]V)}
		q.partitions[subject] = p
	}
	return p
}

func (q *counterQueue[K, V]) counts() (int, int, int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.keys, q.pending, q.dropped
}

type counterPass struct {
	ctx     context.Context
	pub     bus.Publisher
	log     *zap.Logger
	attempt counterPublicationAttempt
	workers *sync.WaitGroup
	clock   func() time.Time
}

type counterBuilder[K comparable, V any] func(map[K]V, map[K]*idempotency.Handoff) counterPublications

func (q *counterQueue[K, V]) stop() {
	q.mu.Lock()
	q.closed = true
	q.mu.Unlock()
}

func (q *counterQueue[K, V]) begin(ctx context.Context) bool {
	q.mu.Lock()
	if !q.closed {
		return true
	}
	q.mu.Unlock()
	idempotency.Fail(ctx, errCounterUnsent)
	return false
}

func (p *counterPartition[K, V]) join(ctx context.Context, key K) {
	if idempotency.Tracking(ctx) {
		if p.joins == nil {
			p.joins = make(map[K]*idempotency.Handoff)
		}
		h := p.joins[key]
		if h == nil {
			h = &idempotency.Handoff{}
			p.joins[key] = h
		}
		idempotency.Join(ctx, h)
	}
	bus.HoldDelivery(ctx)
}

func (q *counterQueue[K, V]) flush(pass *counterPass, build counterBuilder[K, V]) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for subject, p := range q.partitions {
		if !pass.attempt.final && len(p.aggregate)+p.queued == 0 {
			continue
		}
		if pass.attempt.background && !p.flushMu.TryLock() {
			continue
		}
		pass.workers.Go(func() {
			if !pass.attempt.background {
				p.flushMu.Lock()
			}
			defer p.flushMu.Unlock()
			ctx := bus.WithPublishPartition(pass.ctx, subject)
			q.send(ctx, p, pass, build)
		})
	}
}

func (q *counterQueue[K, V]) send(ctx context.Context, p *counterPartition[K, V], pass *counterPass, build counterBuilder[K, V]) {
	before := len(p.pending)
	var expired int
	p.pending, expired = p.pending.dropExpired(pass.log, pass.clock())
	p.retry(ctx, pass)
	if len(p.pending) == 0 {
		p.pending = build(q.take(p))
		p.retry(ctx, pass)
	}
	q.mu.Lock()
	q.pending += len(p.pending) - before
	q.dropped += expired
	p.queued = len(p.pending)
	next := p.joins
	q.mu.Unlock()
	if pass.attempt.closing {
		p.failUnconfirmed(next)
	}
}

func (q *counterQueue[K, V]) take(p *counterPartition[K, V]) (map[K]V, map[K]*idempotency.Handoff) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(p.aggregate) == 0 {
		return nil, nil
	}
	items := p.aggregate
	q.keys -= len(items)
	p.aggregate = make(map[K]V)
	joins := p.joins
	p.joins = nil
	return items, joins
}

func (p *counterPartition[K, V]) retry(ctx context.Context, pass *counterPass) {
	if len(p.pending) == 0 {
		return
	}
	attempt := pass.attempt
	attempt.now = pass.clock()
	attempt.clock = pass.clock
	p.pending = p.pending.retry(ctx, pass.pub, pass.log, attempt)
}

func (p *counterPartition[K, V]) failUnconfirmed(next map[K]*idempotency.Handoff) {
	for _, publication := range p.pending {
		publication.resolve(errCounterClosed)
	}
	for _, h := range next {
		h.Resolve(errCounterUnsent)
	}
}
