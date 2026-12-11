// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package giveaways

import (
	"go.laravel.com/routing"

	"ItsBagelBot/web/laravel-admin/services"
)

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/giveaways", showIndex)
	r.Post("/giveaways", indexAction)
	r.Get("/giveaways/{id}", showDetail)
	r.Post("/giveaways/{id}", detailAction)
}

func RegisterAPI(r *routing.Router, _ *services.Services) {
	r.Get("/users/prizes", prizes)
}
