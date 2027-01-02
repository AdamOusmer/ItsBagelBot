// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"math"
	"testing"
	"time"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/balance"
	loyaltyrepo "ItsBagelBot/app/db/loyalty/repository"
	"ItsBagelBot/internal/domain/event/data"

	"github.com/stretchr/testify/require"
)

const earnedFenceUser = 17

func TestEarnedMySQLConcurrentDeliveriesShareFence(t *testing.T) {
	repo, raw, ctx, tx := earnedMySQLFenceFixture(t)
	require.NoError(t, postEarnings(ctx, repo, 1, earnedFenceDelivery("seed", 1)))
	_, err := tx.Balance.Query().Where(balance.UserID(earnedFenceUser), balance.ViewerID(1)).ForUpdate().Only(ctx)
	require.NoError(t, err)

	first := submitEarnedFenceDelivery(ctx, repo, 2, earnedFenceDelivery("first", 1))
	assertPending(t, first)
	second := earnedFenceDelivery("second", 2)
	later := submitEarnedFenceDelivery(ctx, repo, 3, second)
	assertPending(t, later)
	require.NoError(t, tx.Commit())
	require.NoError(t, <-later)
	require.NoError(t, <-first)
	assertEarnedFenceTotals(t, raw, earnedFenceTotals{receipts: 0, balances: 2, points: 30})

	require.NoError(t, postEarnings(ctx, repo, 3, second))
	second.Entries[0].Points++
	require.NoError(t, postEarnings(ctx, repo, 3, second))
	assertEarnedFenceTotals(t, raw, earnedFenceTotals{receipts: 0, balances: 2, points: 30})
}

func TestEarnedMySQLDeliveriesWaitForRetirement(t *testing.T) {
	repo, raw, ctx, tx := earnedMySQLFenceFixture(t)
	require.NoError(t, repo.RestoreUser(ctx, earnedFenceUser, 100))
	err := tx.AccountFence.UpdateOneID(earnedFenceUser).SetDeleted(1).Exec(ctx)
	require.NoError(t, err)

	first := submitEarnedFenceDelivery(ctx, repo, 2, earnedFenceDelivery("first", 1))
	second := submitEarnedFenceDelivery(ctx, repo, 3, earnedFenceDelivery("second", 2))
	assertPending(t, first)
	assertPending(t, second)
	require.NoError(t, tx.Commit())
	require.NoError(t, <-first)
	require.NoError(t, <-second)
	assertEarnedFenceTotals(t, raw, earnedFenceTotals{receipts: 0})
}

func TestEarnedMySQLConcurrentBalanceOverflowRetiresInvalidSequence(t *testing.T) {
	repo, raw, ctx, tx := earnedMySQLFenceFixture(t)
	require.NoError(t, postEarnings(ctx, repo, 1, earnedFenceDelivery("seed", 1)))
	err := tx.Balance.Update().Where(balance.UserID(earnedFenceUser), balance.ViewerID(1)).SetWatchSeconds(math.MaxUint64).Exec(ctx)
	require.NoError(t, err)

	delivery := earnedFenceDelivery("overflow", 1)
	delivery.Entries[0].WatchSeconds = 1
	result := submitEarnedFenceDelivery(ctx, repo, 2, delivery)
	assertPending(t, result)
	require.NoError(t, tx.Commit())
	require.NoError(t, <-result)
	require.EqualValues(t, 2, raw.CounterOffset.GetX(t.Context(), data.EarnedSubject(earnedFenceUser)).LastSeq)
	assertEarnedFenceTotals(t, raw, earnedFenceTotals{receipts: 0, balances: 1, points: 10})
}

func earnedFenceDelivery(batchID string, viewer uint64) data.LoyaltyEarnedDTO {
	return data.LoyaltyEarnedDTO{
		BatchID: batchID,
		UserID:  earnedFenceUser,
		Entries: []data.LoyaltyEarnEntry{{ViewerID: viewer, Points: 10}},
	}
}

func earnedMySQLFenceFixture(t *testing.T) (*loyaltyrepo.Loyalty, *loyaltyStore, context.Context, *ent.Tx) {
	t.Helper()
	repo, raw := mysqlRetentionRepo(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	tx, err := raw.Tx(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })
	return repo, raw, ctx, tx
}

func submitEarnedFenceDelivery(ctx context.Context, repo *loyaltyrepo.Loyalty, seq uint64, dto data.LoyaltyEarnedDTO) <-chan error {
	done := make(chan error, 1)
	go func() { done <- postEarnings(ctx, repo, seq, dto) }()
	return done
}

func assertPending(t *testing.T, result <-chan error) {
	t.Helper()
	select {
	case err := <-result:
		t.Fatalf("completed while row was locked: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
}

type earnedFenceTotals struct{ receipts, balances, points int }

func assertEarnedFenceTotals(t *testing.T, raw *loyaltyStore, expected earnedFenceTotals) {
	t.Helper()
	var totals earnedFenceTotals
	totals.receipts = raw.EarnedReceipt.Query().CountX(t.Context())
	for _, row := range raw.Balance.Query().Select(balance.FieldPoints).AllX(t.Context()) {
		totals.balances++
		totals.points += int(row.Points)
	}
	require.Equal(t, expected, totals)
}
