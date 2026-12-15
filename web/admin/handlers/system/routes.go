// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package system

import (
	"net/http"

	"go.laravel.com/cookie"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/cookies"

	"ItsBagelBot/web/admin/access"
	"ItsBagelBot/web/admin/middleware"
	"ItsBagelBot/web/admin/services"
)

func Register(route *routing.Router, _ *services.Services) {
	sameOrigin := route.Middleware(middleware.RequireSameOrigin())
	sameOrigin.Post("/lang", lang)
}

func RegisterBare(route *routing.Router, _ *services.Services) {
	route.Get("/healthz", healthz)
	route.Get("/readyz", readyz)
}

func noStore(res *web.Response) *web.Response { return res.WithHeader("Cache-Control", "no-store") }

func healthz(*web.Request) *web.Response { return noStore(web.Text("ok")) }

func readyz(r *web.Request) *web.Response {
	if !services.From(r.Context()).RPC.Ready() {
		return noStore(web.Text("not ready").WithStatus(http.StatusServiceUnavailable))
	}
	return noStore(web.Text("ok"))
}

type langForm struct {
	To   string `json:"to" form:"to"`
	Next string `json:"next" form:"next"`
}

func lang(r *web.Request) *web.Response {
	if access.RequireAdmin(r) == nil {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Bind[langForm]()
	if err != nil || !kit.IsLocale(form.To) {
		return web.Abort(http.StatusBadRequest)
	}
	destination := kit.SafeReturnPath(form.Next)
	if destination == "" {
		destination = "/"
	}
	return web.Redirect(destination).
		WithStatus(http.StatusSeeOther).
		WithCookie(cookie.New(kit.LocaleCookie, form.To, cookies.Year))
}
