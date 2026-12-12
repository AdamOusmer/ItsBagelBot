// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"testing"

	"ItsBagelBot/app/db/loyalty/ent"
	loyaltyrepo "ItsBagelBot/app/db/loyalty/repository"

	"entgo.io/ent/dialect"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type watchBeginDriver struct {
	dialect.Driver
	beforeBegin func() error
}

func (d *watchBeginDriver) Tx(ctx context.Context) (dialect.Tx, error) {
	if d.beforeBegin != nil {
		if err := d.beforeBegin(); err != nil {
			return nil, err
		}
	}
	return d.Driver.Tx(ctx)
}

func watchBeginHook(store *loyaltyStore) (*loyaltyrepo.Loyalty, *watchBeginDriver) {
	hook := &watchBeginDriver{Driver: store.driver}
	return loyaltyrepo.NewLoyalty(ent.NewClient(ent.Driver(hook)), store.driver, nil, zap.NewNop()), hook
}

func TestWatchMySQLErasureBetweenChunkCommits(t *testing.T) {
	for _, recreate := range []bool{false, true} {
		t.Run(map[bool]string{false: "deleted", true: "recreated"}[recreate], func(t *testing.T) {
			repo, raw := mysqlRetentionRepo(t)
			posting, hook := watchBeginHook(raw)
			begins := 0
			hook.beforeBegin = func() error {
				begins++
				if begins != 5 {
					return nil
				}
				require.Equal(t, watchTotals{256, 2560, 76800, 0, 256}, (watchBulkFixture{repo, raw}).totals(t))
				require.NoError(t, repo.DeleteAccount(t.Context(), 17, 100))
				if recreate {
					return repo.RestoreUser(t.Context(), 17, 101)
				}
				return nil
			}
			a := bulkWatchAward(1, 1000)
			require.NoError(t, posting.ApplyWatchAward(t.Context(), a))
			require.Equal(t, 5, begins)
			require.Equal(t, watchTotals{operations: 1, receipts: 256}, (watchBulkFixture{repo, raw}).totals(t))
			hook.beforeBegin = nil
			require.NoError(t, posting.ApplyWatchAward(t.Context(), a))
			require.Equal(t, watchTotals{operations: 1, receipts: 256}, (watchBulkFixture{repo, raw}).totals(t))
		})
	}
}
