// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware

import (
	"cmp"

	"go.laravel.com/cookie"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/cookies"
	"ItsBagelBot/web/dashboard/platform/session"
)

func RequestLocale(r *web.Request) kit.Locale {
	chosen := cmp.Or(r.URL.Query().Get("lang"), r.CookieValue(kit.LocaleCookie))
	return kit.DetectLocale(chosen, r.Header.Get("Accept-Language"))
}

func Locale() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		res := next(r)
		if lang := r.URL.Query().Get("lang"); kit.IsLocale(lang) {
			persisted := cookie.New(kit.LocaleCookie, lang, cookies.Year)
			persisted.Secure = r.IsSecure()
			return res.WithCookie(persisted)
		}
		return res
	})
}

func RootProps(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"locale":        RequestLocale(r),
		"cursorEnabled": r.CookieValue(session.CursorCookie) != "0",
	}, nil
}
