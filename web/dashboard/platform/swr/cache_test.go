// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package swr_test

import (
	"context"
	"errors"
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
		name   string
		prefix string
		gone   []string
		kept   []string
	}{
		{"family prefix drops the family", "state:", []string{"state:1", "state:2"}, []string{"tier:1"}},
		{"id prefix drops the id and its suffixes", "delegations:7", []string{"delegations:7", "delegations:7:given"}, []string{"delegations:70", "delegations:8"}},
		{"exact key", "tier:1", []string{"tier:1"}, []string{"tier:2", "state:1"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cache := swr.New(50, nil)
			for _, key := range append(append([]string{}, c.gone...), c.kept...) {
				cache.Set(key, "v", fresh)
			}
			cache.Invalidate(c.prefix)
			var calls atomic.Int32
			for _, key := range c.gone {
				swr.Load(context.Background(), cache, key, fresh, loader(&calls, "new"))
			}
			if int(calls.Load()) != len(c.gone) {
				t.Errorf("dropped keys reloaded %d times, want %d", calls.Load(), len(c.gone))
			}
			calls.Store(0)
			for _, key := range c.kept {
				swr.Load(context.Background(), cache, key, fresh, loader(&calls, "new"))
			}
			if calls.Load() != 0 {
				t.Errorf("kept keys reloaded %d times", calls.Load())
			}
		})
	}
}

func TestInvalidationDoomsAnInflightLoad(t *testing.T) {
	cache := swr.New(10, nil)
	release, started := make(chan struct{}), make(chan struct{})
	done := make(chan string)
	go func() {
		got, _ := swr.Load(context.Background(), cache, "state:1", fresh, func(context.Context) (string, error) {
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
	got, _ := swr.Load(context.Background(), cache, "state:1", fresh, loader(&calls, "fresh"))
	if got != "fresh" || calls.Load() != 1 {
		t.Fatalf("doomed load was cached: got %q after %d loads", got, calls.Load())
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
