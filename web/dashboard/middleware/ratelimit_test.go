// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	laravelsession "go.laravel.com/session"
	"go.laravel.com/web"

	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/middleware"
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

func TestConcurrentAuthRequestsSpendSeparateQuota(t *testing.T) {
	rig := tests.NewRig(t, nil)
	rig.AnswerState(t, `{"status":"free","active":true}`)
	var requests sync.WaitGroup
	statuses := make([]int, 14)
	for index := range statuses {
		requests.Go(func() {
			statuses[index] = rig.Client.Get("/delegate/exit").Status
		})
	}
	requests.Wait()
	var refused int
	for _, status := range statuses {
		switch status {
		case http.StatusFound:
		case http.StatusTooManyRequests:
			refused++
		default:
			t.Fatalf("unexpected auth status %d", status)
		}
	}
	if refused != 4 {
		t.Fatalf("refused %d of %d requests, want 4", refused, len(statuses))
	}
}

func TestRateLimitReleasesBeforeHandler(t *testing.T) {
	client := tests.New(t)
	ctx, cancel := context.WithTimeout(client.Context(), 3*time.Second)
	defer cancel()
	identity := session.New(session.Session{UserID: consoletest.UniqueID()}, time.Hour)
	request := func() *web.Request {
		req := web.NewRequest(httptest.NewRequest(http.MethodGet, "/billing", nil)).WithContext(ctx)
		req.SetSession(laravelsession.New("", nil))
		session.Put(req, identity)
		return req
	}
	limit := middleware.RateLimit()
	res := limit.Handle(request(), func(*web.Request) *web.Response {
		return limit.Handle(request(), func(*web.Request) *web.Response { return web.Text("admitted") })
	})
	if string(res.Body) != "admitted" {
		t.Fatalf("same-user request blocked by active handler: %v", ctx.Err())
	}
}
