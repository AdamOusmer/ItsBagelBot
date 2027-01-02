// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package store_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	valkey_go "github.com/valkey-io/valkey-go"
	"go.laravel.com/session"
	"go.laravel.com/web"

	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/platform/store"
	"ItsBagelBot/web/dashboard/services"
	"ItsBagelBot/web/dashboard/tests"
)

func testBackend() store.Backend {
	return store.Backend{
		Prefix: "laravel:",
		Client: func(ctx context.Context) valkey_go.Client { return services.From(ctx).Valkey },
	}
}

func TestSessionStoreUpdatesOnlyLiveSessions(t *testing.T) {
	ctx := tests.New(t).Context()
	sessions := store.NewSessionStore(time.Minute, testBackend())

	if err := sessions.Write(ctx, "sid-1", []byte("a"), session.Write{}); err != nil {
		t.Fatal(err)
	}
	if got, _ := sessions.Read(ctx, "sid-1"); string(got) != "a" {
		t.Fatalf("read = %q", got)
	}
	if err := sessions.Destroy(ctx, "sid-1"); err != nil {
		t.Fatal(err)
	}
	if err := sessions.Write(ctx, "sid-1", []byte("b"), session.Write{Existing: true}); err != nil {
		t.Fatal(err)
	}
	if got, _ := sessions.Read(ctx, "sid-1"); got != nil {
		t.Fatalf("update-only write recreated a destroyed session: %q", got)
	}
}

func TestSessionStoreEndsASessionAfterTheVisitorLeaves(t *testing.T) {
	ctx := tests.New(t).Context()
	sessions, id := store.NewSessionStore(time.Minute, testBackend()), consoletest.UniqueID()
	if err := sessions.Write(ctx, id, []byte("a"), session.Write{}); err != nil {
		t.Fatal(err)
	}
	gone, leave := context.WithCancel(ctx)
	leave()

	if err := sessions.Destroy(gone, id); err != nil {
		t.Fatal(err)
	}
	if got, err := sessions.Read(ctx, id); err != nil || got != nil {
		t.Fatalf("read = %q, %v, want the session gone", got, err)
	}
}

func TestSessionStoreKeepsOnlyNewSessionsHoldingData(t *testing.T) {
	ctx := tests.New(t).Context()
	sessions := store.NewSessionStore(time.Minute, testBackend())
	cases := []struct {
		payload string
		kept    bool
	}{
		{`{"token":"t","data":{},"previous_url":"/login"}`, false},
		{`{"token":"t","data":{"bagel":{"user_id":"1"}}}`, true},
		{`{"token":"t","data":{"_flash":{"form":{"status":401}}},"flash_new":["_flash"]}`, true},
	}
	for _, c := range cases {
		id := consoletest.UniqueID()
		if err := sessions.Write(ctx, id, []byte(c.payload), session.Write{}); err != nil {
			t.Fatal(err)
		}
		if got, _ := sessions.Read(ctx, id); (got != nil) != c.kept {
			t.Fatalf("%s kept = %v", c.payload, got != nil)
		}
	}
}

func TestSessionStoreSkipsUnchangedWritesAndRefreshesOnRead(t *testing.T) {
	ctx := tests.New(t).Context()
	sessions := store.NewSessionStore(time.Minute, testBackend())
	client := services.From(ctx).Valkey
	const original = `{"token":"t","data":{"bagel":{"user_id":"1","login":"x"}}}`
	const changed = `{"token":"t","data":{"bagel":{"user_id":"2"}}}`
	const duplicate = `{"token":"t","token":"u","data":{"bagel":true}}`
	cases := []struct {
		name, initial, written, stored string
	}{
		{"identical JSON", original, original, "b"},
		{"equivalent JSON", original, `{"data":{"bagel":{"login":"\u0078","user_id":"1"}},"token":"t"}`, "b"},
		{"changed JSON", original, changed, changed},
		{"identical JSON with duplicate names", duplicate, duplicate, duplicate},
	}
	for _, c := range cases {
		id := consoletest.UniqueID()
		key := "laravel:session:" + id
		if err := sessions.Write(ctx, id, []byte(c.initial), session.Write{}); err != nil {
			t.Fatal(err)
		}
		client.Do(ctx, client.B().Pexpire().Key(key).Milliseconds(1000).Build())
		request := web.NewRequest(httptest.NewRequest(http.MethodGet, "/", nil)).WithContext(ctx)
		store.RememberSessionReads().Handle(request, func(r *web.Request) *web.Response {
			if _, err := sessions.Read(r.Context(), id); err != nil {
				t.Fatal(err)
			}
			client.Do(ctx, client.B().Set().Key(key).Value("b").Keepttl().Build())
			if err := sessions.Write(r.Context(), id, []byte(c.written), session.Write{Existing: true}); err != nil {
				t.Fatal(err)
			}
			return nil
		})
		got, _ := client.Do(ctx, client.B().Get().Key(key).Build()).ToString()
		ttl, _ := client.Do(ctx, client.B().Pttl().Key(key).Build()).AsInt64()
		if got != c.stored || ttl <= 1000 {
			t.Fatalf("%s: stored %q ttl %dms, want %q and a refreshed ttl", c.name, got, ttl, c.stored)
		}
	}
}

func countTo(ctx context.Context, t *testing.T, cache store.CacheStore, want int64) {
	t.Helper()
	if err := cache.Put(ctx, "n", []byte("1"), time.Minute); err != nil {
		t.Fatal(err)
	}
	total, found, err := cache.Increment(ctx, "n", want-1)
	if got := (counted{total, found, err}); got != (counted{want, true, nil}) {
		t.Fatalf("increment = %+v", got)
	}
}

type counted struct {
	total int64
	found bool
	err   error
}

func holdExclusively(ctx context.Context, t *testing.T, cache store.CacheStore) {
	t.Helper()
	if got, err := cache.AcquireLock(ctx, "job", "a", time.Minute); err != nil || !got {
		t.Fatalf("first lock = %v %v", got, err)
	}
	if got, _ := cache.AcquireLock(ctx, "job", "b", time.Minute); got {
		t.Fatal("a held lock was taken by another owner")
	}
}

func TestCacheStoreCountsLocksAndFlushesOnlyItsOwnKeys(t *testing.T) {
	ctx := tests.New(t).Context()
	cache := store.NewCacheStore(testBackend())

	countTo(ctx, t, cache, 5)
	holdExclusively(ctx, t, cache)
	if err := cache.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if got, _ := cache.Get(ctx, "n"); got != nil {
		t.Fatalf("flush kept %q", got)
	}
	if owner, _ := cache.LockOwner(ctx, "job"); owner != "a" {
		t.Fatalf("flush must not drop locks, owner = %q", owner)
	}
	if released, _ := cache.ReleaseLock(ctx, "job", "a"); !released {
		t.Fatal("owner could not release")
	}
}
