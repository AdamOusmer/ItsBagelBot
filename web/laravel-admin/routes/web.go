// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/laravel-admin/middleware"
	"ItsBagelBot/web/laravel-admin/services"
)

func register(route *routing.Router, s *services.Services, features []Feature) {
	for _, feature := range features {
		feature(route, s)
	}
}

func Web(s *services.Services) func(*routing.Router, *config.Config) {
	return func(route *routing.Router, _ *config.Config) {
		register(route, s, PlainFeatures)
		route.Middleware(middleware.AdminLayout()).Group(func(admin *routing.Router) {
			register(admin, s, AdminFeatures)
		})
		route.Fallback(func(*web.Request) *web.Response {
			return web.Abort(http.StatusNotFound)
		})
	}
}

func Bare(s *services.Services) func(*routing.Router, *config.Config) {
	return func(route *routing.Router, _ *config.Config) {
		register(route, s, BareFeatures)
	}
}
