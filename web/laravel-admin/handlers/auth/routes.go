// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package auth

import (
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/laravel-admin/middleware"
	"ItsBagelBot/web/laravel-admin/services"
)

func Register(route *routing.Router, _ *services.Services) {
	route.Get("/login", loginPage)
	route.Get("/auth/login", login)
	route.Get("/auth/callback", callback)
	route.Middleware(middleware.RequireSameOrigin()).Post("/auth/logout", logout)
	route.Get("/auth/bot/login", botLogin)
	route.Get("/auth/bot/callback", botCallback)
	route.Get("/auth/bot/done", botDone)
}

func loginPage(*web.Request) *web.Response { return inertia.Render("Auth/Login") }

func botDone(*web.Request) *web.Response { return inertia.Render("Auth/BotDone") }

func logout(r *web.Request) *web.Response {
	r.Session().Invalidate()
	return web.Redirect("/login")
}
