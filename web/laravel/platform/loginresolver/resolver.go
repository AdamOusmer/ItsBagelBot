// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package loginresolver

import (
	"container/list"
	"context"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	FoundTTL              = 10 * time.Minute
	MissingTTL            = time.Minute
	MaxCachedLogins       = 5000
	MinLoginLength        = 4
	BucketCapacity        = 30
	BucketRefillPerSecond = 0.5
)

type Kind string

const (
	Found   Kind = "found"
	Missing Kind = "missing"
	Busy    Kind = "busy"
	Failed  Kind = "error"
)

type Result[V any] struct {
	Kind  Kind
	Value V
}

type Lookup[V any] func(ctx context.Context, login string) (value V, found bool, err error)

type Options[V any] struct {
	Lookup     Lookup[V]
	FoundTTL   time.Duration
	Now        func() time.Time
	MaxEntries int
}

type loginKey string

type entry[V any] struct {
	login     loginKey
	value     V
	found     bool
	expiresAt time.Time
}

type call[V any] struct {
	done   chan struct{}
	result Result[V]
}

type Resolver[V any] struct {
	lookup     Lookup[V]
	foundTTL   time.Duration
	now        func() time.Time
	maxEntries int

	mu         sync.Mutex
	entries    map[loginKey]*list.Element
	order      *list.List
	inflight   map[loginKey]*call[V]
	tokens     float64
	refilledAt time.Time
}

func New[V any](opts Options[V]) *Resolver[V] {
	r := &Resolver[V]{
		lookup: opts.Lookup, foundTTL: opts.FoundTTL, now: opts.Now, maxEntries: opts.MaxEntries,
		entries: map[loginKey]*list.Element{}, order: list.New(), inflight: map[loginKey]*call[V]{}, tokens: BucketCapacity,
	}
	if r.foundTTL == 0 {
		r.foundTTL = FoundTTL
	}
	if r.now == nil {
		r.now = time.Now
	}
	if r.maxEntries == 0 {
		r.maxEntries = MaxCachedLogins
	}
	r.refilledAt = r.now()
	return r
}

func (r *Resolver[V]) takeToken() bool {
	at := r.now()
	r.tokens = min(BucketCapacity, r.tokens+at.Sub(r.refilledAt).Seconds()*BucketRefillPerSecond)
	r.refilledAt = at
	if r.tokens < 1 {
		return false
	}
	r.tokens--
	return true
}

func settled[V any](value V, found bool) Result[V] {
	if !found {
		return Result[V]{Kind: Missing}
	}
	return Result[V]{Kind: Found, Value: value}
}

func (r *Resolver[V]) cached(login loginKey) (Result[V], bool) {
	element, ok := r.entries[login]
	if !ok {
		return Result[V]{}, false
	}
	hit := element.Value.(*entry[V])
	if hit.expiresAt.After(r.now()) {
		return settled(hit.value, hit.found), true
	}
	r.forget(login)
	return Result[V]{}, false
}

func (r *Resolver[V]) forget(login loginKey) {
	if element, ok := r.entries[login]; ok {
		r.order.Remove(element)
		delete(r.entries, login)
	}
}

func (r *Resolver[V]) remember(login loginKey, value V, found bool) {
	r.forget(login)
	if len(r.entries) >= r.maxEntries {
		r.forget(r.order.Front().Value.(*entry[V]).login)
	}
	ttl := MissingTTL
	if found {
		ttl = r.foundTTL
	}
	r.entries[login] = r.order.PushBack(&entry[V]{login: login, value: value, found: found, expiresAt: r.now().Add(ttl)})
}

func (r *Resolver[V]) fetch(ctx context.Context, login loginKey, started *call[V]) {
	value, found, err := r.lookup(ctx, string(login))
	r.mu.Lock()
	defer r.mu.Unlock()
	current := r.inflight[login] == started
	started.result = Result[V]{Kind: Failed}
	if err == nil {
		started.result = settled(value, found)
		if current {
			r.remember(login, value, found)
		}
	}
	if current {
		delete(r.inflight, login)
	}
	close(started.done)
}

func (r *Resolver[V]) begin(login loginKey) (Result[V], *call[V], bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if hit, ok := r.cached(login); ok {
		return hit, nil, false
	}
	if pending := r.inflight[login]; pending != nil {
		return Result[V]{}, pending, false
	}
	if !r.takeToken() {
		return Result[V]{Kind: Busy}, nil, false
	}
	started := &call[V]{done: make(chan struct{})}
	r.inflight[login] = started
	return Result[V]{}, started, true
}

func (c *call[V]) wait(ctx context.Context) Result[V] {
	select {
	case <-c.done:
		return c.result
	case <-ctx.Done():
		return Result[V]{Kind: Failed}
	}
}

func (r *Resolver[V]) Resolve(ctx context.Context, rawLogin string) Result[V] {
	if utf8.RuneCountInString(rawLogin) < MinLoginLength {
		return Result[V]{Kind: Missing}
	}
	login := loginKey(rawLogin)
	hit, started, owner := r.begin(login)
	if started == nil {
		return hit
	}
	if owner {
		r.fetch(context.WithoutCancel(ctx), login, started)
	}
	return started.wait(ctx)
}

func (r *Resolver[V]) Invalidate(logins []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, raw := range logins {
		r.forget(loginKey(raw))
		delete(r.inflight, loginKey(raw))
	}
}
