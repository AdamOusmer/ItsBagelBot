// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package secrets

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/handlers/engagement"
	"ItsBagelBot/web/laravel-admin/services"
)

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/secrets", show)
	r.Post("/secrets", action).Timeout(credentialSequenceTimeout)
}

func show(r *web.Request) *web.Response {
	return engagement.Page(r, access.SecretsManage, func(*access.Admin) *web.Response {
		svc := services.From(r.Context())
		return inertia.Render("Admin/Secrets", inertia.Props{
			"statuses": inertia.Defer(func(ctx context.Context) (any, error) {
				statuses, err := svc.CredentialStatuses(ctx)
				if err != nil {
					return nil, nil
				}
				return statuses, nil
			}),
			"serviceCount": services.SecretServiceCount(),
		})
	})
}
