// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

//go:build !staging

package databoot_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"testing"
	"time"

	"ItsBagelBot/app/db/admin/ent"
	"ItsBagelBot/pkg/svcboot"
	"ItsBagelBot/pkg/svcboot/databoot"

	"entgo.io/ent/dialect"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestMustOpenRequiresConfiguredSchemaBeforeConnecting(t *testing.T) {
	t.Setenv("DB_USER", "test-user")
	t.Setenv("DB_PASS", "test-password")
	t.Setenv("DB_SCHEMA", "")
	t.Setenv("DB_CA_CERT", "")
	require.PanicsWithValue(t, "missing required environment variable: DB_SCHEMA", func() {
		databoot.MustOpen(svcboot.Core{}, ent.NewClient, ent.Driver, nil)
	})
}

func TestMustOpenOwnsIndependentClientsAndMigrations(t *testing.T) {
	configureDatabase(t)
	deadline := time.Now().Add(8 * time.Minute)
	ctx, cancel := context.WithDeadline(t.Context(), deadline)
	defer cancel()
	core := svcboot.Core{Ctx: ctx, Log: zap.NewNop()}
	var migrated []*ent.Client
	migrate := func(ctx context.Context, client *ent.Client, name string) error {
		got, ok := ctx.Deadline()
		require.True(t, ok)
		require.Equal(t, deadline, got)
		require.Equal(t, dialect.MySQL, name)
		migrated = append(migrated, client)
		return nil
	}

	t.Setenv("DB_AUTO_MIGRATE", "")
	first, one := databoot.MustOpen(core, ent.NewClient, ent.Driver, migrate)
	t.Setenv("DB_AUTO_MIGRATE", "false")
	second, two := databoot.MustOpen(core, ent.NewClient, ent.Driver, migrate)
	defer two.Close()
	require.NoError(t, two.Migrate(func(context.Context) error { t.Fatal("disabled backfill ran"); return nil }))
	require.Len(t, migrated, 1)
	require.Same(t, first, migrated[0])

	one.Close()
	require.NotSame(t, first, second)
	require.NotSame(t, one.Driver.DB(), two.Driver.DB())
	require.ErrorContains(t, one.Driver.DB().PingContext(t.Context()), "database is closed")
}

func TestMigrationWithoutParentDeadlineIsBounded(t *testing.T) {
	configureDatabase(t)
	t.Setenv("DB_AUTO_MIGRATE", "true")
	core := svcboot.Core{Ctx: t.Context(), Log: zap.NewNop()}
	start := time.Now()
	_, store := databoot.MustOpen(core, ent.NewClient, ent.Driver, func(ctx context.Context, _ *ent.Client, _ string) error {
		deadline, ok := ctx.Deadline()
		require.True(t, ok)
		require.WithinDuration(t, start.Add(5*time.Minute), deadline, 5*time.Second)
		return nil
	})
	store.Close()
}

func configureDatabase(t *testing.T) {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), NotAfter: time.Now().AddDate(1, 0, 0), IsCA: true, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, ca, ca, pub, key)
	require.NoError(t, err)
	t.Setenv("DB_CA_CERT", string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})))
	t.Setenv("DB_CLIENT_CERT", "")
	t.Setenv("DB_CLIENT_KEY", "")
	t.Setenv("DB_KEEPALIVE_ENABLED", "false")
	t.Setenv("DB_ADDR", "127.0.0.1:1")
	t.Setenv("DB_USER", "test-user")
	t.Setenv("DB_PASS", "test-password")
	t.Setenv("DB_SCHEMA", "test_schema")
}
