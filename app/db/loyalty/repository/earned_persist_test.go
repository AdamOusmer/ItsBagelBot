// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
package repository_test

import (
	"context"
	"database/sql"
	"math"
	"path/filepath"
	"testing"

	"ItsBagelBot/app/db/loyalty/ent"
	loyaltyrepo "ItsBagelBot/app/db/loyalty/repository"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/testdb"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestEarnedFailureRollbackAndRestartReplay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "loyalty.db")
	raw, err := sql.Open(testdb.Driver, path+"?_fk=1")
	require.NoError(t, err)
	driver := entsql.OpenDB("sqlite3", raw)
	client := ent.NewClient(ent.Driver(driver))
	require.NoError(t, loyaltyrepo.MigrateSchema(t.Context(), client, "sqlite3"))
	r := loyaltyrepo.NewLoyalty(client, driver, nil, zap.NewNop())
	dto := data.LoyaltyEarnedDTO{BatchID: "stable-earned-batch", UserID: 17, Entries: []data.LoyaltyEarnEntry{{ViewerID: 7, Points: 10}, {ViewerID: 8, Points: 20}}}
	for viewer := uint64(9); viewer <= 1006; viewer++ {
		dto.Entries = append(dto.Entries, data.LoyaltyEarnEntry{ViewerID: viewer, Points: 1})
	}
	resume := abortBalance(client, 1006)
	require.Error(t, r.ApplyEarned(t.Context(), dto))
	require.Zero(t, client.Balance.Query().CountX(t.Context()))
	require.Zero(t, client.EarnedReceipt.Query().CountX(t.Context()))
	resume()
	require.NoError(t, r.ApplyEarned(t.Context(), dto))
	require.NoError(t, raw.Close())
	raw2, err := sql.Open(testdb.Driver, path+"?_fk=1")
	require.NoError(t, err)
	t.Cleanup(func() { raw2.Close() })
	restarted, _ := watchRetentionRepo(t, raw2, "sqlite3")
	require.NoError(t, restarted.ApplyEarned(t.Context(), dto))
	for viewer, points := range map[uint64]int64{7: 10, 8: 20} {
		balance, found, err := restarted.BalanceGet(t.Context(), 17, viewer)
		require.NoError(t, err)
		require.True(t, found)
		require.Equal(t, points, balance.Points)
	}
	dto.Entries[0].Points++
	require.ErrorContains(t, restarted.ApplyEarned(t.Context(), dto), "payload mismatch")
}

func TestEarnedRetiredAccountDoesNotResurrect(t *testing.T) {
	r, _ := sqliteRetentionRepo(t)
	dto := data.LoyaltyEarnedDTO{BatchID: "old-earned", UserID: 17, Entries: []data.LoyaltyEarnEntry{{ViewerID: 7, Points: 10}}}
	require.NoError(t, r.ApplyEarned(t.Context(), dto))
	require.NoError(t, r.DeleteAccount(t.Context(), 17, 100))
	require.NoError(t, r.ApplyEarned(t.Context(), dto))
	dto.BatchID = "late-earned"
	require.NoError(t, r.ApplyEarned(t.Context(), dto))
	_, found, err := r.BalanceGet(t.Context(), 17, 7)
	require.NoError(t, err)
	require.False(t, found)
	err = r.RestoreUser(t.Context(), 17, 200)
	require.NoError(t, err)
	require.NoError(t, r.ApplyEarned(t.Context(), dto))
	_, found, err = r.BalanceGet(t.Context(), 17, 7)
	require.NoError(t, err)
	require.False(t, found, "a previously consumed batch cannot reappear after re-enrollment")
	dto.BatchID = "new-earned"
	require.NoError(t, r.ApplyEarned(t.Context(), dto))
	balance, found, err := r.BalanceGet(t.Context(), 17, 7)
	require.NoError(t, err)
	require.True(t, found)
	require.EqualValues(t, 10, balance.Points)
}

func TestEarnedCancellationLeavesBatchRetryable(t *testing.T) {
	r, raw := sqliteRetentionRepo(t)
	dto := data.LoyaltyEarnedDTO{BatchID: "cancelled-earned", UserID: 17, Entries: []data.LoyaltyEarnEntry{{ViewerID: 7, Points: 10}}}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	require.ErrorIs(t, r.ApplyEarned(ctx, dto), context.Canceled)
	require.Zero(t, raw.EarnedReceipt.Query().CountX(t.Context()))
	require.NoError(t, r.ApplyEarned(t.Context(), dto))
	balance, found, err := r.BalanceGet(t.Context(), 17, 7)
	require.NoError(t, err)
	require.True(t, found)
	require.EqualValues(t, 10, balance.Points)
}

func TestEarnedEntryValidationAndDuplicateViewerOverflow(t *testing.T) {
	r, raw := sqliteRetentionRepo(t)
	dto := data.LoyaltyEarnedDTO{BatchID: "entry-validation", UserID: 17, Entries: []data.LoyaltyEarnEntry{
		{ViewerID: 0, Points: 50},
		{ViewerID: 8, ViewerLogin: "ignored"},
		{ViewerID: 7, Points: 10},
		{ViewerID: 7, Points: 20, WatchSeconds: 3},
	}}
	require.NoError(t, r.ApplyEarned(t.Context(), dto))
	require.Equal(t, 1, raw.Balance.Query().CountX(t.Context()))
	balance, found, err := r.BalanceGet(t.Context(), 17, 7)
	require.NoError(t, err)
	require.True(t, found)
	requireBalanceTotals(t, balance, 30, 3)
	dto.BatchID = "duplicate-overflow"
	dto.Entries = []data.LoyaltyEarnEntry{{ViewerID: 7, WatchSeconds: math.MaxUint64}, {ViewerID: 7, WatchSeconds: 1}}
	require.ErrorIs(t, r.ApplyEarned(t.Context(), dto), loyaltyrepo.ErrInvalidInput)
	require.Equal(t, 1, raw.EarnedReceipt.Query().CountX(t.Context()))
	balance, _, err = r.BalanceGet(t.Context(), 17, 7)
	require.NoError(t, err)
	requireBalanceTotals(t, balance, 30, 3)
}
