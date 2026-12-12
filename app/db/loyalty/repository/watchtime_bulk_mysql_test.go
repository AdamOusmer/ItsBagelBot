// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"fmt"
	"testing"

	"entgo.io/ent"
	"github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/require"
)

func TestWatchBulkMySQLRetriesWholeTransaction(t *testing.T) {
	for _, code := range []int{1213, 1205} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			repo, raw := mysqlRetentionRepo(t)

			seed := bulkWatchAward(900, 950)
			seed.Chunk = 1
			require.NoError(t, repo.ApplyWatchAward(t.Context(), seed))
			failed := false
			raw.Balance.Use(func(next ent.Mutator) ent.Mutator {
				return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
					id, _ := m.Field("viewer_id")
					if !failed && id == uint64(1000) {
						failed = true
						return nil, &mysql.MySQLError{Number: uint16(code)}
					}
					return next.Mutate(ctx, m)
				})
			})
			a := bulkWatchAward(1, 1000)
			require.NoError(t, repo.ApplyWatchAward(t.Context(), a))
			require.NoError(t, repo.ApplyWatchAward(t.Context(), a))
			fixture := watchBulkFixture{repo: repo, raw: raw}
			require.Equal(t, watchTotals{1000, 10000, 300000, 2, 1000}, fixture.totals(t))
			require.True(t, failed)
		})
	}
}
