// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package cache

import (
	"context"
	"math/rand/v2"
	"sync"
	"time"

	"ItsBagelBot/internal/domain/invalidate"

	"github.com/Yiling-J/theine-go"
)

const SkipStoreTTL time.Duration = -1

type Option func(*options)

type options struct {
	bounded     bool
	staleWindow time.Duration
}

func BoundedFreshness() Option {
	return func(o *options) { o.bounded = true }
}

func StaleOnError(window time.Duration) Option {
	return func(o *options) { o.staleWindow = window }
}

type entry[V any] struct {
	value      V
	freshUntil time.Time
}

func (e *entry[V]) fresh() bool {
	return e.freshUntil.IsZero() || time.Now().Before(e.freshUntil)
}

type fill[V any] struct {
	done  chan struct{}
	value V
	err   error
	retry bool
}

type Keyed[K comparable, V any] struct {
	client  *theine.Cache[K, entry[V]]
	mu      sync.Mutex
	loading map[K]*fill[V]
	bounded bool

	entryBytes  func(K, V) int64
	capacity    int64
	ttl         time.Duration
	staleWindow time.Duration
}

func NewKeyed[K comparable, V any](capacity int64, ttl time.Duration, opts ...Option) *Keyed[K, V] {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	client, err := theine.NewBuilder[K, entry[V]](capacity).Build()
	if err != nil {
		panic("failed to build theine cache: " + err.Error())
	}
	return &Keyed[K, V]{
		client:      client,
		bounded:     o.bounded,
		loading:     make(map[K]*fill[V]),
		capacity:    capacity,
		ttl:         ttl,
		staleWindow: o.staleWindow,
	}
}

func (c *Keyed[K, V]) Len() int { return c.client.Len() }

func (c *Keyed[K, V]) Capacity() int64 { return c.capacity }

func (c *Keyed[K, V]) Get(key K) (V, bool) {
	if e, ok := c.client.Get(key); ok && e.fresh() {
		return e.value, true
	}
	var zero V
	return zero, false
}

func (c *Keyed[K, V]) GetOrLoad(ctx context.Context, key K, loader func(context.Context) (V, error)) (V, error) {
	return c.GetOrLoadTTL(ctx, key, func(ctx context.Context) (V, time.Duration, error) {
		value, err := loader(ctx)
		return value, c.ttl, err
	})
}

func (c *Keyed[K, V]) GetOrLoadTTL(ctx context.Context, key K, loader func(context.Context) (V, time.Duration, error)) (V, error) {
	if value, ok := c.Get(key); ok {
		return value, nil
	}

	var zero V
	for ctx.Err() == nil {
		f, leader := c.reserve(key)
		if leader {
			return c.load(ctx, key, f, loader)
		}
		select {
		case <-ctx.Done():
			return zero, ctx.Err()
		case <-f.done:
			if !f.retry {
				return f.value, f.err
			}
		}
	}
	return zero, ctx.Err()
}

func (c *Keyed[K, V]) reserve(key K) (*fill[V], bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if f := c.loading[key]; f != nil {
		return f, false
	}
	f := &fill[V]{done: make(chan struct{}), retry: true}
	c.loading[key] = f
	return f, true
}

func (c *Keyed[K, V]) load(ctx context.Context, key K, f *fill[V], loader func(context.Context) (V, time.Duration, error)) (V, error) {
	defer c.release(key, f)
	if value, ok := c.Get(key); ok {
		f.value, f.retry = value, false
		return value, nil
	}
	value, ttl, err := loader(ctx)
	if err == nil {
		c.publish(key, f, value, ttl)
		f.value, f.retry = value, false
		return value, nil
	}
	if ctx.Err() != nil {
		return f.value, ctx.Err()
	}
	f.value, f.err = c.staleOr(key, err)
	f.retry = false
	return f.value, f.err
}

func (c *Keyed[K, V]) release(key K, f *fill[V]) {
	c.mu.Lock()
	if c.loading[key] == f {
		delete(c.loading, key)
	}
	c.mu.Unlock()
	close(f.done)
}

func (c *Keyed[K, V]) publish(key K, f *fill[V], value V, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.loading[key] != f || ttl == SkipStoreTTL {
		return
	}
	if ttl < c.ttl {
		c.store(key, value, ttl)
		return
	}
	c.store(key, value, c.jitter(ttl))
}

func (c *Keyed[K, V]) staleOr(key K, err error) (V, error) {
	var zero V
	if c.staleWindow <= 0 {
		return zero, err
	}
	if e, ok := c.client.Get(key); ok {
		return e.value, nil
	}
	return zero, err
}

func (c *Keyed[K, V]) Set(key K, value V) {
	c.SetFor(key, value, c.ttl)
}

func (c *Keyed[K, V]) SetFor(key K, value V, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.loading, key)
	c.store(key, value, c.jitter(ttl))
}

func (c *Keyed[K, V]) jitter(ttl time.Duration) time.Duration {
	spread := rand.N(ttl/10 + 1)
	if c.bounded {
		return ttl - spread
	}
	return ttl + spread
}

func (c *Keyed[K, V]) store(key K, value V, ttl time.Duration) {
	e := entry[V]{value: value}
	if c.staleWindow > 0 {
		e.freshUntil = time.Now().Add(ttl)
	}
	cost := int64(1)
	if c.entryBytes != nil {
		cost = max(cost, c.entryBytes(key, value))
	}
	if !c.client.SetWithTTL(key, e, cost, ttl+c.staleWindow) {
		// An oversized replacement must not leave the previous revision readable.
		c.client.Delete(key)
	}
}

func (c *Keyed[K, V]) Invalidate(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.loading, key)
	c.client.Delete(key)
}

func (c *Keyed[K, V]) InvalidateWhere(match func(K) bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	stale := make(map[K]struct{})
	c.client.Range(func(key K, _ entry[V]) bool {
		if match(key) {
			stale[key] = struct{}{}
		}
		return true
	})
	for key := range c.loading {
		if match(key) {
			stale[key] = struct{}{}
		}
	}
	for key := range stale {
		delete(c.loading, key)
		c.client.Delete(key)
	}
}

func (c *Keyed[K, V]) Clear() {
	c.InvalidateWhere(func(K) bool { return true })
}

type Event struct {
	Scope invalidate.Scope
	ID    uint64
	Keys  []string
}

type Feed interface {
	Watch(scope invalidate.Scope, fn func(Event))
	WatchGap(fn func())
}

func (c *Keyed[K, V]) InvalidateOn(f Feed, keys func(Event) []K, scopes ...invalidate.Scope) *Keyed[K, V] {
	if f == nil {
		return c
	}
	for _, scope := range scopes {
		f.Watch(scope, func(e Event) {
			for _, key := range keys(e) {
				c.Invalidate(key)
			}
		})
	}
	f.WatchGap(c.Clear)
	return c
}

func (c *Keyed[K, V]) Close() {
	c.client.Close()
}
