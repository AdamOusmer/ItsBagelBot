// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package store

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"errors"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/session"
	"go.laravel.com/web"

	"ItsBagelBot/pkg/valkey"
	bagelsession "ItsBagelBot/web/console/platform/session"

	valkey_go "github.com/valkey-io/valkey-go"
)

const Driver = "valkey"

const flushScanCount = 500

type Backend struct {
	Prefix string
	Client func(context.Context) valkey_go.Client
}

func (b Backend) sessionKey(id string) string { return b.Prefix + "session:" + id }
func (b Backend) cacheKey(key string) string  { return b.Prefix + "cache:" + key }
func (b Backend) lockKey(name string) string  { return b.Prefix + "lock:" + name }

type SessionStore struct {
	lifetime time.Duration
	backend  Backend
}

var _ session.Store = (*SessionStore)(nil)

func NewSessionStore(lifetime time.Duration, b Backend) *SessionStore {
	return &SessionStore{lifetime: lifetime, backend: b}
}

type sessionRead struct {
	id      string
	payload []byte
}

type sessionReadKey struct{}

func RememberSessionReads() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		return next(r.WithContext(context.WithValue(r.Context(), sessionReadKey{}, &sessionRead{})))
	})
}

func (s *SessionStore) Read(ctx context.Context, id string) ([]byte, error) {
	at := valkey.Key{Name: s.backend.sessionKey(id), TTL: s.lifetime}
	payload, found, err := valkey.NewKV(s.backend.Client(ctx)).TouchBytes(ctx, at)
	if !found {
		return nil, err
	}
	if read, ok := ctx.Value(sessionReadKey{}).(*sessionRead); ok {
		*read = sessionRead{id: id, payload: payload}
	}
	return payload, err
}

// The framework encodes session maps in random key order, so compare canonical forms.
func canonical(payload []byte) []byte {
	value, err := jsontext.AppendFormat(nil, payload,
		jsontext.CanonicalizeRawInts(true),
		jsontext.CanonicalizeRawFloats(true),
		jsontext.ReorderRawObjects(true),
	)
	if err != nil {
		return nil
	}
	return value
}

func readUnchanged(ctx context.Context, written sessionRead) bool {
	read, _ := ctx.Value(sessionReadKey{}).(*sessionRead)
	return read.holds(written)
}

func (read *sessionRead) holds(written sessionRead) bool {
	if read == nil || read.id != written.id {
		return false
	}
	if bytes.Equal(read.payload, written.payload) {
		return jsontext.Value(written.payload).IsValid()
	}
	stored := canonical(read.payload)
	return stored != nil && bytes.Equal(stored, canonical(written.payload))
}

// Existing keeps a concurrent sign-out signed out; do not write unconditionally.
func (s *SessionStore) Write(ctx context.Context, id string, payload []byte, write session.Write) error {
	if write.Existing && readUnchanged(ctx, sessionRead{id: id, payload: payload}) {
		return nil
	}
	kv, at := valkey.NewKV(s.backend.Client(ctx)), valkey.Key{Name: s.backend.sessionKey(id), TTL: s.lifetime}
	if write.Existing {
		_, err := kv.UpdateBytes(ctx, at, payload)
		return err
	}
	if !bagelsession.HoldsData(payload) {
		return nil
	}
	return kv.SetBytes(ctx, at, payload)
}

func (s *SessionStore) Destroy(ctx context.Context, id string) error {
	return valkey.DelKeys(context.WithoutCancel(ctx), s.backend.Client(ctx), s.backend.sessionKey(id))
}

type CacheStore struct {
	backend Backend
}

var _ cache.Store = CacheStore{}

func NewCacheStore(b Backend) CacheStore { return CacheStore{backend: b} }

func (c CacheStore) Get(ctx context.Context, key string) ([]byte, error) {
	value, found, err := valkey.NewKV(c.backend.Client(ctx)).ReadBytes(ctx, c.backend.cacheKey(key))
	if !found {
		return nil, err
	}
	return value, err
}

func (c CacheStore) Put(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return valkey.NewKV(c.backend.Client(ctx)).SetBytes(ctx, valkey.Key{Name: c.backend.cacheKey(key), TTL: ttl}, value)
}

func (c CacheStore) Increment(ctx context.Context, key string, by int64) (int64, bool, error) {
	total, found, err := valkey.IncrementExisting(ctx, c.backend.Client(ctx), c.backend.cacheKey(key), by)
	if errors.Is(err, valkey.ErrNotInteger) {
		return 0, false, cache.ErrNotInteger
	}
	return total, found, err
}

func (c CacheStore) Forget(ctx context.Context, key string) error {
	return valkey.DelKeys(ctx, c.backend.Client(ctx), c.backend.cacheKey(key))
}

// Flush must stay prefix-scoped: the same Valkey holds sessions and every service's keys.
func (c CacheStore) Flush(ctx context.Context) error {
	return valkey.ScanUnlink{Match: c.backend.cacheKey("*"), Count: flushScanCount}.Run(ctx, c.backend.Client(ctx))
}
