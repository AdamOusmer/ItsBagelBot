// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package users

import (
	"context"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/admin/access"
	"ItsBagelBot/web/admin/services"
)

const directoryGroup = "directory"

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/users", show)
	r.Post("/users", act)
}

func RegisterAPI(r *routing.Router, _ *services.Services) {
	r.Get("/users/directory", directory)
}

func show(r *web.Request) *web.Response {
	admin := access.RequireAdmin(r)
	if admin == nil {
		return web.Abort(http.StatusForbidden)
	}
	query := services.ParseDirectoryQuery(r.URL.Query())
	svc := services.From(r.Context())
	return inertia.Render("Admin/Users", inertia.Props{
		"directory": inertia.Defer(func(ctx context.Context) (services.UserDirectory, error) {
			return svc.LoadUserDirectory(ctx, admin.ID, query), nil
		}, directoryGroup),
		"page":      query.Page,
		"search":    query.Search,
		"state":     query.State,
		"order":     query.Order,
		"live":      query.Live,
		"botUserId": svc.Config.Bot.UserID,
	})
}

func directory(r *web.Request) *web.Response {
	admin := access.RequireAdmin(r)
	if admin == nil {
		return web.Abort(http.StatusForbidden)
	}
	query := services.ParseDirectoryQuery(r.URL.Query())
	return web.JSON(services.From(r.Context()).RefreshDirectory(r.Context(), admin.ID, query))
}
