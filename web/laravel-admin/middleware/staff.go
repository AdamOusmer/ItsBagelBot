// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware

import (
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/web"

	"ItsBagelBot/web/laravel/platform/session"

	"ItsBagelBot/web/laravel-admin/access"
)

var (
	publicPrefixes = []string{"/auth/login", "/auth/callback", "/auth/logout", "/login", "/healthz", "/readyz"}
	botOAuthRoutes = []string{"/auth/bot/login", "/auth/bot/callback", "/auth/bot/done"}
)

func underPrefix(path, prefix string) bool {
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

// Bot OAuth stays exact-match: its callback proves the configured bot identity and never creates a staff session.
func isPublicRoute(path string) bool {
	if slices.Contains(botOAuthRoutes, path) {
		return true
	}
	return slices.ContainsFunc(publicPrefixes, func(prefix string) bool { return underPrefix(path, prefix) })
}

func see(location string) *web.Response {
	return web.Redirect(location).WithStatus(http.StatusSeeOther)
}

// StaffGate is the only check every route shares; Inertia partial reloads and JSON routes skip page handlers' own gates.
func StaffGate() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		if isPublicRoute(r.URL.Path) {
			return next(r)
		}
		if session.Current(r) == nil {
			return see("/login")
		}
		if access.RequireAdmin(r) == nil {
			r.Session().Invalidate()
			return see("/login?e=denied")
		}
		return next(r)
	})
}
