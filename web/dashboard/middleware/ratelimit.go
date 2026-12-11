// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware

import (
	"net/http"
	"strings"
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

// Keyed by Twitch user id: the framework default keys guests by IP, which AGENTS.md forbids.
func RateLimit() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		current := session.Current(r)
		if current == nil {
			return next(r)
		}
		return pickThrottle(r.URL.Path, r.Method).WithKey(current.UserID).Handle(r, next)
	})
}
