// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package lanes

import (
	"go.laravel.com/routing"

	"ItsBagelBot/web/laravel-admin/services"
)

func Register(r *routing.Router, s *services.Services) {
	r.Get("/lanes", show(s))
	r.Post("/lanes", act(s))
}

func RegisterAPI(r *routing.Router, s *services.Services) {
	r.Get("/lanes/data", data(s))
}
