// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overview

import (
	"net/http"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/services"
)

const defaultEnrollmentWindow = 30

var enrollmentWindows = []int{7, 30, 90}

func Register(r *routing.Router, s *services.Services) {
	r.Get("/", show(s))
}

func RegisterAPI(r *routing.Router, s *services.Services) {
	r.Get("/health", health(s))
	r.Get("/overview/enrollment", enrollment(s))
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
