// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package resilience_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"ItsBagelBot/web/console/platform/resilience"
)

const threshold = 3

func TestOnlyTheBackendOpensTheBreaker(t *testing.T) {
	gone, leave := context.WithCancel(t.Context())
	leave()

	for _, c := range []struct {
		name string
		op   func(context.Context) (string, error)
		open bool
	}{
		{"a backend that answers a visitor who left", func(ctx context.Context) (string, error) { return "", ctx.Err() }, false},
		{"a backend that fails", func(context.Context) (string, error) { return "", errors.New("down") }, true},
		{"a backend that never answers", func(ctx context.Context) (string, error) { <-ctx.Done(); return "", ctx.Err() }, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			breaker := resilience.NewBreaker(threshold, time.Hour)
			for range threshold {
				if _, err := resilience.Do(gone, breaker, 50*time.Millisecond, c.op); (err != nil) != c.open {
					t.Fatalf("err = %v, want an error: %t", err, c.open)
				}
			}
			if got := breaker.Open(); got != c.open {
				t.Fatalf("open = %t, want %t", got, c.open)
			}
		})
	}
}
