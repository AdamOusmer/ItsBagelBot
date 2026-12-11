// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware

import (
	"net/http"

	"go.laravel.com/web"

	"ItsBagelBot/web/laravel-admin/services"
)

// A path added here posts without a CSRF token.
var CSRFExcept = []string{"lang", "cursor", "auth/logout"}

func requestOrigin(r *web.Request, configured string) string {
	if configured != "" {
		return configured
	}
	scheme := "http"
	if r.IsSecure() {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func RequireSameOrigin() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		if r.Header.Get("Origin") != requestOrigin(r, services.From(r.Context()).Config.Origin) {
			return web.Abort(http.StatusForbidden)
		}
		return next(r)
	})
}
