// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/accountfence"
	"ItsBagelBot/app/db/loyalty/ent/counter"

	"github.com/stretchr/testify/require"
)

func counterMySQLFenceFixture(t *testing.T) (*counterReplica, *ent.Client, *ent.Tx) {
	t.Helper()
	ctx := t.Context()
	raw := loyaltyMySQL(t, "loyalty_counter_fence_")
	p := counterMySQLReplica(t, raw, "replica.0")
	require.NoError(t, p.repo.RestoreUser(ctx, 7, 1))
	tx, err := p.repo.client.Tx(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })
	return p, p.repo.client, tx
}

func TestCounterMySQLBatchSharesFenceWithAnotherBatch(t *testing.T) {
	p, raw, tx := counterMySQLFenceFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	row, err := tx.AccountFence.Query().Where(accountfence.IDEQ(7)).ForShare().Only(ctx)
	require.NoError(t, err)
	id := row.ID
	event := counterTestEvent(1)
	event.UserID = id
	require.NoError(t, p.apply(ctx, event))

	value := raw.Counter.Query().Where(counter.UserID(7), counter.Name("deaths")).OnlyX(ctx).Value
	require.EqualValues(t, 1, value)
}

func TestCounterMySQLBatchWaitsForFenceRetirement(t *testing.T) {
	p, raw, tx := counterMySQLFenceFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	err := tx.AccountFence.UpdateOneID(7).SetDeleted(1).Exec(ctx)
	require.NoError(t, err)
	event := counterTestEvent(1)
	event.UserID = 7
	result := make(chan error, 1)
	go func() { result <- p.apply(ctx, event) }()
	select {
	case err := <-result:
		t.Fatalf("fence not held: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	require.NoError(t, tx.Commit())
	require.NoError(t, <-result)

	require.Zero(t, raw.Counter.Query().Where(counter.UserID(7)).CountX(ctx))
}
