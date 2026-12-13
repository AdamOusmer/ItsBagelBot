// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"fmt"
	"testing"

	loyaltyrepo "ItsBagelBot/app/db/loyalty/repository"

	"github.com/stretchr/testify/require"
)

func TestWatchChunkAbortResumesCommittedViewers(t *testing.T) {
	for dialect, open := range map[string]func(*testing.T) (*loyaltyrepo.Loyalty, *loyaltyStore){
		"sqlite": sqliteRetentionRepo,
		"mysql":  mysqlRetentionRepo,
	} {
		t.Run(dialect, func(t *testing.T) {
			for _, chunk := range []int{1, 4, 16, 17} {
				t.Run(fmt.Sprint(chunk), func(t *testing.T) {
					repo, raw := open(t)
					checkWatchChunkRecovery(t, watchBulkFixture{repo, raw}, watchAbort{dialect, chunk})
				})
			}
		})
	}
}

type watchAbort struct {
	dialect string
	chunk   int
}

func checkWatchChunkRecovery(t *testing.T, f watchBulkFixture, abort watchAbort) {
	t.Helper()
	resume := abortWatch(f.raw.Client, abort.chunk)
	a := bulkWatchAward(1, 1000)
	require.ErrorContains(t, f.repo.ApplyWatchAward(t.Context(), a), "chunk abort")
	committed := int64(min(abort.chunk-1, 15) * 64)
	require.Equal(t, watchTotals{committed, committed * 10, committed * 300, 0, committed}, f.totals(t))
	checkWatchIncompleteReplay(t, f, abort)
	resume()
	for range 2 {
		require.NoError(t, f.repo.ApplyWatchAward(t.Context(), a))
		require.Equal(t, watchTotals{1000, 10000, 300000, 1, 1000}, f.totals(t))
	}
	for _, b := range f.raw.Balance.Query().AllX(t.Context()) {
		require.Equal(t, [2]int64{10, 300}, [2]int64{b.Points, int64(b.WatchSeconds)})
	}
}

func checkWatchIncompleteReplay(t *testing.T, f watchBulkFixture, abort watchAbort) {
	t.Helper()
	if abort.chunk == 1 {
		return
	}
	require.Zero(t, f.raw.WatchOperation.Query().OnlyX(t.Context()).Completed)
	changed := bulkWatchAward(1, 1000)
	changed.Entries[0].Points++
	require.ErrorContains(t, f.repo.ApplyWatchAward(t.Context(), changed), "payload mismatch")
}
