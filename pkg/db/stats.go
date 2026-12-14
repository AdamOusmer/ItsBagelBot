// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package db

import (
	"context"
	"database/sql"
	"time"

	"ItsBagelBot/pkg/env"

	"github.com/newrelic/go-agent/v3/newrelic"
)

const (
	poolStatsInterval = 60 * time.Second

	poolStatsEnabledEnvVar = "DB_POOL_STATS_ENABLED"
)

const (
	metricWaitCount          = "db/pool/wait_count"
	metricWaitDurationMS     = "db/pool/wait_duration_ms"
	metricInUse              = "db/pool/in_use"
	metricIdle               = "db/pool/idle"
	metricOpen               = "db/pool/open"
	metricMaxOpen            = "db/pool/max_open"
	metricGateWaiting        = "db/gate/waiting"
	metricGateWaitCount      = "db/gate/wait_count"
	metricGateCanceled       = "db/gate/canceled"
	metricGateWaitDurationMS = "db/gate/wait_duration_ms"
)

func startPoolStats(ctx context.Context, pool *sql.DB, app *newrelic.Application) {
	if app == nil {
		return
	}
	if !env.GetBool(poolStatsEnabledEnvVar, true) {
		return
	}
	go poolStatsLoop(ctx, pool, app)
}

func poolStatsLoop(ctx context.Context, pool *sql.DB, app *newrelic.Application) {
	ticker := time.NewTicker(poolStatsInterval)
	defer ticker.Stop()

	previous := samplePool(pool)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			current := samplePool(pool)
			recordPoolStats(app, current, previous)
			previous = current
		}
	}
}

type poolSample struct {
	sql.DBStats
	waiting, completed, canceled int64
	gateWait                     time.Duration
}

func samplePool(pool *sql.DB) poolSample {
	return poolSample{
		DBStats:   pool.Stats(),
		waiting:   gatePressure.waiting.Load(),
		completed: gatePressure.completed.Load(),
		canceled:  gatePressure.canceled.Load(),
		gateWait:  time.Duration(gatePressure.waitNS.Load()),
	}
}

func recordPoolStats(app *newrelic.Application, current, previous poolSample) {
	waited := current.WaitDuration - previous.WaitDuration

	app.RecordCustomMetric(metricWaitCount, float64(current.WaitCount-previous.WaitCount))
	app.RecordCustomMetric(metricWaitDurationMS, float64(waited)/float64(time.Millisecond))
	app.RecordCustomMetric(metricInUse, float64(current.InUse))
	app.RecordCustomMetric(metricIdle, float64(current.Idle))
	app.RecordCustomMetric(metricOpen, float64(current.OpenConnections))
	app.RecordCustomMetric(metricMaxOpen, float64(current.MaxOpenConnections))
	app.RecordCustomMetric(metricGateWaiting, float64(current.waiting))
	app.RecordCustomMetric(metricGateWaitCount, float64(current.completed-previous.completed))
	app.RecordCustomMetric(metricGateCanceled, float64(current.canceled-previous.canceled))
	app.RecordCustomMetric(metricGateWaitDurationMS, float64(current.gateWait-previous.gateWait)/float64(time.Millisecond))
}
