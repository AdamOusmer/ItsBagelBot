// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package ratelimit

import (
	"math"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const memorySweepEvery = time.Minute

type Memory struct {
	mu      sync.Mutex
	buckets map[string]*rate.Limiter
	sweptAt time.Time
}

func NewMemory() *Memory {
	return &Memory{buckets: map[string]*rate.Limiter{}}
}

func (m *Memory) AllowWithRetry(req Request, now time.Time) (bool, time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sweep(now)
	bucket, ok := m.buckets[req.Key]
	if !ok {
		bucket = rate.NewLimiter(rate.Limit(req.Spec.refillPerSec), req.Spec.capacity)
		m.buckets[req.Key] = bucket
	}
	if bucket.AllowN(now, 1) {
		return true, 0
	}
	wait := math.Max(1, math.Ceil((1-bucket.TokensAt(now))/req.Spec.refillPerSec))
	return false, time.Duration(wait) * time.Second
}

func (m *Memory) sweep(now time.Time) {
	if now.Sub(m.sweptAt) < memorySweepEvery {
		return
	}
	m.sweptAt = now
	for key, bucket := range m.buckets {
		if bucket.TokensAt(now) >= float64(bucket.Burst()) {
			delete(m.buckets, key)
		}
	}
}
