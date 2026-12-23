// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package settings

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/admin/access"
	"ItsBagelBot/web/admin/services"
)

func Register(route *routing.Router, s *services.Services) {
	route.Get("/settings", show(s))
}

func show(s *services.Services) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		admin := access.RequireAdmin(r)
		if admin == nil {
			return web.Redirect("/login")
		}
		if !access.Allows(admin.Role, access.BotToken) {
			return inertia.Render("Admin/Settings")
		}
		return inertia.Render("Admin/Settings", inertia.Props{
			"botLink":      s.Config.Origin + "/auth/bot/login",
			"botConnected": botConnected(s, admin.ID),
		})
	}
}

func botConnected(s *services.Services, actorID string) *inertia.Prop {
	return inertia.Defer(func(ctx context.Context) (*bool, error) {
		connected, err := s.BotConnected(ctx, actorID)
		if err != nil {
			return nil, nil
		}
		return &connected, nil
	})
}
