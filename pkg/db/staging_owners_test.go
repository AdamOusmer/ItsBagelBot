// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

//go:build staging

package db_test

import (
	"context"
	"os"
	"testing"

	commands "ItsBagelBot/app/db/commands/ent"
	_ "ItsBagelBot/app/db/commands/ent/runtime"
	loyalty "ItsBagelBot/app/db/loyalty/ent"
	_ "ItsBagelBot/app/db/loyalty/ent/runtime"
	loyaltyrepo "ItsBagelBot/app/db/loyalty/repository"
	modules "ItsBagelBot/app/db/modules/ent"
	_ "ItsBagelBot/app/db/modules/ent/runtime"
	modulesrepo "ItsBagelBot/app/db/modules/repository"
	users "ItsBagelBot/app/db/users/ent"
	_ "ItsBagelBot/app/db/users/ent/runtime"
	"ItsBagelBot/pkg/db"
	"ItsBagelBot/pkg/svcboot"
	"ItsBagelBot/pkg/svcboot/databoot"

	"entgo.io/ent/dialect"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestStagingOwnersMigrateFreshFilesAndReopen(t *testing.T) {
	dir := db.IsolateStaging(t)
	t.Setenv("DB_AUTO_MIGRATE", "false")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASS", "")
	t.Setenv("DB_SCHEMA", "../untrusted")
	t.Setenv("DB_ADDR", "127.0.0.1:1")
	for _, owner := range []string{"commands", "loyalty", "modules", "users"} {
		t.Run(owner, func(t *testing.T) {
			migrateStagingFile(t, owner)
			migrateStagingFile(t, owner)
		})
	}
	files, err := os.ReadDir(dir)
	require.NoError(t, err)
	var names []string
	for _, file := range files {
		info, err := file.Info()
		require.NoError(t, err)
		require.Positive(t, info.Size())
		names = append(names, file.Name())
	}
	require.Equal(t, []string{"commands.sqlite", "loyalty.sqlite", "modules.sqlite", "users.sqlite"}, names)
}

func migrateStagingFile(t *testing.T, owner string) {
	t.Helper()
	core := svcboot.Core{Service: owner, Log: zap.NewNop(), Ctx: t.Context()}
	store := migrateOwner(core)
	defer store.Close()
	driver := store.Driver
	require.Equal(t, dialect.SQLite, driver.Dialect())
	require.Equal(t, 1, driver.DB().Stats().MaxOpenConnections)
	require.NoError(t, db.HealthCheck("sqlite", driver.DB()).Probe(core.Ctx))
}

func migrateOwner(core svcboot.Core) databoot.Store {
	var store databoot.Store
	switch core.Service {
	case "commands":
		_, store = databoot.MustOpen(core, commands.NewClient, commands.Driver, func(ctx context.Context, c *commands.Client, _ string) error { return c.Schema.Create(ctx) })
	case "modules":
		_, store = databoot.MustOpen(core, modules.NewClient, modules.Driver, modulesrepo.MigrateSchema)
	case "loyalty":
		_, store = databoot.MustOpen(core, loyalty.NewClient, loyalty.Driver, loyaltyrepo.MigrateSchema)
	case "users":
		_, store = databoot.MustOpen(core, users.NewClient, users.Driver, func(ctx context.Context, c *users.Client, _ string) error { return c.Schema.Create(ctx) })
	}
	return store
}
