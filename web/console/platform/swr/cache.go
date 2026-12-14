// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package swr

import (
	"container/list"
	"context"
	"fmt"
	"maps"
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
}

type Cache struct {
	mu       sync.Mutex
	capacity int
	entries  map[cacheKey]*list.Element
	order    *list.List
	inflight map[cacheKey]*call
	suffixes map[cacheKey][]cacheKey

	onEvent func(Event, string)
	now     func() time.Time
}

func New(capacity int, onEvent func(Event, string)) *Cache {
	return &Cache{
		capacity: capacity,
		entries:  map[cacheKey]*list.Element{},
		order:    list.New(),
		inflight: map[cacheKey]*call{},

		onEvent: onEvent,
		now:     time.Now,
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
	typed, event := lookup[T](c, key)
	if event == EventHit {
		c.mu.Unlock()
		c.emit(event, key)
		return typed, nil
	}
	pending, running := c.inflight[key]
	if !running {
		c.trackSuffix(key)
		pending = &call{done: make(chan struct{})}
		c.inflight[key] = pending
	}
	c.mu.Unlock()
	c.emit(event, key)
	if running && event == EventStale {
		return typed, nil
	}
	if running {
		value, err := pending.wait(ctx)
		return result(ctx, value, err, load)
	}
	run := func() {
		pending.value, pending.err = runLoad(context.WithoutCancel(ctx), load)
		c.finish(key, pending, policy)
	}
	if event == EventStale {
		c.emit(EventRevalidate, key)
		go run()
		return typed, nil
	}
	run()
	return result(ctx, pending.value, pending.err, load)
}

func result[T any](ctx context.Context, value any, err error, load func(context.Context) (T, error)) (T, error) {
	if err != nil {
		var zero T
		return zero, err
	}
	if typed, matches := value.(T); matches {
		return typed, nil
	}
	return load(ctx)
}

func lookup[T any](c *Cache, key cacheKey) (T, Event) {
	var zero T
	element := c.entries[key]
	if element == nil {
		return zero, EventMiss
	}
	cached := element.Value.(*entry)
	typed, matches := cached.value.(T)
	if !matches {
		return zero, EventMiss
	}
	now := c.now()
	if now.Before(cached.freshUntil) {
		c.order.MoveToBack(element)
		return typed, EventHit
	}
	if now.Before(cached.staleUntil) {
		return typed, EventStale
	}
	return zero, EventMiss
}

func runLoad[T any](ctx context.Context, load func(context.Context) (T, error)) (value any, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			value, err = nil, fmt.Errorf("swr: loader panicked: %v", recovered)
		}
	}()
	return load(ctx)
}

func (pending *call) wait(ctx context.Context) (any, error) {
	select {
	case <-pending.done:
		return pending.value, pending.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (c *Cache) finish(key cacheKey, pending *call, policy Policy) {
	c.mu.Lock()
	defer close(pending.done)
	defer c.mu.Unlock()
	current := c.inflight[key] == pending
	if current {
		defer c.dropCall(key)
	}
	succeeded := pending.err == nil
	if succeeded && current {
		c.commit(key, pending.value, policy)
	}
	if succeeded {
		return
	}
	if stale, ok := c.errorServable(key); ok {
		pending.value, pending.err = stale, nil
		c.emit(EventErrorServeStale, key)
	}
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
		key: key, value: value, freshUntil: fresh,
		staleUntil: fresh.Add(policy.SWR), errorUntil: fresh.Add(policy.staleIfError()),
	}
	if element := c.entries[key]; element != nil {
		element.Value = next
		c.order.MoveToBack(element)
	} else {
		c.trackSuffix(key)
		c.entries[key] = c.order.PushBack(next)
	}
	for c.order.Len() > c.capacity {
		oldest := c.order.Front()
		c.removeEntry(oldest)
		c.forgetSuffix(oldest.Value.(*entry).key)
	}
}

func (c *Cache) removeEntry(element *list.Element) {
	c.order.Remove(element)
	delete(c.entries, element.Value.(*entry).key)
}

func (c *Cache) dropCall(key cacheKey) {
	delete(c.inflight, key)
	c.forgetSuffix(key)
}

type Snapshot[T any] struct {
	Value T
	Found bool
	cache *Cache
	entry *entry
}

func Capture[T any](c *Cache, rawKey string) Snapshot[T] {
	key := cacheKey(rawKey)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries[key] == nil {
		// An expired placeholder lets invalidations fence cold writes as well.
		c.commit(key, nil, Policy{})
	}
	element := c.entries[key]
	if element == nil {
		return Snapshot[T]{}
	}
	value, event := lookup[T](c, key)
	return Snapshot[T]{Value: value, Found: event != EventMiss, cache: c, entry: element.Value.(*entry)}
}

func (s Snapshot[T]) Commit(value T, policy Policy) {
	if s.entry == nil {
		return
	}
	c, key := s.cache, s.entry.key
	c.mu.Lock()
	defer c.mu.Unlock()
	if current := c.entries[key]; current != nil && current.Value == s.entry {
		c.commit(key, value, policy)
		c.dropCall(key)
	}
}

func (c *Cache) Set(rawKey string, value any, policy Policy) {
	key := cacheKey(rawKey)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.commit(key, value, policy)
	c.dropCall(key)
}

func (c *Cache) Delete(rawKey string) {
	key := cacheKey(rawKey)
	c.mu.Lock()
	c.dropKey(key)
	c.forgetSuffix(key)
	c.mu.Unlock()
	c.emit(EventInvalidate, key)
}

func (c *Cache) Invalidate(prefixes ...string) {
	c.mu.Lock()
	dropped := c.invalidate(prefixes)
	c.mu.Unlock()
	for _, key := range dropped {
		c.emit(EventInvalidate, key)
	}
}

func (c *Cache) invalidate(prefixes []string) []cacheKey {
	var dropped []cacheKey
	var scanPrefixes []string
	for _, prefix := range prefixes {
		if isBucketPrefix(prefix) {
			dropped = c.dropBucket(cacheKey(prefix), dropped)
		} else {
			scanPrefixes = append(scanPrefixes, prefix)
		}
	}
	if len(scanPrefixes) > 0 {
		dropped = c.dropMatching(scanPrefixes, dropped)
	}
	return dropped
}

func (c *Cache) dropBucket(bucket cacheKey, dropped []cacheKey) []cacheKey {
	if c.dropKey(bucket) {
		dropped = append(dropped, bucket)
	}
	for _, key := range c.suffixes[bucket] {
		if c.dropKey(key) {
			dropped = append(dropped, key)
		}
	}
	delete(c.suffixes, bucket)
	return dropped
}

func (c *Cache) dropKey(key cacheKey) bool {
	delete(c.inflight, key)
	element := c.entries[key]
	if element == nil {
		return false
	}
	c.removeEntry(element)
	return true
}

func (c *Cache) dropMatching(prefixes []string, dropped []cacheKey) []cacheKey {
	matches := func(key cacheKey) bool {
		return slices.ContainsFunc(prefixes, func(prefix string) bool {
			return strings.HasPrefix(string(key), prefix)
		})
	}
	maps.DeleteFunc(c.inflight, func(key cacheKey, _ *call) bool { return matches(key) })
	for bucket, keys := range c.suffixes {
		c.setSuffixes(bucket, slices.DeleteFunc(keys, matches))
	}
	for key, element := range c.entries {
		if !matches(key) {
			continue
		}
		c.removeEntry(element)
		dropped = append(dropped, key)
	}
	return dropped
}

func (c *Cache) Clear() {
	c.mu.Lock()
	c.inflight = map[cacheKey]*call{}
	c.entries = map[cacheKey]*list.Element{}
	c.suffixes = nil
	c.order.Init()
	c.mu.Unlock()
	c.emit(EventInvalidate, "*")
}

func (c *Cache) hasKey(key cacheKey) bool {
	return c.entries[key] != nil || c.inflight[key] != nil
}

func (c *Cache) trackSuffix(key cacheKey) {
	bucket, ok := suffixBucket(key)
	if !ok || c.hasKey(key) {
		return
	}
	if c.suffixes == nil {
		c.suffixes = make(map[cacheKey][]cacheKey)
	}
	c.suffixes[bucket] = append(c.suffixes[bucket], key)
}

func (c *Cache) forgetSuffix(key cacheKey) {
	bucket, ok := suffixBucket(key)
	if !ok || c.hasKey(key) {
		return
	}
	keys := c.suffixes[bucket]
	if i := slices.Index(keys, key); i >= 0 {
		c.setSuffixes(bucket, slices.Delete(keys, i, i+1))
	}
}

func (c *Cache) setSuffixes(bucket cacheKey, keys []cacheKey) {
	if len(keys) == 0 {
		delete(c.suffixes, bucket)
		return
	}
	c.suffixes[bucket] = keys
}

func suffixBucket(key cacheKey) (cacheKey, bool) {
	family, rest, _ := strings.Cut(string(key), ":")
	i := strings.IndexByte(rest, ':')
	if i < 0 {
		return "", false
	}
	return key[:len(family)+1+i], true
}

func isBucketPrefix(prefix string) bool {
	_, id, _ := strings.Cut(prefix, ":")
	return id != "" && strings.IndexByte(id, ':') < 0
}
