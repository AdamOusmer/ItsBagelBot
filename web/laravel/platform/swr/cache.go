// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package swr

import (
	"container/list"
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

type Policy struct {
	Fresh        time.Duration
	SWR          time.Duration
	StaleIfError time.Duration
}

type Event string

const (
	EventHit             Event = "hit"
	EventStale           Event = "stale"
	EventMiss            Event = "miss"
	EventRevalidate      Event = "revalidate"
	EventErrorServeStale Event = "error_served_stale"
	EventInvalidate      Event = "invalidate"
)

type cacheKey string

type entry struct {
	key        cacheKey
	value      any
	freshUntil time.Time
	staleUntil time.Time
	errorUntil time.Time
}

type call struct {
	done  chan struct{}
	value any
	err   error
	gen   uint64
}

type Cache struct {
	mu          sync.Mutex
	capacity    int
	entries     map[cacheKey]*list.Element
	order       *list.List
	inflight    map[cacheKey]*call
	generations map[cacheKey]uint64
	onEvent     func(Event, string)
	now         func() time.Time
}

func New(capacity int, onEvent func(Event, string)) *Cache {
	return &Cache{
		capacity:    capacity,
		entries:     map[cacheKey]*list.Element{},
		order:       list.New(),
		inflight:    map[cacheKey]*call{},
		generations: map[cacheKey]uint64{},
		onEvent:     onEvent,
		now:         time.Now,
	}
}

func (c *Cache) emit(event Event, key cacheKey) {
	if c.onEvent != nil {
		c.onEvent(event, string(key))
	}
}

func (p Policy) staleIfError() time.Duration {
	return max(p.StaleIfError, p.SWR)
}

func Load[T any](ctx context.Context, c *Cache, rawKey string, policy Policy, load func(context.Context) (T, error)) (T, error) {
	key := cacheKey(rawKey)
	c.mu.Lock()
	element, ok := c.entries[key]
	if ok {
		cached := element.Value.(*entry)
		now := c.now()
		typed, matches := cached.value.(T)
		if matches && now.Before(cached.freshUntil) {
			c.order.MoveToBack(element)
			c.mu.Unlock()
			c.emit(EventHit, key)
			return typed, nil
		}
		if matches && now.Before(cached.staleUntil) {
			c.mu.Unlock()
			c.emit(EventStale, key)
			c.revalidate(ctx, key, policy, func(ctx context.Context) (any, error) { return load(ctx) })
			return typed, nil
		}
	}
	c.mu.Unlock()
	c.emit(EventMiss, key)
	value, err := c.loadShared(ctx, key, policy, func(ctx context.Context) (any, error) { return load(ctx) })
	if err != nil {
		var zero T
		return zero, err
	}
	if typed, matches := value.(T); matches {
		return typed, nil
	}
	return load(ctx)
}

func runLoad(ctx context.Context, load func(context.Context) (any, error)) (value any, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			value, err = nil, fmt.Errorf("swr: loader panicked: %v", recovered)
		}
	}()
	return load(ctx)
}

func (c *Cache) revalidate(ctx context.Context, key cacheKey, policy Policy, load func(context.Context) (any, error)) {
	c.mu.Lock()
	_, running := c.inflight[key]
	c.mu.Unlock()
	if running {
		return
	}
	c.emit(EventRevalidate, key)
	detached := context.WithoutCancel(ctx)
	go func() { _, _ = c.loadShared(detached, key, policy, load) }()
}

func (c *Cache) loadShared(ctx context.Context, key cacheKey, policy Policy, load func(context.Context) (any, error)) (any, error) {
	c.mu.Lock()
	if existing, ok := c.inflight[key]; ok {
		c.mu.Unlock()
		select {
		case <-existing.done:
			return existing.value, existing.err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	started := &call{done: make(chan struct{}), gen: c.generations[key]}
	c.inflight[key] = started
	c.mu.Unlock()

	value, err := runLoad(context.WithoutCancel(ctx), load)

	c.mu.Lock()
	defer c.mu.Unlock()
	defer close(started.done)
	if c.inflight[key] == started {
		delete(c.inflight, key)
	}
	if err != nil {
		if stale, ok := c.errorServable(key); ok {
			c.emit(EventErrorServeStale, key)
			started.value = stale
			return stale, nil
		}
		started.err = err
		return nil, err
	}
	if c.generations[key] == started.gen {
		c.commit(key, value, policy)
	}
	started.value = value
	return value, nil
}

func (c *Cache) errorServable(key cacheKey) (any, bool) {
	element, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	cached := element.Value.(*entry)
	return cached.value, c.now().Before(cached.errorUntil)
}

func (c *Cache) commit(key cacheKey, value any, policy Policy) {
	now := c.now()
	fresh := now.Add(policy.Fresh)
	next := &entry{
		key:        key,
		value:      value,
		freshUntil: fresh,
		staleUntil: fresh.Add(policy.SWR),
		errorUntil: fresh.Add(policy.staleIfError()),
	}
	if element, ok := c.entries[key]; ok {
		c.order.Remove(element)
	}
	c.entries[key] = c.order.PushBack(next)
	for c.order.Len() > c.capacity {
		oldest := c.order.Front()
		c.order.Remove(oldest)
		delete(c.entries, oldest.Value.(*entry).key)
	}
}

func (c *Cache) doom(key cacheKey) {
	c.generations[key]++
	delete(c.inflight, key)
}

func (c *Cache) Set(rawKey string, value any, policy Policy) {
	key := cacheKey(rawKey)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.doom(key)
	c.commit(key, value, policy)
}

func (c *Cache) Delete(rawKey string) {
	key := cacheKey(rawKey)
	c.mu.Lock()
	c.doom(key)
	if element, ok := c.entries[key]; ok {
		c.order.Remove(element)
		delete(c.entries, key)
	}
	c.mu.Unlock()
	c.emit(EventInvalidate, key)
}

func (c *Cache) Invalidate(prefixes ...string) {
	c.mu.Lock()
	dropped := c.dropEntries(prefixes)
	c.doomInflight(prefixes)
	c.mu.Unlock()
	for _, key := range dropped {
		c.emit(EventInvalidate, key)
	}
}

func (c *Cache) dropEntries(prefixes []string) []cacheKey {
	var dropped []cacheKey
	for key, element := range c.entries {
		if matchesAny(prefixes, key) {
			c.doom(key)
			c.order.Remove(element)
			delete(c.entries, key)
			dropped = append(dropped, key)
		}
	}
	return dropped
}

func (c *Cache) doomInflight(prefixes []string) {
	for key := range c.inflight {
		if matchesAny(prefixes, key) {
			c.doom(key)
		}
	}
}

func (c *Cache) Clear() {
	c.mu.Lock()
	for key := range c.inflight {
		c.doom(key)
	}
	for key := range c.entries {
		c.doom(key)
	}
	c.entries = map[cacheKey]*list.Element{}
	c.order.Init()
	c.mu.Unlock()
	c.emit(EventInvalidate, "*")
}

func matchesAny(prefixes []string, key cacheKey) bool {
	return slices.ContainsFunc(prefixes, func(prefix string) bool { return covers(cacheKey(prefix), key) })
}

func family(key cacheKey) (cacheKey, bool) {
	first := strings.IndexByte(string(key), ':')
	if first < 0 {
		return "", false
	}
	return key[:first+1], true
}

func bucket(key cacheKey) (cacheKey, bool) {
	first := strings.IndexByte(string(key), ':')
	if first < 0 {
		return "", false
	}
	second := strings.IndexByte(string(key[first+1:]), ':')
	if second < 0 {
		return key, true
	}
	return key[:first+1+second], true
}

func covers(prefix, key cacheKey) bool {
	prefixFamily, hasFamily := family(prefix)
	if hasFamily && prefix == prefixFamily {
		keyFamily, ok := family(key)
		return ok && keyFamily == prefixFamily
	}
	prefixBucket, hasBucket := bucket(prefix)
	if hasBucket && prefix == prefixBucket {
		keyBucket, ok := bucket(key)
		return ok && keyBucket == prefixBucket
	}
	return strings.HasPrefix(string(key), string(prefix))
}
