// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/web/laravel/platform/layoutprop"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/services"
)

const (
	bellPeek    = 5
	layoutGroup = "layout"
)

func AdminLayout() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		admin := access.RequireAdmin(r)
		if admin == nil {
			return web.Redirect("/login")
		}
		svc := services.From(r.Context())
		inertia.Share(r, "id", admin.ID)
		inertia.Share(r, "displayName", admin.DisplayName)
		inertia.Share(r, "login", admin.Login)
		inertia.Share(r, "role", admin.Role)
		inertia.Share(r, "recentNotifications", layoutprop.Kept(r, inertia.Defer(func(ctx context.Context) ([]services.Notification, error) {
			return svc.RecentNotifications(ctx, bellPeek), nil
		}, layoutGroup)))
		inertia.Share(r, "liveCount", layoutprop.Kept(r, inertia.Defer(func(ctx context.Context) (*int64, error) {
			return svc.LiveUserCount(ctx, admin.ID), nil
		}, layoutGroup)))
		return next(r)
	})
}
