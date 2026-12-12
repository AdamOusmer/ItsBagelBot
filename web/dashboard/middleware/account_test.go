// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware_test

import (
	"encoding/json"
	"sync/atomic"
	"testing"

	"ItsBagelBot/web/dashboard/tests"
)

func TestBillingAccountStateAcrossRequests(t *testing.T) {
	const failure = `{"error":"unavailable","code":"unavailable"}`
	for _, tc := range []struct {
		name      string
		first     string
		failures  int32
		wantFirst bool
		wantReads int
	}{
		{name: "successful read is not reused by the next request", first: `{"status":"free","active":true}`, wantFirst: false, wantReads: 1},
		{name: "failed read recovers within the request", first: `{"status":"paid","active":true}`, failures: 1, wantFirst: true, wantReads: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rig := tests.NewRig(t, nil)
			subject := rig.Svc.Config.Subjects.Dashboard + ".state_get"
			var reply atomic.Value
			var failures atomic.Int32
			reply.Store(tests.WithConsent(t, tc.first))
			rig.AnswerFunc(t, subject, func([]byte) string {
				if failures.Add(-1) >= 0 {
					return failure
				}
				return reply.Load().(string)
			})
			visit := rig.Client.WithHeader("X-Inertia", "true")
			version := visit.Get("/billing").Header.Get("X-Inertia-Version")
			partial := visit.WithHeader("X-Inertia-Version", version).
				WithHeader("X-Inertia-Partial-Component", "Billing").
				WithHeader("X-Inertia-Partial-Data", "isPremium")

			rig.Svc.Fabric.Cache.Clear()
			before := len(rig.Seen(subject))
			failures.Store(tc.failures)
			if got := billingPremium(t, partial.Get("/billing").AssertOK().Body); got != tc.wantFirst {
				t.Fatalf("first request isPremium = %v, want %v", got, tc.wantFirst)
			}
			if reads := len(rig.Seen(subject)) - before; reads != tc.wantReads {
				t.Fatalf("first request state reads = %d, want %d", reads, tc.wantReads)
			}

			reply.Store(tests.WithConsent(t, `{"status":"paid","active":true}`))
			rig.Svc.Fabric.Cache.Clear()
			if !billingPremium(t, partial.Get("/billing").AssertOK().Body) {
				t.Fatal("next request isPremium = false, want true")
			}
		})
	}
}

func billingPremium(t *testing.T, body string) bool {
	t.Helper()
	var page inertiaPage
	if err := json.Unmarshal([]byte(body), &page); err != nil {
		t.Fatalf("inertia body: %v: %s", err, body)
	}
	paid, ok := page.Props["isPremium"].(bool)
	if !ok {
		t.Fatalf("missing isPremium: %s", body)
	}
	return paid
}
