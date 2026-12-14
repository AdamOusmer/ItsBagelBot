// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package databoot

import (
	"context"
	"io"
	"time"

	"ItsBagelBot/pkg/db"

	"ItsBagelBot/pkg/health"
	"ItsBagelBot/pkg/svcboot"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
)

type Store struct {
	Driver *entsql.Driver
	core   svcboot.Core
	client io.Closer
}

func MustOpen[C io.Closer, O any](core svcboot.Core, newClient func(...O) C, withDriver func(dialect.Driver) O, migrate func(context.Context, C, string) error) (C, Store) {
	driver, err := db.NewDriver(databaseConfig(core))
	svcboot.FatalIf(core.Log, err, "failed to open database")
	client := newClient(withDriver(driver))
	store := Store{Driver: driver, core: core, client: client}
	err = store.Migrate(func(ctx context.Context) error { return migrate(ctx, client, driver.Dialect()) })
	svcboot.FatalIf(core.Log, err, "failed to run migrations")
	return client, store
}

func (s Store) Migrate(run func(context.Context) error) error {
	if !migrationsEnabled() {
		return nil
	}
	if _, ok := s.core.Ctx.Deadline(); ok {
		return run(s.core.Ctx)
	}
	ctx, cancel := context.WithTimeout(s.core.Ctx, 5*time.Minute)
	defer cancel()
	return run(ctx)
}

func (s Store) Close() {
	if err := s.client.Close(); err != nil {
		s.core.Log.Warn("failed to close database", zap.Error(err))
	}
}

func (s Store) NewHealthSet(nc *nats.Conn, queue string, extra ...health.Check) *health.Set {
	checks := make([]health.Check, 0, len(extra)+1)
	checks = append(checks, extra...)
	checks = append(checks, health.Degrades(db.HealthCheck(databaseCheck, s.Driver.DB())))
	return svcboot.NewHealthSet(svcboot.Health{
		Log: s.core.Log, NC: nc, Service: s.core.Service, QueueGroup: queue, ListenAddr: s.core.ListenAddr,
	}, checks...)
}

func (s Store) ServeHealth(nc *nats.Conn, queue string, extra ...health.Check) {
	health.ServeSet(s.core.ListenAddr, s.NewHealthSet(nc, queue, extra...))
}
