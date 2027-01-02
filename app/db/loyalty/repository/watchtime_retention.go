// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"ItsBagelBot/pkg/entutil"
	"context"
	"time"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/watchoperation"
	"ItsBagelBot/app/db/loyalty/ent/watchretention"
	"ItsBagelBot/app/db/loyalty/ent/watchviewer"
	"ItsBagelBot/internal/watchtime"
)

const (
	watchHistoryPruneBatch  = 1000
	watchHistoryPrunePasses = 64
	watchHistoryPruneBudget = 2 * time.Second
)

func (r *Loyalty) readWatchRetention(ctx context.Context, tx *ent.Tx) (int64, error) {
	q := tx.WatchRetention.Query().Where(watchretention.IDEQ(1))
	row, err := entutil.ReadLocked(ctx, q.Clone().ForShare().Only, q.Only)
	if err != nil {
		return 0, err
	}
	return row.FinalizedWindowMs, nil
}

// Cap the barrier below every retained unpaid outbox window or partial awards cannot finish.
func (r *Loyalty) PruneWatchHistory(ctx context.Context, safeCutoffUnixMilli int64) error {
	if safeCutoffUnixMilli <= 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, watchHistoryPruneBudget)
	defer cancel()
	cutoff := min(safeCutoffUnixMilli, time.Now().Add(-watchtime.HistoryRetention).UnixMilli())
	finalized, err := r.advanceWatchRetention(ctx, cutoff)
	if err != nil {
		return err
	}
	return r.pruneRetiredWatchHistory(ctx, finalized)
}

func (r *Loyalty) advanceWatchRetention(ctx context.Context, cutoff int64) (int64, error) {
	if err := r.client.WatchRetention.Update().Where(watchretention.IDEQ(1), watchretention.FinalizedWindowMsLT(cutoff)).SetFinalizedWindowMs(cutoff).Exec(ctx); err != nil {
		return 0, err
	}
	row, err := r.client.WatchRetention.Get(ctx, 1)
	if err != nil {
		return 0, err
	}
	return row.FinalizedWindowMs, nil
}

func (r *Loyalty) pruneRetiredWatchHistory(ctx context.Context, finalized int64) error {
	for pass := 0; pass < watchHistoryPrunePasses && ctx.Err() == nil; pass++ {
		more, err := r.pruneWatchHistoryPass(ctx, finalized)
		if err != nil || !more {
			return err
		}
	}
	return nil
}

func (r *Loyalty) pruneWatchHistoryPass(ctx context.Context, finalized int64) (bool, error) {
	ops := watchoperation.And(watchoperation.CompletedEQ(1), watchoperation.CreatedAtLTE(finalized/1000), watchoperation.WindowStartedAtMsLTE(finalized))
	viewers := watchviewer.And(watchviewer.CreatedAtLTE(finalized/1000), watchviewer.WindowStartedAtMsLTE(finalized))
	a, err := pruneHistory(ctx, r.client.WatchOperation.Query().Where(ops).Order(ent.Asc(watchoperation.FieldWindowStartedAtMs, watchoperation.FieldCreatedAt)).Limit(watchHistoryPruneBatch).IDs, func(ids []string) (int, error) {
		return r.client.WatchOperation.Delete().Where(ops, watchoperation.IDIn(ids...)).Exec(ctx)
	})
	if err != nil {
		return false, err
	}
	b, err := pruneHistory(ctx, r.client.WatchViewer.Query().Where(viewers).Order(ent.Asc(watchviewer.FieldWindowStartedAtMs, watchviewer.FieldCreatedAt)).Limit(watchHistoryPruneBatch).IDs, func(ids []string) (int, error) {
		return r.client.WatchViewer.Delete().Where(viewers, watchviewer.IDIn(ids...)).Exec(ctx)
	})
	return a || b, err
}

func pruneHistory(ctx context.Context, selectIDs func(context.Context) ([]string, error), remove func([]string) (int, error)) (bool, error) {
	ids, err := selectIDs(ctx)
	if err != nil || len(ids) == 0 {
		return false, err
	}
	_, err = remove(ids)
	return len(ids) == watchHistoryPruneBatch, err
}
