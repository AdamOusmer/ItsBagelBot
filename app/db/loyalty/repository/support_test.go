// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	"ItsBagelBot/app/db/loyalty/ent"
	_ "ItsBagelBot/app/db/loyalty/ent/runtime"
	loyaltyrepo "ItsBagelBot/app/db/loyalty/repository"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/testdb"

	baseent "entgo.io/ent"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newLoyaltyRepo(t *testing.T) (*loyaltyrepo.Loyalty, *ent.Client) {
	t.Helper()
	db, err := sql.Open(testdb.Driver, testdb.MemDSN("loyaltytransfer"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	drv := entsql.OpenDB("sqlite3", db)
	client := ent.NewClient(ent.Driver(drv))
	require.NoError(t, loyaltyrepo.MigrateSchema(context.Background(), client, "sqlite3"))
	repo := loyaltyrepo.NewLoyalty(client, drv, nil, zap.NewNop())
	return repo, client
}

type seedRow struct {
	UserID, ViewerID uint64
	Login            string
	Points           int64
}

func seedBalance(t *testing.T, client *ent.Client, row seedRow) {
	t.Helper()
	err := client.Balance.Create().
		SetUserID(row.UserID).
		SetViewerID(row.ViewerID).
		SetViewerLogin(row.Login).
		SetPoints(row.Points).
		Exec(context.Background())
	require.NoError(t, err)
}

type loyaltyStore struct {
	*ent.Client
	driver *entsql.Driver
}

func watchRetentionRepo(t *testing.T, raw *sql.DB, dialect string) (*loyaltyrepo.Loyalty, *loyaltyStore) {
	t.Helper()
	drv := entsql.OpenDB(dialect, raw)
	client := ent.NewClient(ent.Driver(drv))
	require.NoError(t, loyaltyrepo.MigrateSchema(t.Context(), client, dialect))
	r := loyaltyrepo.NewLoyalty(client, drv, nil, zap.NewNop())
	return r, &loyaltyStore{client, drv}
}

func sqliteRetentionRepo(t *testing.T) (*loyaltyrepo.Loyalty, *loyaltyStore) {
	t.Helper()
	raw, err := sql.Open(testdb.Driver, testdb.MemDSN(testdb.Name("watchretention"+strconv.FormatInt(time.Now().UnixNano(), 10))))
	require.NoError(t, err)
	raw.SetMaxOpenConns(1)
	t.Cleanup(func() { raw.Close() })
	return watchRetentionRepo(t, raw, "sqlite3")
}

func mysqlRetentionRepo(t *testing.T) (*loyaltyrepo.Loyalty, *loyaltyStore) {
	t.Helper()
	raw := testdb.MySQL(t, "loyalty_watch_")
	return watchRetentionRepo(t, raw, "mysql")
}

func watchAward(user, viewer uint64, instance int64) data.WatchAwardDTO {
	return data.WatchAwardDTO{UserID: user, AccountCreatedAt: instance, Generation: "1", LiveSession: "s", WindowID: "w", Entries: []data.LoyaltyEarnEntry{{ViewerID: viewer, ViewerLogin: "viewer", Points: 10, WatchSeconds: 300}}}
}

func failFirstUpdate(conflict error) baseent.Hook {
	var once sync.Once
	return func(next baseent.Mutator) baseent.Mutator {
		return baseent.MutateFunc(func(ctx context.Context, m baseent.Mutation) (baseent.Value, error) {
			err := error(nil)
			if m.Op().Is(baseent.OpUpdate) {
				once.Do(func() { err = conflict })
			}
			if err != nil {
				return nil, err
			}
			return next.Mutate(ctx, m)
		})
	}
}

func fundedLoyalty(t *testing.T, points int64) (*loyaltyrepo.Loyalty, *ent.Client, context.Context) {
	t.Helper()
	repo, client := newLoyaltyRepo(t)
	seedBalance(t, client, seedRow{UserID: 2, ViewerID: 7, Login: "sender", Points: points})
	return repo, client, context.Background()
}

func abortWatch(client *ent.Client, chunk int) func() {
	if chunk == 17 {
		return abortBalance(client, 0)
	}
	return abortBalance(client, uint64((chunk-1)*64+1))
}

func abortBalance(client *ent.Client, viewer uint64) func() {
	active := true
	client.Use(func(next baseent.Mutator) baseent.Mutator {
		return baseent.MutateFunc(func(ctx context.Context, m baseent.Mutation) (baseent.Value, error) {
			if active && abortMutation(m, viewer) {
				return nil, errors.New("chunk abort")
			}
			return next.Mutate(ctx, m)
		})
	})
	return func() { active = false }
}

func abortMutation(m baseent.Mutation, viewer uint64) bool {
	if viewer == 0 {
		return m.Type() == "WatchOperation" && m.Op().Is(baseent.OpUpdateOne)
	}
	id, _ := m.Field("viewer_id")
	return m.Type() == "Balance" && id == viewer
}

func failFirstCreate() baseent.Hook {
	failed := false
	return func(next baseent.Mutator) baseent.Mutator {
		return baseent.MutateFunc(func(ctx context.Context, m baseent.Mutation) (baseent.Value, error) {
			if !failed && m.Op().Is(baseent.OpCreate) {
				failed = true
				return nil, errors.New("write failed")
			}
			return next.Mutate(ctx, m)
		})
	}
}

func requireBalanceTotals(t *testing.T, row *ent.Balance, points int64, seconds uint64) {
	t.Helper()
	require.Equal(t, points, row.Points)
	require.Equal(t, seconds, row.WatchSeconds)
}
