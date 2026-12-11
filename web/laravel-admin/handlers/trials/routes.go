// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package trials

import (
	"go.laravel.com/routing"

	"ItsBagelBot/web/laravel-admin/services"
)

func Register(r *routing.Router, s *services.Services) {
	r.Get("/trials", show(s))
	r.Post("/trials", act(s))
}

func RegisterAPI(r *routing.Router, s *services.Services) {
	r.Get("/trials/snapshot", snapshot(s))
}
