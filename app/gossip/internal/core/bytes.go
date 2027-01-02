// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package core

import (
	"ItsBagelBot/pkg/codec"
	"context"
	"time"
)

const swrRefreshTimeout = 15 * time.Second

func CachedBytes(ctx context.Context, c *Cache, key string, admit func(context.Context) error, build func(context.Context) ([]byte, time.Duration, error)) ([]byte, error) {
	f := byteFlight{build: build}
	return cacheFlight[[]byte, byteFlight]{cache: c, key: key, admit: admit, source: f}.resolve(ctx)
}

type byteFlight struct {
	build func(context.Context) ([]byte, time.Duration, error)
}

func (f byteFlight) refetch(ctx context.Context, c *Cache, key string) (any, error) {
	payload, ttl, err := f.build(ctx)
	if err != nil {
		return nil, err
	}
	c.storeEntry(ctx, key, payload, ttl)
	return payload, nil
}

func CachedBytesFresh(ctx context.Context, c *Cache, key string, admit func(context.Context) error, build func(context.Context) ([]byte, time.Duration, error)) ([]byte, error) {
	ctx = context.WithValue(ctx, cacheGenerationKey{}, c.snapshot(ctx, key))
	RecordCacheOutcome(ctx, "miss")
	if err := spend(ctx, admit); err != nil {
		RecordFetchError(ctx, err)
		return nil, err
	}
	payload, ttl, err := build(ctx)
	if err != nil {
		RecordFetchError(ctx, err)
		return nil, err
	}
	c.storeEntry(ctx, key, payload, ttl)
	return payload, nil
}

func (byteFlight) decode(b []byte) (envelope[[]byte], bool) {
	fresh, payload, valid := unwrapEntry(b)
	return envelope[[]byte]{value: payload, fresh: fresh}, valid
}

func spend(ctx context.Context, admit func(context.Context) error) error {
	if admit == nil {
		return nil
	}
	return admit(ctx)
}

func MarshalReply(v any) ([]byte, error) { return codec.Marshal(v) }

func StoreCachedBytes(ctx context.Context, c *Cache, entry BytesEntry) {
	c.storeEntry(ctx, entry.Key, entry.Value, entry.TTL)
}

type BytesEntry struct {
	Key   string
	Value []byte
	TTL   time.Duration
}
