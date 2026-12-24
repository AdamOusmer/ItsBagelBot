// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package kit

import (
	"net/http"

	"go.laravel.com/cookie"
	"go.laravel.com/web"

	"ItsBagelBot/web/console/platform/cookies"
)

func NewLocaleCookie(r *web.Request, locale string) *http.Cookie {
	persisted := cookie.New(LocaleCookie, locale, cookies.Year)
	persisted.Secure = r.IsSecure()
	return persisted
}
