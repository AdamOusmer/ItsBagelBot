// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package events

import (
	"net/http"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/console/platform/session"

	"ItsBagelBot/web/admin/access"
	"ItsBagelBot/web/admin/services"
)

const keepAlive = 20 * time.Second

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/events", func(*web.Request) *web.Response {
		return inertia.Render("Admin/Events", inertia.Props{})
	})
}

func RegisterAPI(r *routing.Router, s *services.Services) {
	r.Get("/events/stream", stream(s))
}

func stream(s *services.Services) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		if access.RequireAdmin(r) == nil {
			return web.JSON(map[string]string{"message": "forbidden"}).WithStatus(http.StatusForbidden)
		}
		viewer := *session.Current(r)
		return web.EventStream{
			Stream: func(send func(web.Event) error) error {
				ctx, cancel := s.Revocations.StreamContext(r.Context(), viewer)
				defer cancel()
				return s.StreamFeed(ctx, func(message services.FeedMessage) error {
					return send(web.Event{Name: message.Name, ID: message.ID, Data: message.Data})
				})
			},
			KeepAlive:       keepAlive,
			WithoutEndEvent: true,
		}.Response().WithHeader("Cache-Control", "no-store")
	}
}
