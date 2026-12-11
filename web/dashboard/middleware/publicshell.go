// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware

import (
	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

func Translate(r *web.Request, key string, pairs ...string) string {
	params := make(map[string]string, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		params[pairs[i]] = pairs[i+1]
	}
	return services.From(r.Context()).Catalog.Translate(RequestLocale(r), key, params)
}

func PublicShell() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		request := kit.PublicRequest{
			Locale:  RequestLocale(r),
			Path:    OriginalPath(r),
			Query:   r.URL.Query(),
			Cursor:  r.CookieValue(session.CursorCookie) != "0",
			Catalog: services.From(r.Context()).Catalog,
		}
		return next(r.WithContext(kit.WithPublicRequest(r.Context(), request)))
	})
}
