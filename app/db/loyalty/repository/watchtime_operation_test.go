// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	atlas "ariga.io/atlas/sql/schema"
	entschema "entgo.io/ent/dialect/sql/schema"
	"testing"

	loyaltyrepo "ItsBagelBot/app/db/loyalty/repository"

	"github.com/stretchr/testify/require"
)

func TestWatchOperationMigrationPreservesCompletedReplay(t *testing.T) {
	for dialect, open := range map[string]func(*testing.T) (*loyaltyrepo.Loyalty, *loyaltyStore){
		"sqlite": sqliteRetentionRepo,
		"mysql":  mysqlRetentionRepo,
	} {
		t.Run(dialect, func(t *testing.T) {
			repo, raw := open(t)
			checkReceiptKeys(t, raw)
			a := bulkWatchAward(1, 1000)
			require.NoError(t, repo.ApplyWatchAward(t.Context(), a))
			for range 2 {
				require.NoError(t, loyaltyrepo.MigrateSchema(t.Context(), raw.Client, raw.driver.Dialect()))
				require.NoError(t, repo.ApplyWatchAward(t.Context(), a))
				require.Equal(t, watchTotals{1000, 10000, 300000, 1, 1000}, (watchBulkFixture{repo, raw}).totals(t))
			}
		})
	}
}

func checkReceiptKeys(t *testing.T, store *loyaltyStore) {
	t.Helper()
	expected := map[string][]string{
		"loyalty_balance_credits": {"user_id", "key_hash"},
		"loyalty_snapshots":       {"user_id", "snapshot_id"},
		"loyalty_freeze_balances": {"user_id", "snapshot_id", "viewer_id"},
	}
	require.NoError(t, store.Schema.Create(t.Context(), entschema.WithDiffHook(func(entschema.Differ) entschema.Differ {
		return entschema.DiffFunc(func(current, _ *atlas.Schema) ([]atlas.Change, error) {
			for name, want := range expected {
				table, ok := current.Table(name)
				require.True(t, ok, name)
				require.NotNil(t, table.PrimaryKey, name)
				var got []string
				for _, part := range table.PrimaryKey.Parts {
					got = append(got, part.C.Name)
				}
				require.Equal(t, want, got, name)
			}
			return nil, nil
		})
	})))
}
