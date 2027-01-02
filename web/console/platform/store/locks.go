// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package store

import (
	"context"
	"time"

	"ItsBagelBot/pkg/valkey"
)

func (c CacheStore) AcquireLock(ctx context.Context, name, owner string, ttl time.Duration) (bool, error) {
	return valkey.NewOwnerLock(c.backend.Client(ctx), c.backend.lockKey(name), owner).AcquireOrRenew(ctx, ttl)
}

func (c CacheStore) ReleaseLock(ctx context.Context, name, owner string) (bool, error) {
	if owner == "" {
		return valkey.NewKV(c.backend.Client(ctx)).DelCount(ctx, c.backend.lockKey(name))
	}
	return valkey.NewOwnerLock(c.backend.Client(ctx), c.backend.lockKey(name), owner).ReleaseHeld(ctx)
}

func (c CacheStore) LockOwner(ctx context.Context, name string) (string, error) {
	return valkey.NewKV(c.backend.Client(ctx)).ReadString(ctx, c.backend.lockKey(name))
}
