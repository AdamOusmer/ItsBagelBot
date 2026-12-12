// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"math"
	"strings"
	"testing"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/balance"
	"ItsBagelBot/app/db/loyalty/ent/watchoperation"
	loyaltyrepo "ItsBagelBot/app/db/loyalty/repository"
	"ItsBagelBot/internal/domain/event/data"

	"github.com/stretchr/testify/require"
)

type watchBulkFixture struct {
	repo *loyaltyrepo.Loyalty
	raw  *loyaltyStore
}

func TestWatchBulkPosting(t *testing.T) {
	for name, open := range map[string]func(*testing.T) (*loyaltyrepo.Loyalty, *loyaltyStore){
		"sqlite": sqliteRetentionRepo,
		"mysql":  mysqlRetentionRepo,
	} {
		t.Run(name, func(t *testing.T) {
			for scenario, check := range map[string]func(*testing.T, watchBulkFixture){
				"replay and overlap": checkWatchBulkOverlap,
				"1000 viewers":       checkWatchBulkThousand,
				"overflow":           checkWatchBulkOverflow,
			} {
				t.Run(scenario, func(t *testing.T) {
					repo, raw := open(t)
					check(t, watchBulkFixture{repo: repo, raw: raw})
				})
			}
		})
	}
}

func bulkWatchAward(first, last uint64) data.WatchAwardDTO {
	award := watchAward(17, first, 100)
	award.Entries = nil
	for id := last; id >= first; id-- {
		entry := watchAward(17, id, 100).Entries[0]
		award.Entries = append(award.Entries, entry)
	}
	return award
}

type watchTotals struct {
	viewers, points, seconds int64
	operations, receipts     int64
}

func (f watchBulkFixture) totals(t *testing.T) watchTotals {
	t.Helper()
	var totals watchTotals
	for _, row := range f.raw.Balance.Query().AllX(t.Context()) {
		totals.viewers++
		totals.points += row.Points
		totals.seconds += int64(row.WatchSeconds)
	}
	totals.operations = int64(f.raw.WatchOperation.Query().Where(watchoperation.CompletedEQ(1)).CountX(t.Context()))
	totals.receipts = int64(f.raw.WatchViewer.Query().CountX(t.Context()))
	return totals
}

func checkWatchBulkOverlap(t *testing.T, f watchBulkFixture) {
	a := bulkWatchAward(1, 750)
	require.NoError(t, f.repo.ApplyWatchAward(t.Context(), a))
	require.NoError(t, f.repo.ApplyWatchAward(t.Context(), a))
	require.Equal(t, watchTotals{750, 7500, 225000, 1, 750}, f.totals(t))

	b := bulkWatchAward(501, 1000)
	b.Chunk = 1
	require.NoError(t, f.repo.ApplyWatchAward(t.Context(), b))
	require.NoError(t, f.repo.ApplyWatchAward(t.Context(), b))
	require.Equal(t, watchTotals{1000, 10000, 300000, 2, 1000}, f.totals(t))

	a.WindowID = "next"
	require.NoError(t, f.repo.ApplyWatchAward(t.Context(), a))
	require.Equal(t, watchTotals{1000, 17500, 525000, 3, 1750}, f.totals(t))
	b.Entries[0].Points++
	require.ErrorContains(t, f.repo.ApplyWatchAward(t.Context(), b), "payload mismatch")
}

func checkWatchBulkThousand(t *testing.T, f watchBulkFixture) {
	a := bulkWatchAward(1, 1000)
	for i := range a.Entries {
		a.Entries[i].ViewerLogin = strings.Repeat("'", 64)
		a.Entries[i].ViewerName = strings.Repeat("\\", 64)
	}
	require.NoError(t, f.repo.ApplyWatchAward(t.Context(), a))
	require.NoError(t, f.repo.ApplyWatchAward(t.Context(), a))
	require.Equal(t, watchTotals{1000, 10000, 300000, 1, 1000}, f.totals(t))

	a.WindowID = "duplicates"
	a.Entries[999] = a.Entries[0]
	a.Entries[999].Points = 99
	require.NoError(t, f.repo.ApplyWatchAward(t.Context(), a))
	require.Equal(t, watchTotals{1000, 19990, 599700, 2, 1999}, f.totals(t))
	row, found, err := f.repo.BalanceGet(t.Context(), a.UserID, 1000)
	require.NoError(t, err)
	require.True(t, found)
	require.EqualValues(t, 20, row.Points)
}

func checkWatchBulkOverflow(t *testing.T, f watchBulkFixture) {
	a := bulkWatchAward(1, 1000)
	require.NoError(t, f.repo.ApplyWatchAward(t.Context(), watchAward(17, 1000, 100)))
	row := f.raw.Balance.Query().Where(balance.ViewerIDEQ(1000)).OnlyX(t.Context())
	require.NoError(t, f.raw.Balance.UpdateOneID(row.ID).SetPoints(math.MaxInt64-5).SetWatchSeconds(1).Exec(t.Context()))
	setFullWatchSeconds(t, f.raw)
	a.WindowID = "overflow"
	require.ErrorIs(t, f.repo.ApplyWatchAward(t.Context(), a), loyaltyrepo.ErrInvalidInput)
	counts := []int{f.raw.Balance.Query().CountX(t.Context()), f.raw.WatchViewer.Query().CountX(t.Context()), f.raw.WatchOperation.Query().CountX(t.Context())}
	require.Equal(t, []int{1, 1, 1}, counts)
	require.NoError(t, f.raw.Balance.UpdateOneID(row.ID).SetWatchSeconds(0).Exec(t.Context()))

	require.NoError(t, f.repo.ApplyWatchAward(t.Context(), a))
	row, found, err := f.repo.BalanceGet(t.Context(), a.UserID, 1000)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, struct {
		points  int64
		seconds uint64
	}{math.MaxInt64, 300}, struct {
		points  int64
		seconds uint64
	}{row.Points, row.WatchSeconds})
	setFullWatchSeconds(t, f.raw)
	a.Chunk++
	require.NoError(t, f.repo.ApplyWatchAward(t.Context(), a))
}

func setFullWatchSeconds(t *testing.T, store *loyaltyStore) {
	t.Helper()
	err := store.Balance.Create().SetUserID(17).SetViewerID(1000).OnConflictColumns(balance.FieldUserID, balance.FieldViewerID).Update(func(u *ent.BalanceUpsert) {
		u.Set(balance.FieldWatchSeconds, []byte("18446744073709551615"))
	}).Exec(t.Context())
	require.NoError(t, err)
}
