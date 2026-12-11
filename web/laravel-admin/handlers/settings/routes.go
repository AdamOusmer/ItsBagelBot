// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package settings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/laravel-admin/services"
)

func Register(route *routing.Router, _ *services.Services) {
	route.Get("/settings", show)
}

func show(*web.Request) *web.Response { return inertia.Render("Admin/Settings") }
