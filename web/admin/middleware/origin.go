// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware

import (
	"go.laravel.com/web"

	"ItsBagelBot/web/console/platform/harden"

	"ItsBagelBot/web/admin/services"
)

// A path added here posts without a CSRF token.
var CSRFExcept = []string{"lang", "auth/logout"}

func RequireSameOrigin() web.Middleware {
	return harden.RequireSameOrigin(func(r *web.Request) string {
		return services.From(r.Context()).Config.Origin
	})
}
