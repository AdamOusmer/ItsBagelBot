// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware

import (
	"cmp"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/session"
)

func RequestLocale(r *web.Request) kit.Locale {
	chosen := cmp.Or(r.URL.Query().Get("lang"), r.CookieValue(kit.LocaleCookie))
	return kit.DetectLocale(chosen, r.Header.Get("Accept-Language"))
}

func Locale() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		res := next(r)
		if lang := r.URL.Query().Get("lang"); kit.IsLocale(lang) {
			return res.WithCookie(kit.NewLocaleCookie(r, lang))
		}
		return res
	})
}

func RootLang() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		inertia.ViewData(r, "lang", string(RequestLocale(r)))
		return next(r)
	})
}

func RootProps(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"locale":    RequestLocale(r),
		"accountId": session.AccountID(r),
	}, nil
}
