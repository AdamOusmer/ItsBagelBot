// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package databoot

import (
	"context"
	"database/sql"

	"ItsBagelBot/pkg/db"
	"ItsBagelBot/pkg/health"
	"ItsBagelBot/pkg/svcboot"

	entsql "entgo.io/ent/dialect/sql"
	"go.uber.org/zap"
)

type Options struct {
}

func MustEntDriver(core svcboot.Core) *entsql.Driver {
	return MustEntDriverWith(core, Options{})
}

func MustEntDriverWith(core svcboot.Core, opts Options) *entsql.Driver {
	driver, err := db.NewDriver(databaseConfig(core))
	svcboot.FatalIf(core.Log, err, "failed to open database")
	return driver
}

func AutoMigrate(ctx context.Context, log *zap.Logger, create func(context.Context) error) {
	if !migrationsEnabled() {
		return
	}
	svcboot.FatalIf(log, create(ctx), "failed to run migrations")
}

type Health struct {
	svcboot.Health
	Pool *sql.DB
}

func ServeHealth(d Health, extra ...health.Check) {
	checks := make([]health.Check, 0, len(extra)+1)
	checks = append(checks, extra...)
	checks = append(checks, health.Degrades(db.HealthCheck(databaseCheck, d.Pool)))
	svcboot.ServeHealth(d.Health, checks...)
}
