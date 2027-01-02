// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package store

import (
	"context"
	"time"

	"ItsBagelBot/pkg/valkey"
)

func (c CacheStore) CompareAndSwap(ctx context.Context, key string, old, value []byte, ttl time.Duration) (bool, error) {
	return valkey.CASDocument{Key: c.backend.cacheKey(key), TTL: ttl}.Swap(ctx, c.backend.Client(ctx), string(old), string(value))
}
