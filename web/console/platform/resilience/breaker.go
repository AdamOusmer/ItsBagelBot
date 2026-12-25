// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package resilience

import (
	"context"
	"errors"
	"sync"
	"time"
)

var errOpen = errors.New("circuit open")

type Breaker struct {
	threshold  int
	resetAfter time.Duration

	mu       sync.Mutex
	failures int
	openedAt time.Time
}

func NewBreaker(threshold int, resetAfter time.Duration) *Breaker {
	return &Breaker{threshold: threshold, resetAfter: resetAfter}
}

func (b *Breaker) admit() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.failures < b.threshold {
		return true
	}
	if time.Since(b.openedAt) >= b.resetAfter {
		b.openedAt = time.Now()
		return true
	}
	return false
}

func (b *Breaker) record(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if err == nil {
		b.failures = 0
		return
	}
	b.failures++
	if b.failures >= b.threshold {
		b.openedAt = time.Now()
	}
}

func (b *Breaker) Open() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.failures >= b.threshold && time.Since(b.openedAt) < b.resetAfter
}

func Do[T any](ctx context.Context, b *Breaker, timeout time.Duration, op func(context.Context) (T, error)) (T, error) {
	var zero T
	if !b.admit() {
		return zero, errOpen
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()
	value, err := op(ctx)
	b.record(err)
	return value, err
}
