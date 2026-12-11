// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware_test

import (
	"net/http"
	"testing"

	"ItsBagelBot/web/dashboard/tests"
)

func TestRateLimitRefusesPastTheAuthBurstWithTheErrorPage(t *testing.T) {
	g := tests.NewRig(t, nil)
	for i := range 10 {
		if status := g.Client.Get("/delegate/exit").Status; status == http.StatusTooManyRequests {
			t.Fatalf("request %d refused inside the auth burst", i+1)
		}
	}
	res := g.Client.Get("/delegate/exit").AssertStatus(http.StatusTooManyRequests).
		AssertInertia("Error").
		AssertProp("error.status", http.StatusTooManyRequests)
	if got := res.Header.Get("Retry-After"); got != "6" {
		t.Fatalf("Retry-After = %q, want 6", got)
	}
}
