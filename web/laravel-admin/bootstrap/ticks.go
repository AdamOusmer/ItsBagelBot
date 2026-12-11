// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bootstrap

import (
	"context"
	"time"

	laravel "go.laravel.com"

	"ItsBagelBot/web/laravel/platform/servetls"

	"ItsBagelBot/web/laravel-admin/services"
)

const laneStoreReconcileEvery = 30 * time.Second

func ticks() []laravel.Tick {
	return []laravel.Tick{{
		Name:        "admin-lane-store-ha",
		Every:       laneStoreReconcileEvery,
		Immediately: true,
		When:        servetls.IsServerHost,
		Run:         reconcileLaneStore,
	}}
}

func reconcileLaneStore(ctx context.Context) error {
	return services.From(ctx).EnsureLaneStore(ctx)
}
