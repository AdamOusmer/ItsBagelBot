// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/services"
)

var requestAccountState = laravel.OnceFor(func(ctx context.Context, userID string) (services.AccountState, error) {
	return services.From(ctx).AccountState(ctx, userID)
})

func layoutAccountState(r *web.Request, userID string) (services.AccountState, error) {
	ctx := r.Context()
	if isPublicPath(r.URL.Path) {
		return services.From(ctx).AccountState(ctx, userID)
	}
	account, err := requestAccountState(ctx, userID)
	if err == nil {
		return account, nil
	}
	// A failed guard lookup must not suppress a consent check if the backend recovers.
	return services.From(ctx).AccountState(ctx, userID)
}
