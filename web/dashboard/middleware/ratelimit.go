// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"

	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/platform/session"
)

var (
	authThrottle  = middleware.ThrottlePer(10, time.Minute).WithBucket("auth")
	writeThrottle = middleware.ThrottlePer(30, time.Minute).WithBucket("write")
	readThrottle  = middleware.ThrottlePer(60, 30*time.Second).WithBucket("read")
)

func pickThrottle(path, method string) middleware.Throttle {
	switch {
	case strings.HasPrefix(path, "/auth/") || strings.HasPrefix(path, "/delegate/"):
		return authThrottle
	case method != http.MethodGet && method != http.MethodHead:
		return writeThrottle
	}
	return readThrottle
}

type quotaKey struct {
	bucket string
	userID string
}

type quotaEntry struct {
	token chan struct{}
	users int
}

type quotaChecks struct {
	mu     sync.Mutex
	active map[quotaKey]*quotaEntry
}

func (checks *quotaChecks) acquire(ctx context.Context, key quotaKey) (func(), error) {
	checks.mu.Lock()
	entry := checks.active[key]
	if entry == nil {
		entry = &quotaEntry{token: make(chan struct{}, 1)}
		checks.active[key] = entry
	}
	entry.users++
	checks.mu.Unlock()

	select {
	case entry.token <- struct{}{}:
		return sync.OnceFunc(func() {
			<-entry.token
			checks.leave(key, entry)
		}), nil
	case <-ctx.Done():
		checks.leave(key, entry)
		return nil, ctx.Err()
	}
}

func (checks *quotaChecks) leave(key quotaKey, entry *quotaEntry) {
	checks.mu.Lock()
	defer checks.mu.Unlock()
	entry.users--
	if entry.users == 0 {
		delete(checks.active, key)
	}
}

func RateLimit() web.Middleware {
	checks := quotaChecks{active: make(map[quotaKey]*quotaEntry)}
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		current := session.Current(r)
		if current == nil {
			return next(r)
		}
		throttle := pickThrottle(r.URL.Path, r.Method).WithKey(current.UserID)
		release, err := checks.acquire(r.Context(), quotaKey{bucket: throttle.Bucket, userID: current.UserID})
		if err != nil {
			return web.Fail(err)
		}
		defer release()
		return throttle.Handle(r, func(request *web.Request) *web.Response {
			release()
			return next(request)
		})
	})
}
