// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package fabric

import (
	"context"
	"slices"
	"sync"
	"time"

	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/pkg/bus"

	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/swr"
)

const (
	maxKeys      = 8
	maxKeyLength = 64
)

func policy(fresh, window, onError time.Duration) swr.Policy {
	return swr.Policy{Fresh: fresh, SWR: window, StaleIfError: onError}
}

var (
	PolicyLive      = policy(time.Second, 2*time.Second, 0)
	PolicyAdminRead = policy(5*time.Second, 30*time.Second, 0)
	PolicyAdminPage = policy(3*time.Second, 30*time.Second, 0)
	PolicyEntity    = policy(2*time.Minute, 10*time.Minute, 10*time.Minute)
	PolicySecurity  = policy(time.Minute, 2*time.Minute, 5*time.Minute)
	PolicyProjected = policy(10*time.Minute, 30*time.Minute, 0)
	PolicyBoard     = policy(time.Second, 2*time.Second, 5*time.Minute)
	PolicyGovee     = policy(time.Minute, 10*time.Minute, 10*time.Minute)
)

type Key[T any] struct {
	Prefix string
	Policy swr.Policy
}

func (k Key[T]) For(id string) string { return k.Prefix + ":" + id }

var silentScopes = []invalidate.Scope{invalidate.ScopeLive, invalidate.ScopeFetches}

type Applied struct {
	Scope    invalidate.Scope
	ID       string
	Prefixes []string
	Keys     []string
}

type Fabric struct {
	Cache  *swr.Cache
	prefix string
	rpc    *rpc.Client
	hub    *bus.Invalidations

	hubOnce sync.Once
	scopes  Scopes

	mu       sync.Mutex
	started  bool
	renames  []func(userID string, logins []string)
	freezes  []func(userID string)
	observed []func(Applied)
	signals  map[invalidate.Scope]map[chan struct{}]struct{}
}

func New(capacity int, invalidationPrefix string, client *rpc.Client, scopes Scopes) *Fabric {
	return &Fabric{Cache: swr.New(capacity, nil), prefix: invalidationPrefix, rpc: client, scopes: scopes}
}

func Read[T any](ctx context.Context, f *Fabric, key Key[T], id string, load func(context.Context) (T, error)) (T, error) {
	return swr.Load(ctx, f.Cache, key.For(id), key.Policy, load)
}

func Commit[T any](f *Fabric, key Key[T], id string, value T) {
	f.Cache.Set(key.For(id), value, key.Policy)
}

func ReadKey[T any](ctx context.Context, f *Fabric, rawKey string, policy swr.Policy, load func(context.Context) (T, error)) (T, error) {
	return swr.Load(ctx, f.Cache, rawKey, policy, load)
}

func (f *Fabric) Invalidate(prefixes ...string) {
	f.Cache.Invalidate(prefixes...)
}

func (f *Fabric) OnRename(handler func(userID string, logins []string)) {
	f.mu.Lock()
	f.renames = append(f.renames, handler)
	f.mu.Unlock()
}

func (f *Fabric) OnLoyaltyFreeze(handler func(userID string)) {
	f.mu.Lock()
	f.freezes = append(f.freezes, handler)
	f.mu.Unlock()
}

func (f *Fabric) OnApplied(handler func(Applied)) {
	f.mu.Lock()
	f.observed = append(f.observed, handler)
	f.mu.Unlock()
}

type WatchSet []invalidate.Scope

// WatchScopes coalesces invalidations, including silent scopes, after cache eviction.
func (f *Fabric) WatchScopes(scopes WatchSet) (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.signals == nil {
		f.signals = make(map[invalidate.Scope]map[chan struct{}]struct{})
	}
	scopes = slices.Clone(scopes)
	for _, scope := range scopes {
		if f.signals[scope] == nil {
			f.signals[scope] = make(map[chan struct{}]struct{})
		}
		f.signals[scope][ch] = struct{}{}
	}
	return ch, func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		for _, scope := range scopes {
			delete(f.signals[scope], ch)
			if len(f.signals[scope]) == 0 {
				delete(f.signals, scope)
			}
		}
	}
}

func parseKeys(raw []string) []string {
	var keys []string
	for _, key := range raw {
		if len(keys) >= maxKeys {
			break
		}
		if key != "" && len(key) <= maxKeyLength {
			keys = append(keys, key)
		}
	}
	return keys
}

func (f *Fabric) Apply(msg bus.InvalidationMessage) {
	keys := parseKeys(msg.Keys)
	prefixes := f.route(msg.Scope)(msg.BroadcasterID, keys)
	if msg.BroadcasterID == "*" {
		for i, prefix := range prefixes {
			prefixes[i] = widen(prefix)
		}
	}
	if len(prefixes) > 0 {
		f.Cache.Invalidate(prefixes...)
	}
	f.announce(Applied{Scope: msg.Scope, ID: msg.BroadcasterID, Prefixes: prefixes, Keys: keys})
}

func (f *Fabric) announce(event Applied) {
	f.mu.Lock()
	for ch := range f.signals[event.Scope] {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
	renames, freezes, observed := slices.Clone(f.renames), slices.Clone(f.freezes), slices.Clone(f.observed)
	f.mu.Unlock()
	notifyRenamed(renames, event)
	notifyFrozen(freezes, event)
	if len(event.Prefixes) == 0 || slices.Contains(silentScopes, event.Scope) {
		return
	}
	for _, handler := range observed {
		handler(event)
	}
}

func notifyRenamed(handlers []func(userID string, logins []string), event Applied) {
	logins := renamedLogins(event.Keys)
	if event.Scope != invalidate.ScopeRename || len(logins) == 0 {
		return
	}
	for _, handler := range handlers {
		handler(event.ID, logins)
	}
}

func notifyFrozen(handlers []func(userID string), event Applied) {
	if event.Scope != invalidate.ScopeLoyalty || !slices.Contains(event.Keys, invalidate.LoyaltyFreezeMarker) {
		return
	}
	for _, handler := range handlers {
		handler(event.ID)
	}
}

func (f *Fabric) Start() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.started {
		return nil
	}
	hub := f.invalidations()
	if err := hub.WatchAll(f.Apply); err != nil {
		return err
	}
	hub.WatchGap(f.Cache.Clear)
	f.started = true
	return nil
}

func (f *Fabric) invalidations() *bus.Invalidations {
	f.hubOnce.Do(func() { f.hub = f.rpc.Invalidations(f.prefix) })
	return f.hub
}

func (f *Fabric) EvictRenamed(userID string, logins []string) {
	f.Cache.Invalidate(renamedKeys(userID, logins)...)
	f.announce(Applied{Scope: invalidate.ScopeRename, ID: userID, Keys: logins})
}

func (f *Fabric) InvalidateUser(userID string) {
	f.Cache.Invalidate(userPrefixes(userID)...)
}
