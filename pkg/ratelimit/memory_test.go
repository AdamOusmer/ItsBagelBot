// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package ratelimit_test

import (
	"testing"
	"time"

	"ItsBagelBot/pkg/ratelimit"
)

func TestMemoryBucketSpendsBurstThenRefills(t *testing.T) {
	memory := ratelimit.NewMemory()
	req := ratelimit.NewSpec(3, 0.5).ForKey("rl:write:u:1")
	start := time.Unix(1_800_000_000, 0)
	steps := []struct {
		at      time.Duration
		allowed bool
		retry   time.Duration
	}{
		{0, true, 0}, {0, true, 0}, {0, true, 0},
		{0, false, 2 * time.Second},
		{time.Second, false, time.Second},
		{2 * time.Second, true, 0},
		{2 * time.Second, false, 2 * time.Second},
	}
	for i, step := range steps {
		allowed, retry := memory.AllowWithRetry(req, start.Add(step.at))
		if allowed != step.allowed || retry != step.retry {
			t.Fatalf("step %d: allowed=%v retry=%v, want %v %v", i, allowed, retry, step.allowed, step.retry)
		}
	}
}

func TestMemoryBucketsAreKeyed(t *testing.T) {
	memory := ratelimit.NewMemory()
	spec := ratelimit.NewSpec(1, 1)
	now := time.Unix(1_800_000_000, 0)
	for _, key := range []string{"a", "b"} {
		if allowed, _ := memory.AllowWithRetry(spec.ForKey(key), now); !allowed {
			t.Fatalf("first request for %s refused", key)
		}
	}
	if allowed, _ := memory.AllowWithRetry(spec.ForKey("a"), now); allowed {
		t.Fatal("a second request on a one-token bucket passed")
	}
}
