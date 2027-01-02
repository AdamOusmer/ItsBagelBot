// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package session

import (
	"context"
	"math"
	"strconv"
	"sync"
	"time"

	"ItsBagelBot/pkg/valkey"

	"ItsBagelBot/web/console/platform/resilience"

	valkey_go "github.com/valkey-io/valkey-go"
	"go.uber.org/zap"
)

const (
	revocationTimeout = 200 * time.Millisecond
	readCacheTTL      = 2 * time.Second
	readCacheMax      = 10_000
	localRevokeTTL    = 10 * time.Second

	streamLifetime      = 5 * time.Minute
	streamCheckInterval = 5 * time.Second
)

type stamped[T any] struct {
	value T
	at    time.Time
}

type stampedMap[T any] struct {
	entries map[string]stamped[T]
	ttl     time.Duration
}

func newStampedMap[T any](ttl time.Duration) stampedMap[T] {
	return stampedMap[T]{entries: map[string]stamped[T]{}, ttl: ttl}
}

func (m stampedMap[T]) live(key string, now time.Time) (T, bool) {
	entry, ok := m.entries[key]
	if !ok || now.Sub(entry.at) >= m.ttl {
		var zero T
		return zero, false
	}
	return entry.value, true
}

func (m stampedMap[T]) put(key string, value T, now time.Time) {
	for stale, entry := range m.entries {
		if now.Sub(entry.at) >= m.ttl || len(m.entries) > readCacheMax {
			delete(m.entries, stale)
		}
	}
	m.entries[key] = stamped[T]{value: value, at: now}
}

type Revocations struct {
	client  valkey_go.Client
	breaker *resilience.Breaker
	log     *zap.Logger

	mu      sync.Mutex
	reads   stampedMap[valkey.Revocation]
	revokes stampedMap[int64]
}

func NewRevocations(client valkey_go.Client, log *zap.Logger) *Revocations {
	return &Revocations{
		client:  client,
		breaker: resilience.NewBreaker(3, 5*time.Second),
		log:     log,
		reads:   newStampedMap[valkey.Revocation](readCacheTTL),
		revokes: newStampedMap[int64](localRevokeTTL),
	}
}

func (r *Revocations) Healthy() bool { return !r.breaker.Open() }

func (r *Revocations) remember(key string, epoch int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.revokes.put(key, epoch, time.Now())
}

func (r *Revocations) persist(ctx context.Context, failure string, write func(context.Context) error) {
	_, err := resilience.Do(ctx, r.breaker, revocationTimeout, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, write(ctx)
	})
	if err != nil {
		r.log.Warn(failure, zap.Error(err))
	}
}

func ttlSeconds(ttl time.Duration) int64 { return max(1, int64(ttl/time.Second)) }

func (r *Revocations) Revoke(ctx context.Context, sid string, ttl time.Duration) {
	r.remember("sid:"+sid, math.MaxInt64)
	r.persist(ctx, "session revoke failed", func(ctx context.Context) error {
		return valkey.RevokeConsoleSession(ctx, r.client, sid, ttlSeconds(ttl))
	})
}

func (r *Revocations) RevokeAll(ctx context.Context, userID string, ttl time.Duration) {
	at := time.Now().Unix()
	r.remember("all:"+userID, at)
	r.persist(ctx, "revoke all sessions failed", func(ctx context.Context) error {
		return valkey.RevokeConsoleUser(ctx, r.client, valkey.UserRevocation{
			UserID: userID, AtUnixSeconds: strconv.FormatInt(at, 10), TTLSeconds: ttlSeconds(ttl),
		})
	})
}

func (r *Revocations) revokedHere(s Session, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, key := range []string{"sid:" + s.SID, "all:" + s.UserID} {
		if epoch, ok := r.revokes.live(key, now); ok && s.IssuedAt < epoch {
			return true
		}
	}
	return false
}

func readKey(s Session) string { return s.UserID + "\x00" + s.SID }

func (r *Revocations) cachedRead(s Session, now time.Time) (valkey.Revocation, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.reads.live(readKey(s), now)
}

func (r *Revocations) read(ctx context.Context, s Session) (valkey.Revocation, error) {
	now := time.Now()
	if found, ok := r.cachedRead(s, now); ok {
		return found, nil
	}
	found, err := resilience.Do(ctx, r.breaker, revocationTimeout, func(ctx context.Context) (valkey.Revocation, error) {
		return valkey.ReadConsoleRevocation(ctx, r.client, s.SID, s.UserID)
	})
	if err != nil {
		return found, err
	}
	r.mu.Lock()
	r.reads.put(readKey(s), found, now)
	r.mu.Unlock()
	return found, nil
}

func revokedBy(found valkey.Revocation, s Session) bool {
	if found.SessionRevoked {
		return true
	}
	at, err := strconv.ParseInt(found.AllRevokedAt, 10, 64)
	return err == nil && s.IssuedAt < at
}

func (r *Revocations) IsRevoked(ctx context.Context, s Session) bool {
	if r.accountRevoked(ctx, s) {
		return true
	}
	if !s.Impersonating() {
		return false
	}
	s.UserID = s.ImpersonatorID
	return r.accountRevoked(ctx, s)
}

func (r *Revocations) StreamContext(ctx context.Context, s Session) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(ctx, streamLifetime)
	go func() {
		ticker := time.NewTicker(streamCheckInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if r.IsRevoked(ctx, s) {
					cancel()
				}
			}
		}
	}()
	return ctx, cancel
}

func (r *Revocations) accountRevoked(ctx context.Context, s Session) bool {
	if r.revokedHere(s, time.Now()) {
		return true
	}
	found, err := r.read(ctx, s)
	if err != nil {
		r.log.Warn("session revocation read failed, failing open", zap.Error(err))
		return false
	}
	return revokedBy(found, s)
}
