// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package core

import (
	"ItsBagelBot/pkg/codec"
	pkg_valkey "ItsBagelBot/pkg/valkey"
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/valkey-io/valkey-go"
	"golang.org/x/sync/singleflight"
)

type Store interface {
	Increment(context.Context, string, time.Duration) (int64, error)
	ExtendCooldown(context.Context, string, time.Duration) error
	Get(ctx context.Context, key string) ([]byte, bool, error)
	// val may be a pooled buffer recycled once Set returns; implementations must not retain it.
	Set(ctx context.Context, key string, val []byte, ttl time.Duration) error
	SetNX(ctx context.Context, key string, ttl time.Duration) (bool, error)
	Del(ctx context.Context, key string) error
}

type ValkeyStore struct {
	c  valkey.Client
	kv pkg_valkey.KV
}

func NewValkeyStore(c valkey.Client) *ValkeyStore {
	return &ValkeyStore{c: c, kv: pkg_valkey.NewKV(c)}
}

func (s *ValkeyStore) Get(ctx context.Context, key string) ([]byte, bool, error) {
	b, found, err := s.kv.ReadBytes(ctx, key)
	if err != nil || !found {
		return nil, false, err
	}
	b, err = codec.Unpack(b)
	if err != nil {
		_ = s.Del(ctx, key)
		return nil, false, err
	}
	return b, true, nil
}

func (s *ValkeyStore) Set(ctx context.Context, key string, val []byte, ttl time.Duration) error {
	return s.kv.SetBytes(ctx, pkg_valkey.Key{Name: key, TTL: ttl}, codec.Pack(val))
}

func (s *ValkeyStore) Increment(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	return pkg_valkey.Incr(ctx, pkg_valkey.Primary(s.c), key, ttl)
}

func (s *ValkeyStore) ExtendCooldown(ctx context.Context, key string, wait time.Duration) error {
	return s.kv.ExtendCooldown(ctx, key, wait)
}

func (s *ValkeyStore) SetNX(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	return pkg_valkey.ClaimOnce(ctx, s.c, key, ttl)
}

func (s *ValkeyStore) Del(ctx context.Context, key string) error {
	return s.kv.Del(ctx, key)
}

type Cache struct {
	store      Store
	sf         singleflight.Group
	refreshing sync.Map
	stripes    [256]cacheStripe
}

func NewCache(store Store) *Cache {
	return &Cache{store: store}
}

const maxStaleWindow = 24 * time.Hour

func storedTTL(fresh time.Duration) time.Duration {
	return fresh + min(fresh, maxStaleWindow)
}

func Key(provider, endpoint, id string) string {
	return "gossip:" + provider + ":" + endpoint + ":" + id
}

func CacheID(parts ...string) string {
	folded := make([]string, len(parts))
	for i, part := range parts {
		folded[i] = LowerASCII(strings.TrimSpace(part))
	}
	return strings.Join(folded, ":")
}

func LowerASCII(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, s)
}

type cacheEnvelope[T any] struct {
	Value T              `json:"v"`
	Error *UpstreamError `json:"e,omitempty"`
	Fresh int64          `json:"f,omitempty"`
}

type envelope[T any] struct {
	value    T
	negative *UpstreamError
	fresh    int64
}

func (e envelope[T]) stale() bool { return time.Now().UnixMilli() >= e.fresh }

func (envelopeFlight[T]) decode(b []byte) (out envelope[T], ok bool) {
	var probe struct {
		Value codec.RawMessage `json:"v"`
		Error *UpstreamError   `json:"e"`
		Fresh int64            `json:"f"`
	}
	if err := codec.Unmarshal(b, &probe); err != nil {
		return out, false
	}
	out.fresh = probe.Fresh
	if probe.Error != nil && probe.Error.Status != 0 {
		out.negative = probe.Error
		return out, true
	}
	if len(probe.Value) == 0 {
		return out, false
	}
	if err := codec.Unmarshal(probe.Value, &out.value); err != nil {
		return envelope[T]{}, false
	}
	return out, true
}

func Cached[T any](ctx context.Context, c *Cache, key string, ttl, negativeTTL time.Duration, admit func(context.Context) error, fetch func(context.Context) (T, error)) (T, error) {
	f := envelopeFlight[T]{ttl: ttl, negativeTTL: negativeTTL, fetch: fetch}
	return cacheFlight[T, envelopeFlight[T]]{cache: c, key: key, admit: admit, source: f}.resolve(ctx)
}

type envelopeFlight[T any] struct {
	ttl         time.Duration
	negativeTTL time.Duration
	fetch       func(context.Context) (T, error)
}

func (e envelope[T]) answer() (T, error) {
	if e.negative != nil {
		var zero T
		return zero, e.negative
	}
	return e.value, nil
}

func (f envelopeFlight[T]) refetch(ctx context.Context, c *Cache, key string) (any, error) {
	v, ferr := f.fetch(ctx)
	RecordFetchError(ctx, ferr)
	env, cacheTTL, err := f.envelopeFor(v, ferr)
	if err != nil {
		return nil, err
	}
	c.storeEnvelope(ctx, key, env, cacheTTL)
	if env.Error != nil {
		return v, env.Error
	}
	return v, nil
}

func (f envelopeFlight[T]) envelopeFor(v T, ferr error) (cacheEnvelope[T], time.Duration, error) {
	if ferr == nil {
		return cacheEnvelope[T]{Value: v, Fresh: time.Now().Add(f.ttl).UnixMilli()}, storedTTL(f.ttl), nil
	}
	if ue := cacheableAbsence(ferr); ue != nil {
		return cacheEnvelope[T]{Error: ue}, f.negativeTTL, nil
	}
	return cacheEnvelope[T]{}, 0, ferr
}

func cacheableAbsence(err error) *UpstreamError {
	var ue *UpstreamError
	if !errors.As(err, &ue) {
		return nil
	}
	if ue.Status == 404 || ue.Status == 400 {
		return ue
	}
	return nil
}

type StoreRequest[T any] struct {
	Key         string
	TTL         time.Duration
	NegativeTTL time.Duration
	Value       T
	Err         error
}

func StoreCached[T any](ctx context.Context, c *Cache, req StoreRequest[T]) {
	f := envelopeFlight[T]{ttl: req.TTL, negativeTTL: req.NegativeTTL}
	env, storeTTL, err := f.envelopeFor(req.Value, req.Err)
	if err != nil {
		return
	}
	c.storeEnvelope(ctx, req.Key, env, storeTTL)
}

func (c *Cache) storeEnvelope(ctx context.Context, key string, env any, ttl time.Duration) {
	b, err := codec.Marshal(env)
	if err == nil {
		err = c.set(ctx, key, b, ttl)
	}
	RecordCacheError(ctx, "write", err)
}

func (c *Cache) GetJSON(ctx context.Context, key string, out any) (bool, error) {
	b, ok, err := c.store.Get(ctx, key)
	if err != nil || !ok {
		return false, err
	}
	if err := codec.Unmarshal(b, out); err != nil {
		return false, err
	}
	return true, nil
}

func (c *Cache) SetJSON(ctx context.Context, key string, v any, ttl time.Duration) error {
	b, err := codec.Marshal(v)
	if err != nil {
		return err
	}
	return c.set(ctx, key, b, ttl)
}

func (c *Cache) DelJSON(ctx context.Context, key string) error {
	stripe := c.stripe(key)
	stripe.Lock()
	defer stripe.Unlock()
	stripe.generation.Add(1)
	return c.store.Del(ctx, key)
}

func (c *Cache) Exists(ctx context.Context, key string) (bool, error) {
	_, found, err := c.store.Get(ctx, key)
	return found, err
}

func (c *Cache) Claim(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	return c.store.SetNX(ctx, key, ttl)
}

func (c *Cache) Increment(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	stripe := c.stripe(key)
	stripe.Lock()
	defer stripe.Unlock()
	stripe.generation.Add(1)
	return c.store.Increment(ctx, key, ttl)
}

func (c *Cache) ExtendCooldown(ctx context.Context, key string, wait time.Duration) error {
	stripe := c.stripe(key)
	stripe.Lock()
	defer stripe.Unlock()
	stripe.generation.Add(1)
	return c.store.ExtendCooldown(ctx, key, wait)
}

type RefreshPolicy struct {
	Key         string
	TTL         time.Duration
	NegativeTTL time.Duration
	MaxAge      time.Duration
	Admit       func(context.Context) error
}

func CachedWithin[T any](ctx context.Context, c *Cache, policy RefreshPolicy, fetch func(context.Context) (T, error)) (T, error) {
	f := envelopeFlight[T]{ttl: policy.TTL, negativeTTL: policy.NegativeTTL, fetch: fetch}
	return cacheFlight[T, envelopeFlight[T]]{
		cache: c, key: policy.Key, admit: policy.Admit, source: f,
		minFresh: time.Now().Add(policy.TTL - policy.MaxAge).UnixMilli(),
	}.resolve(ctx)
}
