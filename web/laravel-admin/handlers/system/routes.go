// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package system

import (
	"net/http"

	"go.laravel.com/cookie"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/laravel/kit"
	"ItsBagelBot/web/laravel/platform/cookies"
	"ItsBagelBot/web/laravel/platform/session"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/middleware"
	"ItsBagelBot/web/laravel-admin/services"
)

func Register(route *routing.Router, _ *services.Services) {
	sameOrigin := route.Middleware(middleware.RequireSameOrigin())
	sameOrigin.Post("/lang", lang)
	sameOrigin.Post("/cursor", cursor)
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

type cursorForm struct {
	Enabled *bool `json:"enabled"`
}

func cursor(r *web.Request) *web.Response {
	if access.RequireAdmin(r) == nil {
		return web.Abort(http.StatusForbidden)
	}
	if !r.IsJSON() {
		return web.Abort(http.StatusBadRequest)
	}
	body, err := r.JSON[cursorForm]()
	if err != nil || body.Enabled == nil {
		return web.Abort(http.StatusBadRequest)
	}
	value := "0"
	if *body.Enabled {
		value = "1"
	}
	return web.NoContent().WithCookie(cookie.New(session.CursorCookie, value, cookies.Year))
}
