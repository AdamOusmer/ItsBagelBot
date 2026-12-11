// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package campaigns

import (
	"go.laravel.com/routing"

	"ItsBagelBot/web/laravel-admin/services"
)

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/campaigns", showIndex)
	r.Post("/campaigns", indexAction)
	r.Get("/campaigns/{id}", showCampaign)
	r.Post("/campaigns/{id}", campaignAction)
}
