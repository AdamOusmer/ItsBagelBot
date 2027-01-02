// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package core

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/newrelic/go-agent/v3/newrelic"
)

var errSharedFetchPanic = errors.New("gossip shared fetch panicked")

func (c *Cache) load(ctx context.Context, fetch func(context.Context) (any, error)) (any, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	result := c.sf.DoChan(flightKey(ctx), func() (value any, err error) {
		defer func() {
			if recover() != nil {
				value, err = nil, errSharedFetchPanic
			}
		}()
		deadline := time.Now().Add(swrRefreshTimeout)
		if limit, ok := ctx.Value(fetchDeadlineKey{}).(time.Time); ok && limit.Before(deadline) {
			deadline = limit
		}
		work, cancel := context.WithDeadline(context.WithoutCancel(ctx), deadline)
		defer cancel()
		work = newrelic.NewContext(work, newrelic.FromContext(ctx).NewGoroutine())
		return fetch(work)
	})
	select {
	case <-ctx.Done():
		return nil, false, ctx.Err()
	case out := <-result:
		if err := ctx.Err(); err != nil {
			return nil, false, err
		}
		RecordFetchError(ctx, out.Err)
		return out.Val, out.Shared, out.Err
	}
}

type cacheSource[T any] interface {
	decode([]byte) (envelope[T], bool)
	refetch(context.Context, *Cache, string) (any, error)
}

type cacheFlight[T any, F cacheSource[T]] struct {
	cache    *Cache
	key      string
	admit    func(context.Context) error
	source   F
	recheck  bool
	minFresh int64
}

func (f cacheFlight[T, F]) resolve(ctx context.Context) (T, error) {
	var zero T
	snapshot := f.cache.snapshot(ctx, f.key)
	if entry, ok := f.read(ctx); ok {
		outcome := "hit"
		if entry.negative == nil && entry.stale() {
			outcome = "stale"
			f.refresh(context.WithValue(ctx, cacheGenerationKey{}, snapshot))
		}
		RecordCacheOutcome(ctx, outcome)
		return entry.answer()
	}
	ctx = context.WithValue(ctx, cacheGenerationKey{}, snapshot)
	RecordCacheOutcome(ctx, "miss")
	if err := spend(ctx, f.admit); err != nil {
		RecordFetchError(ctx, err)
		return zero, err
	}
	result, _, err := f.cache.load(ctx, f.fill)
	if err != nil {
		RecordFetchError(ctx, err)
		return zero, err
	}
	value, ok := result.(T)
	if !ok {
		return zero, fmt.Errorf("cache %s: unexpected value type %T", f.key, result)
	}
	return value, nil
}

func (f *cacheFlight[T, F]) read(ctx context.Context) (envelope[T], bool) {
	b, found, err := f.cache.store.Get(ctx, f.key)
	if err != nil {
		f.recheck = true
		RecordCacheError(ctx, "read", err)
		return envelope[T]{}, false
	}
	if !found {
		return envelope[T]{}, false
	}
	entry, ok := f.source.decode(b)
	if !ok {
		RecordCacheError(ctx, "delete", f.cache.store.Del(ctx, f.key))
	}
	if entry.negative == nil && entry.fresh < f.minFresh {
		return envelope[T]{}, false
	}
	return entry, ok
}

func (f cacheFlight[T, F]) refetch(ctx context.Context) (any, error) {
	return f.source.refetch(ctx, f.cache, f.key)
}

func (f cacheFlight[T, F]) fill(ctx context.Context) (any, error) {
	if f.needsRecheck(ctx) {
		if entry, ok := f.read(ctx); ok {
			return entry.answer()
		}
	}
	return f.refetch(ctx)
}

func (f cacheFlight[T, F]) needsRecheck(ctx context.Context) bool {
	fill := ctx.Value(cacheGenerationKey{}).(cacheGeneration)
	return f.recheck || f.admit != nil || f.cache.stripe(f.key).writes.Load() != fill.writes
}

func (f cacheFlight[T, F]) refresh(parent context.Context) {
	if _, busy := f.cache.refreshing.LoadOrStore(f.key, struct{}{}); busy {
		return
	}
	go func() {
		defer f.cache.refreshing.Delete(f.key)
		ctx, cancel := WithFetchTimeout(detachedFill(parent), swrRefreshTimeout)
		defer cancel()
		won, err := f.cache.store.SetNX(ctx, f.key+":swr", swrRefreshTimeout)
		RecordCacheError(ctx, "claim", err)
		if err != nil || !won {
			return
		}
		if err := spend(ctx, f.admit); err != nil {
			RecordFetchError(ctx, err)
			return
		}
		RecordCacheOutcome(ctx, "refresh")
		_, _, err = f.cache.load(ctx, f.refetch)
		RecordCacheError(ctx, "refresh", err)
	}()
}

func (c *Cache) Share(ctx context.Context, key string, fetch func(context.Context) (any, error)) (any, bool, error) {
	ctx = context.WithValue(ctx, cacheGenerationKey{}, c.snapshot(ctx, key))
	return c.load(ctx, fetch)
}
