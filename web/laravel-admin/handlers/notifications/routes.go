// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package notifications

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/laravel/platform/forms"

	"ItsBagelBot/web/laravel-admin/services"
)

const historyGroup = "history"

func Register(route *routing.Router, _ *services.Services) {
	route.Get("/notifications", show)
	route.Post("/notifications", act)
}

type historyResult struct {
	Notifications []services.Notification `json:"notifications"`
	Page          int                     `json:"page"`
	HasMore       bool                    `json:"hasMore"`
	Degraded      bool                    `json:"degraded"`
}

func loadHistory(ctx context.Context, svc *services.Services, page int) historyResult {
	result, err := svc.NotificationList(ctx, page)
	if err != nil {
		return historyResult{Notifications: []services.Notification{}, Page: page, Degraded: true}
	}
	return historyResult{Notifications: result.Notifications, Page: result.Page, HasMore: result.HasMore}
}

func show(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	page := services.ParsePage(r.URL.Query().Get("page"), services.NotificationsMaxPages)
	return inertia.Render("Admin/Notifications", inertia.Props{
		"page": page,
		"history": inertia.Defer(func(ctx context.Context) (historyResult, error) {
			return loadHistory(ctx, svc, page), nil
		}, historyGroup),
	})
}

func act(r *web.Request) *web.Response {
	switch name := forms.ActionName(r); name {
	case "send":
		return send(r)
	case "delete":
		return remove(r)
	default:
		return forms.UnknownAction(name)
	}
}
