// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"slices"
	"time"

	"ItsBagelBot/app/db/loyalty/ent/balancecredit"
	"ItsBagelBot/app/db/loyalty/ent/predicate"

	"go.uber.org/zap"
)

const balanceCreditRetention = 25 * time.Hour

func (r *Loyalty) PruneBalanceCredits(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, watchHistoryPruneBudget)
	defer cancel()
	expired := balancecredit.CreatedAtLT(time.Now().Add(-balanceCreditRetention).UnixMilli())
	for range watchHistoryPrunePasses {
		more, err := r.pruneCreditChunk(ctx, expired)
		if err != nil || !more {
			return err
		}
	}
	return nil
}

func (r *Loyalty) pruneCreditChunk(ctx context.Context, expired predicate.BalanceCredit) (bool, error) {
	rows, err := r.client.BalanceCredit.Query().Where(expired).Order(balancecredit.ByCreatedAt()).Limit(watchHistoryPruneBatch).Select(balancecredit.FieldID, balancecredit.FieldKeyHash).All(ctx)
	if err != nil || len(rows) == 0 {
		return false, err
	}
	keys := make([]predicate.BalanceCredit, len(rows))
	for i, row := range rows {
		keys[i] = balancecredit.And(balancecredit.IDEQ(row.ID), balancecredit.KeyHashEQ(row.KeyHash))
	}
	for chunk := range slices.Chunk(keys, upsertChunk) {
		if _, err := r.client.BalanceCredit.Delete().Where(expired, balancecredit.Or(chunk...)).Exec(ctx); err != nil {
			return false, err
		}
	}
	return len(rows) == watchHistoryPruneBatch, nil
}

func (r *Loyalty) maintainReceipts(ctx context.Context) {
	r.reportReceiptPruning(r.PruneBalanceCredits(ctx), "balance credit")
	r.reportReceiptPruning(r.PruneFreezeSnapshots(ctx), "freeze snapshot")
}

func (r *Loyalty) reportReceiptPruning(err error, kind receiptKind) {
	if err == nil || r.log == nil {
		return
	}
	r.log.Warn("loyalty: receipt pruning failed", zap.String("kind", string(kind)), zap.Error(err))
}

type receiptKind string
