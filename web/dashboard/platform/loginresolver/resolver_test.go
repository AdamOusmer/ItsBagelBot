// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package loginresolver_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"ItsBagelBot/web/dashboard/platform/loginresolver"
)

type harness struct {
	now      time.Time
	calls    []string
	answer   func(login string) (string, bool, error)
	resolver *loginresolver.Resolver[string]
}

func newHarness(maxEntries int) *harness {
	h := &harness{now: time.Unix(1_000_000, 0)}
	h.answer = func(login string) (string, bool, error) { return "id-" + login, true, nil }
	h.resolver = loginresolver.New(loginresolver.Options[string]{
		Lookup: func(_ context.Context, login string) (string, bool, error) {
			h.calls = append(h.calls, login)
			return h.answer(login)
		},
		Now:        func() time.Time { return h.now },
		MaxEntries: maxEntries,
	})
	return h
}

func (h *harness) resolve(login string) loginresolver.Result[string] {
	return h.resolver.Resolve(context.Background(), login)
}

func (h *harness) advance(d time.Duration) { h.now = h.now.Add(d) }

type outcome struct {
	kind    loginresolver.Kind
	cached  int
	lookups int
}

func found(id string) loginresolver.Result[string] {
	return loginresolver.Result[string]{Kind: loginresolver.Found, Value: id}
}

func kind(k loginresolver.Kind) loginresolver.Result[string] {
	return loginresolver.Result[string]{Kind: k}
}

func TestCacheTTLs(t *testing.T) {
	cases := []struct {
		name    string
		answer  func(string) (string, bool, error)
		ttl     time.Duration
		want    loginresolver.Result[string]
		fetches int
	}{
		{"found login cached for 10 minutes", nil, loginresolver.FoundTTL, found("id-sammy"), 2},
		{"missing login cached for 1 minute", func(string) (string, bool, error) { return "", false, nil }, loginresolver.MissingTTL, kind(loginresolver.Missing), 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(0)
			if c.answer != nil {
				h.answer = c.answer
			}
			first := h.resolve("sammy")
			h.advance(c.ttl - time.Millisecond)
			h.resolve("sammy")
			cachedCalls := len(h.calls)
			h.advance(time.Millisecond)
			h.resolve("sammy")
			if (outcome{first.Kind, cachedCalls, len(h.calls)}) != (outcome{c.want.Kind, 1, c.fetches}) {
				t.Errorf("first=%v cachedCalls=%d calls=%v", first, cachedCalls, h.calls)
			}
		})
	}
}

func TestErrorIsNeverCached(t *testing.T) {
	h := newHarness(0)
	h.answer = func(string) (string, bool, error) { return "", false, errors.New("outgress down") }
	first := h.resolve("sammy")
	h.answer = func(login string) (string, bool, error) { return "id-" + login, true, nil }
	second := h.resolve("sammy")
	if [2]loginresolver.Result[string]{first, second} != [2]loginresolver.Result[string]{kind(loginresolver.Failed), found("id-sammy")} || len(h.calls) != 2 {
		t.Errorf("first=%v second=%v calls=%v", first, second, h.calls)
	}
}

func TestConcurrentLookupsShareOneUpstreamCall(t *testing.T) {
	release := make(chan struct{})
	var mu sync.Mutex
	upstream := 0
	resolver := loginresolver.New(loginresolver.Options[string]{
		Lookup: func(_ context.Context, login string) (string, bool, error) {
			mu.Lock()
			upstream++
			mu.Unlock()
			<-release
			return "77", true, nil
		},
	})
	results := make(chan loginresolver.Result[string], 2)
	for range 2 {
		go func() { results <- resolver.Resolve(context.Background(), "sammy") }()
	}
	time.Sleep(50 * time.Millisecond)
	close(release)
	got := []loginresolver.Result[string]{<-results, <-results}
	if [2]loginresolver.Result[string](got) != [2]loginresolver.Result[string]{found("77"), found("77")} || upstream != 1 {
		t.Errorf("got=%v upstream=%d", got, upstream)
	}
}

func TestDefaultCap(t *testing.T) {
	if loginresolver.MaxCachedLogins != 5000 {
		t.Errorf("cap = %d", loginresolver.MaxCachedLogins)
	}
}

func TestFullCacheEvictsOldest(t *testing.T) {
	h := newHarness(3)
	for _, login := range []string{"aaaa", "bbbb", "cccc", "dddd"} {
		h.resolve(login)
	}
	h.calls = nil
	for _, login := range []string{"bbbb", "cccc", "dddd"} {
		h.resolve(login)
	}
	kept := len(h.calls)
	h.resolve("aaaa")
	if kept != 0 || !slices.Equal(h.calls, []string{"aaaa"}) {
		t.Errorf("kept=%d calls=%v", kept, h.calls)
	}
}

func TestShortLoginsAreMissingWithoutLookup(t *testing.T) {
	h := newHarness(0)
	results := map[string]loginresolver.Result[string]{}
	for _, login := range []string{"", "a", "sam"} {
		results[login] = h.resolve(login)
	}
	for login, got := range results {
		if got != kind(loginresolver.Missing) {
			t.Errorf("%q = %v", login, got)
		}
	}
	if len(h.calls) != 0 {
		t.Errorf("calls = %v", h.calls)
	}
	if got := h.resolve("sams"); got != found("id-sams") {
		t.Errorf("sams = %v", got)
	}
}

func drain(h *harness, prefix string) {
	for i := range loginresolver.BucketCapacity {
		h.resolve(fmt.Sprintf("%s%d", prefix, i))
	}
}

func TestTokenBucket(t *testing.T) {
	cases := []struct {
		name  string
		setup func(h *harness)
		login string
		want  loginresolver.Result[string]
	}{
		{"thirty uncached lookups pass then busy", func(h *harness) { drain(h, "vvv") }, "extra", kind(loginresolver.Busy)},
		{"under two seconds refills nothing", func(h *harness) { drain(h, "vvv"); h.advance(1999 * time.Millisecond) }, "aaaa", kind(loginresolver.Busy)},
		{"two seconds refills one token", func(h *harness) { drain(h, "vvv"); h.advance(3999 * time.Millisecond) }, "bbbb", found("id-bbbb")},
		{"idle refills to capacity and no further", func(h *harness) { drain(h, "vvv"); h.advance(time.Hour); drain(h, "www") }, "extra", kind(loginresolver.Busy)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(0)
			c.setup(h)
			if got := h.resolve(c.login); got != c.want {
				t.Errorf("got %v want %v", got, c.want)
			}
		})
	}
}

func TestCacheHitsSpendNoTokens(t *testing.T) {
	h := newHarness(0)
	h.resolve("sammy")
	for range 100 {
		h.resolve("sammy")
	}
	for i := range loginresolver.BucketCapacity - 1 {
		h.resolve(fmt.Sprintf("vvv%d", i))
	}
	if len(h.calls) != loginresolver.BucketCapacity {
		t.Errorf("calls = %d", len(h.calls))
	}
}

func TestErrorSpendsItsToken(t *testing.T) {
	h := newHarness(0)
	h.answer = func(string) (string, bool, error) { return "", false, errors.New("down") }
	drain(h, "vvv")
	if got := h.resolve("extra"); got != kind(loginresolver.Busy) {
		t.Errorf("got %v", got)
	}
}

func TestInvalidateDropsCachedLogin(t *testing.T) {
	h := newHarness(0)
	h.resolve("sammy")
	h.resolver.Invalidate([]string{"sammy"})
	h.resolve("sammy")
	if len(h.calls) != 2 {
		t.Errorf("calls = %v", h.calls)
	}
}
