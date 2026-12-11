// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package shards

import (
	"go.laravel.com/routing"

	"ItsBagelBot/web/laravel-admin/services"
)

func Register(r *routing.Router, s *services.Services) {
	r.Get("/shards", show(s))
	r.Post("/shards", act(s))
}

func RegisterAPI(r *routing.Router, s *services.Services) {
	r.Get("/shards/snapshot", snapshot(s))
}
