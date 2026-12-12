// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/internal/testdb"

	"github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFreezeMySQLCopyIsolation(t *testing.T) {
	raw := freezeMySQL(t, "loyalty_freeze_copy_")
	repo := mysqlReplica(t, raw)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	award := balanceWriter{channel: 1}.award(0)
	require.NoError(t, repo.ApplyWatchAward(ctx, award))
	ready, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	repo.client.FreezeBalance.Use(func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			once.Do(func() { close(ready) })
			select {
			case <-release:
				return next.Mutate(ctx, m)
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		})
	})
	done := make(chan error, 1)
	go func() { _, err := repo.Freeze(ctx, FreezeRequest{UserID: 1, Minutes: 5}); done <- err }()
	select {
	case <-ready:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	award.WindowID = "after-copy"
	err := repo.ApplyWatchAward(ctx, award)
	close(release)
	require.NoError(t, err)
	require.NoError(t, <-done)
}

func freezeMySQL(t *testing.T, prefix string) *testdb.ObservedDriver {
	t.Helper()
	return loyaltyMySQL(t, prefix, func(cfg *mysql.Config) {
		cfg.Params["innodb_lock_wait_timeout"] = "5"
	})
}

func TestFreezeMySQLSerializesResetAndCleanup(t *testing.T) {
	raw := freezeMySQL(t, "loyalty_freeze_race_")
	repo := mysqlReplica(t, raw)
	before := observedLocks(raw)
	for round := range 20 {
		channel := uint64(round + 1)
		runFreezeMySQLRace(t, repo, channel)
	}
	after := observedLocks(raw)
	assert.Equal(t, before.deadlocks, after.deadlocks)
}

func runFreezeMySQLRace(t *testing.T, repo *Loyalty, channel uint64) {
	t.Helper()
	ctx := t.Context()
	require.NoError(t, repo.ApplyWatchAward(ctx, balanceWriter{channel: channel}.award(0)))
	start := make(chan struct{})
	var workers sync.WaitGroup
	for _, op := range []struct {
		name string
		run  func() error
	}{
		{"freeze", func() error {
			_, err := repo.Freeze(ctx, FreezeRequest{UserID: channel, Minutes: 5})
			if errors.Is(err, ErrStandingsAccountRetired) {
				return nil
			}
			return err
		}},
		{"reset", func() error {
			_, err := repo.BalanceReset(ctx, channel)
			if errors.Is(err, ErrFrozen) {
				return nil
			}
			return err
		}},
		{"delete", func() error { return repo.DeleteAccount(ctx, channel, balanceCreated) }},
	} {
		workers.Go(func() {
			<-start
			assert.NoError(t, op.run(), op.name)
		})
	}
	close(start)
	workers.Wait()
}
