// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
package repository_test

import (
	"context"
	"testing"

	loyaltyrepo "ItsBagelBot/app/db/loyalty/repository"
	"ItsBagelBot/internal/domain/event/data"

	"github.com/stretchr/testify/require"
)

func TestWatchPostingDedupsChunkAndViewerAcrossChunks(t *testing.T) {
	repo, _ := newLoyaltyRepo(t)
	ctx := context.Background()
	a := watchAward(17, 77, 100)
	require.NoError(t, repo.ApplyWatchAward(ctx, a))
	require.NoError(t, repo.ApplyWatchAward(ctx, a))
	a.Chunk = 1
	require.NoError(t, repo.ApplyWatchAward(ctx, a))
	row, found, err := repo.BalanceGet(ctx, 17, 77)
	require.NoError(t, err)
	require.True(t, found)
	requireBalanceTotals(t, row, 10, 300)
	other := watchAward(18, 77, 100)
	require.NoError(t, repo.ApplyWatchAward(ctx, other))
	row, found, err = repo.BalanceGet(ctx, 18, 77)
	require.NoError(t, err)
	require.True(t, found)
	require.EqualValues(t, 10, row.Points)
	a.Entries[0].Points = 11
	require.ErrorContains(t, repo.ApplyWatchAward(ctx, a), "payload mismatch")
}

func TestWatchPostingDeletionAndRecreationFence(t *testing.T) {
	repo, _ := newLoyaltyRepo(t)
	ctx := context.Background()
	require.NoError(t, repo.RestoreUser(ctx, 17, 100))
	a := watchAward(17, 77, 100)
	require.NoError(t, postEarnings(ctx, repo, 1, data.LoyaltyEarnedDTO{BatchID: "before-retirement", UserID: 17, Entries: a.Entries}))
	require.NoError(t, repo.DeleteAccount(ctx, 17, 100))
	require.NoError(t, repo.ApplyWatchAward(ctx, a))
	late := data.LoyaltyEarnedDTO{BatchID: "after-retirement", UserID: 17, Entries: a.Entries}
	require.NoError(t, postEarnings(ctx, repo, 2, late))
	_, found, err := repo.BalanceGet(ctx, 17, 77)
	require.NoError(t, err)
	require.False(t, found)
	require.NoError(t, repo.RestoreUser(ctx, 17, 100))
	a.Chunk = 2
	require.NoError(t, repo.ApplyWatchAward(ctx, a))
	_, found, err = repo.BalanceGet(ctx, 17, 77)
	require.NoError(t, err)
	require.False(t, found)
	err = repo.RestoreUser(ctx, 17, 101)
	require.NoError(t, err)
	require.NoError(t, repo.DeleteAccount(ctx, 17, 100))
	a.AccountCreatedAt = 101
	require.NoError(t, repo.ApplyWatchAward(ctx, a))
	row, found, err := repo.BalanceGet(ctx, 17, 77)
	require.NoError(t, err)
	require.True(t, found)
	require.EqualValues(t, 10, row.Points)
	a.AccountCreatedAt = 100
	a.Chunk = 3
	require.NoError(t, repo.ApplyWatchAward(ctx, a))
	row, _, err = repo.BalanceGet(ctx, 17, 77)
	require.NoError(t, err)
	require.EqualValues(t, 10, row.Points)
}

func TestWatchFailedPostingRemainsReplayable(t *testing.T) {
	repo, raw := sqliteRetentionRepo(t)
	ctx := context.Background()
	a := watchAward(17, 77, 100)
	_, _, err := repo.BalanceAdjustViewer(ctx, loyaltyrepo.BalanceAdjustment{UserID: 17, ViewerID: 77, ViewerLogin: "viewer", Value: 100, Absolute: true})
	require.NoError(t, err)
	raw.Balance.Use(failFirstCreate())
	require.ErrorContains(t, repo.ApplyWatchAward(ctx, a), "write failed")
	row, found, err := repo.BalanceGet(ctx, 17, 77)
	require.NoError(t, err)
	require.True(t, found)
	requireBalanceTotals(t, row, 100, 0)
	require.NoError(t, repo.ApplyWatchAward(ctx, a))
	row, _, err = repo.BalanceGet(ctx, 17, 77)
	require.NoError(t, err)
	requireBalanceTotals(t, row, 110, 300)
}

func TestUnknownDeletionCannotRetireKnownAccount(t *testing.T) {
	repo, _ := newLoyaltyRepo(t)
	ctx := t.Context()
	err := repo.RestoreUser(ctx, 17, 101)
	require.NoError(t, err)
	a := watchAward(17, 77, 101)
	require.NoError(t, repo.ApplyWatchAward(ctx, a))
	require.NoError(t, repo.DeleteAccount(ctx, 17, 0))
	row, found, err := repo.BalanceGet(ctx, 17, 77)
	require.NoError(t, err)
	require.True(t, found)
	require.EqualValues(t, 10, row.Points)
	a.WindowID = "next"
	require.NoError(t, repo.ApplyWatchAward(ctx, a))
	row, found, err = repo.BalanceGet(ctx, 17, 77)
	require.NoError(t, err)
	require.True(t, found)
	require.EqualValues(t, 20, row.Points)
}
