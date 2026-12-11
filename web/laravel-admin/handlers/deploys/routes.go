// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package deploys

import (
	"time"

	"go.laravel.com/routing"

	"ItsBagelBot/web/laravel-admin/services"
)

const startTimeout = time.Minute

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/deploys", showIndex)
	r.Post("/deploys", indexAction).Timeout(startTimeout)
	r.Get("/deploys/{id}", showRun)
	r.Post("/deploys/{id}", runAction)
}

func RegisterPlain(r *routing.Router, _ *services.Services) {
	r.Get("/deploys/new", showNew)
	r.Get("/deploys/{id}/stream", stream)
}
