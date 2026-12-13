// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package swr_test

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/web/dashboard/platform/swr"
)

var fresh = swr.Policy{Fresh: time.Hour, SWR: time.Hour}

func loader(counter *atomic.Int32, value string) func(context.Context) (string, error) {
	return func(context.Context) (string, error) {
		counter.Add(1)
		return value, nil
	}
}

func TestLoadServesFreshEntriesFromCache(t *testing.T) {
	cache := swr.New(10, nil)
	var calls atomic.Int32
	for range 3 {
		if got, _ := swr.Load(context.Background(), cache, "state:1", fresh, loader(&calls, "a")); got != "a" {
			t.Fatalf("got %q", got)
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("loaded %d times, want 1", calls.Load())
	}
}

func TestInvalidatePrefixSemantics(t *testing.T) {
	cases := []struct {
		name     string
		prefixes []string
		gone     []string
		kept     []string
	}{
		{"family prefix drops the family", []string{"state:"}, []string{"state:", "state:1", "state:2:detail", "state::detail"}, []string{"tier:1"}},
		{"id prefix drops the id and its suffixes", []string{"delegations:7"}, []string{"delegations:7", "delegations:7:given", "delegations:7:given:detail"}, []string{"delegations:70", "delegations:70:given"}},
		{"exact key", []string{"tier:1"}, []string{"tier:1"}, []string{"tier:2", "state:1"}},
		{"suffix prefix matches literally", []string{"delegations:7:giv"}, []string{"delegations:7:given", "delegations:7:given:detail"}, []string{"delegations:7", "delegations:7:access", "delegations:70:given"}},
		{"overlapping prefixes drop each key once", []string{"state", "state:1", "state:1"}, []string{"state:1", "state:1:detail", "stateful"}, []string{"tier:1"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var invalidated []string
			cache := swr.New(50, func(event swr.Event, key string) {
				if event == swr.EventInvalidate {
					invalidated = append(invalidated, key)
				}
			})
			for _, key := range append(append([]string{}, c.gone...), c.kept...) {
				cache.Set(key, "v", fresh)
			}
			cache.Invalidate(c.prefixes...)
			slices.Sort(invalidated)
			if want := slices.Sorted(slices.Values(c.gone)); !slices.Equal(invalidated, want) {
				t.Errorf("invalidated %v, want %v", invalidated, want)
			}
			assertCacheValues(t, cache, c.gone, "new")
			assertCacheValues(t, cache, c.kept, "v")
		})
	}
}

func assertCacheValues(t *testing.T, cache *swr.Cache, keys []string, want string) {
	t.Helper()
	for _, key := range keys {
		got, err := swr.Load(t.Context(), cache, key, fresh, func(context.Context) (string, error) {
			return "new", nil
		})
		if err != nil || got != want {
			t.Errorf("load %q = %q, %v, want %q", key, got, err, want)
		}
	}
}

func TestStaleReadersReserveOneRefreshBeforeDispatch(t *testing.T) {
	var cache *swr.Cache
	var refreshes atomic.Int32
	refreshed := make(chan struct{}, 2)
	read := func() {
		got, err := swr.Load(t.Context(), cache, "state:1", fresh, func(context.Context) (string, error) {
			refreshed <- struct{}{}
			return "new", nil
		})
		if err != nil || got != "old" {
			t.Fatalf("stale read = %q, %v", got, err)
		}
	}
	cache = swr.New(1, func(event swr.Event, key string) {
		if event == swr.EventRevalidate && refreshes.Add(1) == 1 {
			read()
		}
	})
	cache.Set("state:1", "old", swr.Policy{SWR: time.Hour})
	read()
	if count := refreshes.Load(); count != 1 {
		t.Fatalf("scheduled %d refreshes", count)
	}
	select {
	case <-refreshed:
	case <-time.After(time.Second):
		t.Fatal("refresh never started")
	}
}

func TestWriteBetweenMissAndDispatchWins(t *testing.T) {
	var cache *swr.Cache
	cache = swr.New(1, func(event swr.Event, key string) {
		if event == swr.EventMiss {
			cache.Set(key, "updated", fresh)
		}
	})
	var calls atomic.Int32
	swr.Load(t.Context(), cache, "state:1", fresh, loader(&calls, "old"))
	got, err := swr.Load(t.Context(), cache, "state:1", fresh, loader(&calls, "old"))
	if err != nil || got != "updated" {
		t.Fatalf("lost concurrent write: %q, %v", got, err)
	}
}

func TestInvalidationDoomsAnInflightLoad(t *testing.T) {
	cache := swr.New(10, nil)
	release, started := make(chan struct{}), make(chan struct{})
	done := make(chan string)
	go func() {
		got, _ := swr.Load(context.Background(), cache, "state:1:detail", fresh, func(context.Context) (string, error) {
			close(started)
			<-release
			return "stale", nil
		})
		done <- got
	}()
	<-started
	cache.Invalidate("state:1")
	close(release)
	<-done

	var calls atomic.Int32
	got, _ := swr.Load(context.Background(), cache, "state:1:detail", fresh, loader(&calls, "fresh"))
	if got != "fresh" || calls.Load() != 1 {
		t.Fatalf("doomed load was cached: got %q after %d loads", got, calls.Load())
	}
}

func TestInvalidateBucketDoomsLoadAfterEviction(t *testing.T) {
	cache := swr.New(1, nil)
	const key = "state:1:detail"
	cache.Set(key, "old", swr.Policy{})
	_, err := swr.Load(t.Context(), cache, key, fresh, func(context.Context) (string, error) {
		cache.Set("state:10:detail", "neighbor", fresh)
		cache.Invalidate("state:1")
		return "invalidated", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	got, err := swr.Load(t.Context(), cache, key, fresh, loader(&calls, "fresh"))
	if err != nil || got != "fresh" {
		t.Fatalf("load after invalidating an evicted entry = %q, %v", got, err)
	}
}

func TestStaleIfErrorServesTheOldValue(t *testing.T) {
	cache := swr.New(10, nil)
	expired := swr.Policy{Fresh: time.Nanosecond, StaleIfError: time.Hour}
	cache.Set("tier:1", "premium", expired)
	time.Sleep(time.Millisecond)
	got, err := swr.Load(context.Background(), cache, "tier:1", expired, func(context.Context) (string, error) {
		return "", errors.New("down")
	})
	if err != nil || got != "premium" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestLoadSharesOneInflightCall(t *testing.T) {
	cache := swr.New(10, nil)
	var calls atomic.Int32
	release := make(chan struct{})
	results := make(chan string, 2)
	for range 2 {
		go func() {
			got, _ := swr.Load(context.Background(), cache, "k:1", fresh, func(context.Context) (string, error) {
				calls.Add(1)
				<-release
				return "v", nil
			})
			results <- got
		}()
	}
	time.Sleep(20 * time.Millisecond)
	close(release)
	<-results
	<-results
	if calls.Load() != 1 {
		t.Fatalf("loader ran %d times", calls.Load())
	}
}

func TestCapacityEvictsTheLeastRecentlyUsed(t *testing.T) {
	cache := swr.New(2, nil)
	cache.Set("a:1", "1", fresh)
	cache.Set("a:2", "2", fresh)
	cache.Set("a:3", "3", fresh)
	var calls atomic.Int32
	swr.Load(context.Background(), cache, "a:1", fresh, loader(&calls, "x"))
	if calls.Load() != 1 {
		t.Fatalf("oldest entry survived eviction")
	}
}

func TestSharedLoadSurvivesFirstCallerCancel(t *testing.T) {
	cache := swr.New(10, nil)
	started, release := make(chan struct{}), make(chan struct{})
	load := func(ctx context.Context) (string, error) {
		close(started)
		<-release
		return "a", ctx.Err()
	}
	first, cancel := context.WithCancel(context.Background())
	go func() { _, _ = swr.Load(first, cache, "auth:1", fresh, load) }()
	<-started
	cancel()
	done := make(chan error, 1)
	go func() {
		_, err := swr.Load(context.Background(), cache, "auth:1", fresh, load)
		done <- err
	}()
	time.Sleep(20 * time.Millisecond)
	close(release)
	if err := <-done; err != nil {
		t.Fatalf("waiter got %v", err)
	}
}

func TestLoaderPanicReleasesWaiters(t *testing.T) {
	cache := swr.New(10, nil)
	_, err := swr.Load(context.Background(), cache, "k", fresh, func(context.Context) (string, error) { panic("boom") })
	if err == nil {
		t.Fatal("want error from panicking loader")
	}
	var calls atomic.Int32
	done := make(chan string, 1)
	go func() {
		got, _ := swr.Load(context.Background(), cache, "k", fresh, loader(&calls, "ok"))
		done <- got
	}()
	select {
	case got := <-done:
		if got != "ok" {
			t.Fatalf("got %q", got)
		}
	case <-time.After(time.Second):
		t.Fatal("later reader blocked behind panicked load")
	}
}

func TestWaiterHonoursItsOwnContext(t *testing.T) {
	cache := swr.New(10, nil)
	started, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	go func() {
		_, _ = swr.Load(context.Background(), cache, "k", fresh, func(context.Context) (string, error) {
			close(started)
			<-release
			return "a", nil
		})
	}()
	<-started
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if _, err := swr.Load(ctx, cache, "k", fresh, loader(new(atomic.Int32), "b")); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want deadline exceeded", err)
	}
}

func TestTypeClashOnKeyIsAMiss(t *testing.T) {
	cache := swr.New(10, nil)
	cache.Set("k", 42, fresh)
	got, err := swr.Load(context.Background(), cache, "k", fresh, loader(new(atomic.Int32), "text"))
	if err != nil || got != "text" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestFailedLoadUsesConcurrentReplacement(t *testing.T) {
	cache := swr.New(1, nil)
	got, err := swr.Load(t.Context(), cache, "state:1", fresh, func(context.Context) (string, error) {
		cache.Set("state:1", "updated", fresh)
		return "", errors.New("unavailable")
	})
	if err != nil || got != "updated" {
		t.Fatalf("failed load returned %q, %v, want concurrent replacement", got, err)
	}
}
