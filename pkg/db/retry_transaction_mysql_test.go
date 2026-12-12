// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package db_test

import (
	"sync"
	"sync/atomic"
	"testing"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/internal/testdb"
	"ItsBagelBot/pkg/db"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/require"
)

func TestRetryWithTxMySQLRollsBackEveryStatement(t *testing.T) {
	raw := testdb.MySQL(t, "db_retry_")
	client := ent.NewClient(ent.Driver(entsql.OpenDB("mysql", raw)))
	require.NoError(t, client.Schema.Create(t.Context()))
	for _, id := range []uint64{1, 2} {
		require.NoError(t, client.AccountFence.Create().SetID(id).SetAccountCreatedAt(0).Exec(t.Context()))
	}
	var ready sync.WaitGroup
	ready.Add(2)
	var attempts atomic.Int32
	errs := make(chan error, 2)
	for _, id := range []uint64{1, 2} {
		go func() {
			first := true
			errs <- db.RetryWithTx(t.Context(), client, func(tx *ent.Tx) error {
				attempts.Add(1)
				if err := tx.AccountFence.UpdateOneID(id).AddAccountCreatedAt(1).Exec(t.Context()); err != nil {
					return err
				}
				if first {
					first = false
					ready.Done()
					ready.Wait()
				}
				return tx.AccountFence.UpdateOneID(3 - id).AddAccountCreatedAt(1).Exec(t.Context())
			})
		}()
	}
	for range 2 {
		require.NoError(t, <-errs)
	}
	for _, row := range client.AccountFence.Query().AllX(t.Context()) {
		require.EqualValues(t, 2, row.AccountCreatedAt)
	}
	require.GreaterOrEqual(t, attempts.Load(), int32(3))
}
