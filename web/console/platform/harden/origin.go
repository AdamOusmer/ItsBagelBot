// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package harden

import (
	"net/http"

	"go.laravel.com/web"
)

func RequestOrigin(r *web.Request, configured string) string {
	if configured != "" {
		return configured
	}
	scheme := "http"
	if r.IsSecure() {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func SameOrigin(r *web.Request, configured string) bool {
	return r.Header.Get("Origin") == RequestOrigin(r, configured)
}

func RequireSameOrigin(configured func(*web.Request) string) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		if !SameOrigin(r, configured(r)) {
			return web.Abort(http.StatusForbidden)
		}
		return next(r)
	})
}
