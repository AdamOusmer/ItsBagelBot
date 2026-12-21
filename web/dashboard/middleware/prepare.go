// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware

import (
	"os"
	"strings"
	"sync"

	"go.laravel.com/config"
	"go.laravel.com/cookie"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/cookies"
	"ItsBagelBot/web/console/platform/session"
)

func RequestLocale(r *web.Request) kit.Locale {
	current := session.Current(r)
	if current != nil && current.Impersonating() {
		return kit.DefaultLocale
	}
	chosen := r.URL.Query().Get("lang")
	if kit.IsLocale(chosen) {
		return kit.Locale(chosen)
	}
	if current != nil {
		account, err := requestAccountState(r.Context(), current.UserID)
		if err == nil && kit.IsLocale(account.Locale) {
			return kit.Locale(account.Locale)
		}
	}
	if chosen == "" {
		chosen = r.CookieValue(kit.LocaleCookie)
	}
	return kit.DetectLocale(chosen, r.Header.Get("Accept-Language"))
}

var catalogHrefsByDir sync.Map

func catalogPreloadHref(r *web.Request, locale kit.Locale) string {
	dir := config.From(r).App.PublicPath("build", "_app", "immutable", "i18n")
	hrefs, ok := catalogHrefsByDir.Load(dir)
	if !ok {
		read, err := readCatalogHrefs(dir)
		if err != nil {
			return ""
		}
		hrefs, _ = catalogHrefsByDir.LoadOrStore(dir, read)
	}
	return hrefs.(map[kit.Locale]string)[locale]
}

func readCatalogHrefs(dir string) (map[kit.Locale]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	hrefs := map[kit.Locale]string{}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.Type().IsRegular() || !strings.HasSuffix(name, ".json") {
			continue
		}
		locale, _, _ := strings.Cut(name, ".")
		if _, seen := hrefs[kit.Locale(locale)]; !seen {
			hrefs[kit.Locale(locale)] = "/build/_app/immutable/i18n/" + name
		}
	}
	return hrefs, nil
}

func RootLang() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		locale := RequestLocale(r)
		inertia.ViewData(r, "lang", string(locale))
		if href := catalogPreloadHref(r, locale); href != "" {
			inertia.ViewData(r, "catalogPreload", href)
		}
		return next(r)
	})
}

func Prepare() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		res := next(r)
		if lang := r.URL.Query().Get("lang"); kit.IsLocale(lang) {
			locale := cookie.New(kit.LocaleCookie, lang, cookies.Year)
			locale.Secure = true
			return res.WithCookie(locale)
		}
		return res
	})
}
