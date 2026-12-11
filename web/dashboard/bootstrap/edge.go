// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bootstrap

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	laravel "go.laravel.com"

	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/servetls"
	"ItsBagelBot/web/dashboard/services"
)

// The purge must land after the last old pod exits: readiness, minReadySeconds and terminationGracePeriodSeconds of the dashboard deployment.
const deployPurgeDelay = 90 * time.Second

const analyticsFlushEvery = time.Second

var errDeployPurge = errors.New("deploy edge purge failed")

func deployPurgeTick(svc *services.Services) laravel.Tick {
	var ran atomic.Bool
	return laravel.Tick{
		Name:  "dashboard-deploy-purge",
		Every: deployPurgeDelay,
		When: func(host laravel.Host) bool {
			if !servetls.IsServerHost(host) {
				return false
			}
			return svc.EdgePurger.Configured() && !ran.Load()
		},
		Run: func(ctx context.Context) error {
			if ran.Swap(true) || svc.EdgePurger.TagPurge(ctx, middleware.DeployCacheTag) {
				return nil
			}
			return errDeployPurge
		},
	}
}

func analyticsFlushTick(svc *services.Services) laravel.Tick {
	return laravel.Tick{
		Name:          "dashboard-analytics-flush",
		Every:         analyticsFlushEvery,
		RunOnShutdown: true,
		When:          servetls.IsServerHost,
		Run:           func(ctx context.Context) error { return svc.Analytics.Flush(ctx) },
	}
}
