// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overview

import (
	"net/http"
	"time"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/console/platform/session"

	"ItsBagelBot/web/admin/access"
	"ItsBagelBot/web/admin/services"
)

const defaultEnrollmentWindow = 30

var enrollmentWindows = []int{7, 30, 90}

func Register(r *routing.Router, s *services.Services) {
	r.Get("/", show(s))
}

func RegisterAPI(r *routing.Router, s *services.Services) {
	r.Get("/overview/updates", updates(s))
	r.Get("/health", health(s))
	r.Get("/overview/enrollment", enrollment(s))
}

func updates(s *services.Services) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		if access.RequireAdmin(r) == nil {
			return refusal(http.StatusForbidden, "forbidden")
		}
		viewer := *session.Current(r)
		return web.EventStream{
			KeepAlive:       20 * time.Second,
			WithoutEndEvent: true,
			Stream: func(send func(web.Event) error) error {
				ctx, cancel := s.Revocations.StreamContext(r.Context(), viewer)
				defer cancel()
				changes, stop := s.WatchUsers()
				defer stop()
				if err := send(web.Event{Name: "ready", Data: true}); err != nil {
					return err
				}
				for {
					select {
					case <-ctx.Done():
						return nil
					case <-changes:
						if err := send(web.Event{Name: "refresh", Data: true}); err != nil {
							return err
						}
					}
				}
			},
		}.Response().WithHeader("Cache-Control", "no-store").WithHeader("X-Accel-Buffering", "no")
	}
}

func enrollmentDays(r *web.Request) int {
	return services.PickWindow(r.URL.Query().Get("days"), enrollmentWindows, defaultEnrollmentWindow)
}

func refusal(status int, message string) *web.Response {
	return web.JSON(map[string]string{"message": message}).WithStatus(status)
}

func health(s *services.Services) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		if access.RequireAdmin(r) == nil {
			return refusal(http.StatusForbidden, "forbidden")
		}
		return web.JSON(map[string]any{"health": s.Health(r.Context())})
	}
}

func enrollment(s *services.Services) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		admin := access.RequireAdmin(r)
		if admin == nil {
			return refusal(http.StatusForbidden, "forbidden")
		}
		reply, err := s.UserEnrollment(r.Context(), admin.ID, enrollmentDays(r))
		if err != nil {
			return refusal(http.StatusServiceUnavailable, "Error")
		}
		return web.JSON(reply)
	}
}
