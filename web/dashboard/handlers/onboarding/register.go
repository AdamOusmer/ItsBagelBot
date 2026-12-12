// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package onboarding

import (
	"time"

	"go.laravel.com/routing"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/services"
)

const finishImportTimeout = 5 * time.Minute

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/welcome", show)
	r.Post("/welcome", action).Timeout(finishImportTimeout)
	r.Get(kit.DesktopAuthorizePath, authorizeShow)
	r.Post(kit.DesktopAuthorizePath, authorizeAction)
}

func RegisterBare(r *routing.Router, _ *services.Services) {
	r.Post("/oauth/desktop/token", token)
}
