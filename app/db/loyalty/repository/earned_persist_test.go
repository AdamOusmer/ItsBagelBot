// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
package repository_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	require.Error(t, postEarnings(t.Context(), r, 1, dto))
	require.Zero(t, client.Balance.Query().CountX(t.Context()))
	require.Zero(t, client.EarnedReceipt.Query().CountX(t.Context()))
	resume()
	require.NoError(t, postEarnings(t.Context(), r, 1, dto))
	require.NoError(t, raw.Close())
	raw2, err := sql.Open(testdb.Driver, path+"?_fk=1")
	require.NoError(t, err)
	t.Cleanup(func() { raw2.Close() })
	restarted, _ := watchRetentionRepo(t, raw2, "sqlite3")
	require.NoError(t, postEarnings(t.Context(), restarted, 1, dto))
	for viewer, points := range map[uint64]int64{7: 10, 8: 20} {
		balance, found, err := restarted.BalanceGet(t.Context(), 17, viewer)
		require.NoError(t, err)
		require.True(t, found)
		require.Equal(t, points, balance.Points)
	}
	dto.Entries[0].Points++
	require.NoError(t, postEarnings(t.Context(), restarted, 1, dto))
	row, _, err := restarted.BalanceGet(t.Context(), 17, 7)
	require.NoError(t, err)
	require.EqualValues(t, 10, row.Points)
}

func TestEarnedRetiredAccountDoesNotResurrect(t *testing.T) {
	r, _ := sqliteRetentionRepo(t)
	dto := data.LoyaltyEarnedDTO{BatchID: "old-earned", UserID: 17, Entries: []data.LoyaltyEarnEntry{{ViewerID: 7, Points: 10}}}
	require.NoError(t, postEarnings(t.Context(), r, 1, dto))
	require.NoError(t, r.DeleteAccount(t.Context(), 17, 100))
	require.NoError(t, postEarnings(t.Context(), r, 1, dto))
	dto.BatchID = "late-earned"
	require.NoError(t, postEarnings(t.Context(), r, 2, dto))
	_, found, err := r.BalanceGet(t.Context(), 17, 7)
	require.NoError(t, err)
	require.False(t, found)
	err = r.RestoreUser(t.Context(), 17, 200)
	require.NoError(t, err)
	require.NoError(t, postEarnings(t.Context(), r, 2, dto))
	_, found, err = r.BalanceGet(t.Context(), 17, 7)
	require.NoError(t, err)
	require.False(t, found, "a previously consumed batch cannot reappear after re-enrollment")
	dto.BatchID = "new-earned"
	dto.AccountCreatedAt = 200
	require.NoError(t, postEarnings(t.Context(), r, 3, dto))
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
	require.ErrorIs(t, postEarnings(ctx, r, 1, dto), context.Canceled)
	require.Zero(t, raw.EarnedReceipt.Query().CountX(t.Context()))
	require.NoError(t, postEarnings(t.Context(), r, 1, dto))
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
	require.NoError(t, postEarnings(t.Context(), r, 1, dto))
	require.Equal(t, 1, raw.Balance.Query().CountX(t.Context()))
	balance, found, err := r.BalanceGet(t.Context(), 17, 7)
	require.NoError(t, err)
	require.True(t, found)
	requireBalanceTotals(t, balance, 30, 3)
	dto.BatchID = "duplicate-overflow"
	dto.Entries = []data.LoyaltyEarnEntry{{ViewerID: 7, WatchSeconds: math.MaxUint64}, {ViewerID: 7, WatchSeconds: 1}}
	require.NoError(t, postEarnings(t.Context(), r, 2, dto))
	require.EqualValues(t, 2, raw.CounterOffset.GetX(t.Context(), data.EarnedSubject(17)).LastSeq)
	require.Zero(t, raw.EarnedReceipt.Query().CountX(t.Context()))
	balance, _, err = r.BalanceGet(t.Context(), 17, 7)
	require.NoError(t, err)
	requireBalanceTotals(t, balance, 30, 3)
}

func TestOrderedEarningsRollbackAndReplay(t *testing.T) {
	r, client := sqliteRetentionRepo(t)
	ctx := t.Context()
	subject := data.EarnedSubject(17)
	dto := data.LoyaltyEarnedDTO{BatchID: "earnings", UserID: 17, Entries: []data.LoyaltyEarnEntry{{ViewerID: 7, Points: 11, WatchSeconds: 50}}}
	batch := []loyaltyrepo.EarnedDelivery{{Sequence: 10, Event: dto}, {Sequence: 13, Malformed: true}}
	resume := abortBalance(client.Client, 7)
	require.Error(t, r.ApplyEarnings(ctx, subject, batch))
	require.Zero(t, client.CounterOffset.Query().CountX(ctx))
	require.Zero(t, client.Balance.Query().CountX(ctx))
	resume()
	for range 2 {
		require.NoError(t, r.ApplyEarnings(ctx, subject, batch))
	}
	balance, _, err := r.BalanceGet(ctx, 17, 7)
	require.NoError(t, err)
	requireBalanceTotals(t, balance, 11, 50)
	require.Zero(t, client.EarnedReceipt.Query().CountX(ctx))
	require.EqualValues(t, 13, client.CounterOffset.GetX(ctx, subject).LastSeq)
}

func postEarnings(ctx context.Context, r *loyaltyrepo.Loyalty, seq uint64, event data.LoyaltyEarnedDTO) error {
	return r.ApplyEarnings(ctx, data.EarnedSubject(event.UserID), []loyaltyrepo.EarnedDelivery{{Sequence: seq, Event: event, StoredAt: time.Now()}})
}

func TestLegacyEarningsReadOldReceiptsWithoutWritingMore(t *testing.T) {
	r, raw := sqliteRetentionRepo(t)
	ctx := t.Context()
	hash := sha256.Sum256([]byte("old"))
	raw.EarnedReceipt.Create().SetID(hex.EncodeToString(hash[:])).SetPayloadHash(strings.Repeat("0", 64)).SaveX(ctx)
	event := data.LoyaltyEarnedDTO{UserID: 17, Entries: []data.LoyaltyEarnEntry{{ViewerID: 7, Points: 10}}}
	batch := []loyaltyrepo.EarnedDelivery{{Sequence: 1, MessageID: "old", Event: event}, {Sequence: 2, MessageID: "fresh", Event: event}}
	for range 2 {
		require.NoError(t, r.ApplyEarnings(ctx, data.SubjectLoyaltyEarned, batch))
	}
	require.EqualValues(t, 10, raw.Balance.Query().OnlyX(ctx).Points)
	require.Equal(t, 1, raw.EarnedReceipt.Query().CountX(ctx))
	require.EqualValues(t, 2, raw.CounterOffset.GetX(ctx, data.SubjectLoyaltyEarned).LastSeq)
}

func TestEarningsFenceDelayedAndLegacyEventsAfterRecreation(t *testing.T) {
	r, client := sqliteRetentionRepo(t)
	ctx := t.Context()
	require.NoError(t, r.DeleteAccount(ctx, 17, 100))
	require.NoError(t, r.RestoreUser(ctx, 17, 200))
	event := func(instance int64, points int64) data.LoyaltyEarnedDTO {
		return data.LoyaltyEarnedDTO{UserID: 17, AccountCreatedAt: instance, Entries: []data.LoyaltyEarnEntry{{ViewerID: 7, Points: points}}}
	}
	batch := []loyaltyrepo.EarnedDelivery{
		{Sequence: 1, Event: event(100, 1), StoredAt: time.UnixMicro(210)},
		{Sequence: 2, Event: event(0, 2), StoredAt: time.UnixMicro(190)},
		{Sequence: 3, Event: event(200, 4)},
		{Sequence: 4, Event: event(0, 8), StoredAt: time.UnixMicro(210)},
	}
	subject := data.EarnedSubject(17)
	require.NoError(t, r.ApplyEarnings(ctx, subject, batch))
	require.EqualValues(t, 12, client.Balance.Query().OnlyX(ctx).Points)
	require.EqualValues(t, 4, client.CounterOffset.GetX(ctx, subject).LastSeq)
	batch = []loyaltyrepo.EarnedDelivery{{Sequence: 5, Event: event(300, 16)}, {Sequence: 6, Event: event(200, 32)}}
	require.NoError(t, r.ApplyEarnings(ctx, subject, batch))
	require.NoError(t, r.RestoreUser(ctx, 17, 300))
	require.EqualValues(t, 16, client.Balance.Query().OnlyX(ctx).Points)
}
