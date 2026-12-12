// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"fmt"
	"testing"
	"time"

	loyaltyrepo "ItsBagelBot/app/db/loyalty/repository"

	"github.com/stretchr/testify/require"
)

func TestWatchRetentionRejectsReplayAfterPruning(t *testing.T) {
	r, raw := sqliteRetentionRepo(t)
	checkWatchRetentionReplay(t, r, raw)
}

func checkWatchRetentionReplay(t *testing.T, r *loyaltyrepo.Loyalty, raw *loyaltyStore) {
	t.Helper()
	ctx := t.Context()
	now := time.Now()
	a := watchAward(71, 81, 100)
	a.WindowStartedAtUnixMilli = now.Add(-9 * 24 * time.Hour).UnixMilli()
	require.NoError(t, r.ApplyWatchAward(ctx, a))
	ageHistory(t, raw, now.Add(-9*24*time.Hour).Unix())
	cutoff := now.Add(-8 * 24 * time.Hour).UnixMilli()
	require.NoError(t, r.PruneWatchHistory(ctx, cutoff))
	assertHistoryEmpty(t, raw)
	require.NoError(t, r.ApplyWatchAward(ctx, a))
	a.Chunk++
	require.NoError(t, r.ApplyWatchAward(ctx, a))
	row, found, err := r.BalanceGet(ctx, 71, 81)
	require.NoError(t, err)
	require.True(t, found)
	requireBalanceTotals(t, row, 10, 300)
	require.NoError(t, r.PruneWatchHistory(ctx, cutoff-1000))
	finalized := raw.WatchRetention.GetX(ctx, 1).FinalizedWindowMs
	require.Equal(t, cutoff, finalized)
	a.WindowID = "current"
	a.WindowStartedAtUnixMilli = now.UnixMilli()
	require.NoError(t, r.ApplyWatchAward(ctx, a))
	row, _, err = r.BalanceGet(ctx, 71, 81)
	require.NoError(t, err)
	require.EqualValues(t, 20, row.Points)
}

func TestWatchRetentionClampsAgeAndPreservesProtectedOutboxWindow(t *testing.T) {
	r, raw := sqliteRetentionRepo(t)
	ctx := t.Context()
	now := time.Now()
	protected := now.Add(-9 * 24 * time.Hour).UnixMilli()
	require.NoError(t, r.PruneWatchHistory(ctx, protected-1))
	a := watchAward(72, 82, 100)
	a.WindowStartedAtUnixMilli = protected
	require.NoError(t, r.ApplyWatchAward(ctx, a))
	row, found, err := r.BalanceGet(ctx, 72, 82)
	require.NoError(t, err)
	require.True(t, found)
	require.EqualValues(t, 10, row.Points)
	err = r.PruneWatchHistory(ctx, now.UnixMilli())
	require.NoError(t, err)
	finalized := raw.WatchRetention.GetX(ctx, 1).FinalizedWindowMs
	require.LessOrEqual(t, finalized, time.Now().Add(-7*24*time.Hour).UnixMilli())
	require.GreaterOrEqual(t, finalized, now.Add(-7*24*time.Hour).UnixMilli())
}

func TestWatchRetentionDrainsMultipleBatches(t *testing.T) {
	r, raw := sqliteRetentionRepo(t)
	ctx := t.Context()
	old := time.Now().Add(-9 * 24 * time.Hour)
	tx, err := raw.Tx(ctx)
	require.NoError(t, err)
	for i := 0; i < 1005; i++ {
		id := fmt.Sprintf("%064d", i)
		require.NoError(t, tx.WatchOperation.Create().SetID(id).SetPayloadHash(id).SetUserID(73).SetCreatedAt(old.Unix()).Exec(ctx))
		require.NoError(t, tx.WatchViewer.Create().SetID(id).SetUserID(73).SetCreatedAt(old.Unix()).Exec(ctx))
	}
	require.NoError(t, tx.Commit())
	for range 2 {
		require.NoError(t, r.PruneWatchHistory(ctx, time.Now().Add(-8*24*time.Hour).UnixMilli()))
		assertHistoryEmpty(t, raw)
	}
}

func TestWatchRetentionPreservesWindowAboveBarrierInSameCreatedSecond(t *testing.T) {
	r, raw := sqliteRetentionRepo(t)
	ctx := t.Context()
	cutoff := time.Now().Add(-8 * 24 * time.Hour).UnixMilli()
	a := watchAward(75, 85, 100)
	a.WindowStartedAtUnixMilli = cutoff + 1
	require.NoError(t, r.ApplyWatchAward(ctx, a))
	// Creation-time pruning alone would drop a still-replayable row.
	ageHistory(t, raw, cutoff/1000)
	require.NoError(t, r.PruneWatchHistory(ctx, cutoff))
	require.NoError(t, r.ApplyWatchAward(ctx, a))
	a.Chunk++
	require.NoError(t, r.ApplyWatchAward(ctx, a))
	row, found, err := r.BalanceGet(ctx, 75, 85)
	require.NoError(t, err)
	require.True(t, found)
	require.EqualValues(t, 10, row.Points)
}

func ageHistory(t *testing.T, store *loyaltyStore, stamp int64) {
	t.Helper()
	require.NoError(t, store.WatchOperation.Update().SetCreatedAt(stamp).Exec(t.Context()))
	require.NoError(t, store.WatchViewer.Update().SetCreatedAt(stamp).Exec(t.Context()))
}

func assertHistoryEmpty(t *testing.T, store *loyaltyStore) {
	t.Helper()
	require.Zero(t, store.WatchOperation.Query().CountX(t.Context()))
	require.Zero(t, store.WatchViewer.Query().CountX(t.Context()))
}
