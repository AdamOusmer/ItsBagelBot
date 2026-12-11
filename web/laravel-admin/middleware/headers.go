// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware

import (
	"go.laravel.com/web"

	"ItsBagelBot/web/laravel/platform/harden"

	"ItsBagelBot/web/laravel-admin/services"
)

const (
	permissionsPolicy = "camera=(), microphone=(), geolocation=(), payment=()"
	localEnv          = "local"
)

func Harden() web.Middleware {
	policy := harden.ContentSecurityPolicy()
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		res := next(r)
		harden.Apply(res, permissionsPolicy)
		if services.From(r.Context()).Config.AppEnv != localEnv {
			harden.SetContentSecurityPolicy(res, policy)
		}
		return res
	})
}
