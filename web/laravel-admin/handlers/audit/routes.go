// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package audit

import (
	"context"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/services"
)

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/audit", show)
}

func RegisterAPI(r *routing.Router, _ *services.Services) {
	r.Get("/audit/data", data)
}

func show(r *web.Request) *web.Response {
	admin := access.RequireAdmin(r)
	if admin == nil || !access.Allows(admin.Role, access.AuditRead) {
		return web.Redirect("/").WithStatus(http.StatusFound)
	}
	query := services.ParseAuditQuery(r.URL.Query())
	svc := services.From(r.Context())
	return inertia.Render("Admin/Audit", inertia.Props{
		"page":     query.Page,
		"search":   query.Search,
		"pageSize": services.AuditPageSize,
		"maxPages": services.AuditMaxPages,
		"firstPage": inertia.Defer(func(ctx context.Context) (services.AuditPage, error) {
			return svc.LoadAuditPage(ctx, query), nil
		}, "audit"),
	})
}

func data(r *web.Request) *web.Response {
	if access.RequireRole(r, access.AuditRead) == nil {
		return web.Abort(http.StatusForbidden)
	}
	query := services.ParseAuditQuery(r.URL.Query())
	return web.JSON(services.From(r.Context()).LoadAuditPage(r.Context(), query))
}
