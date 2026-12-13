// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"fmt"
	"math"
	"time"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/balance"
	"ItsBagelBot/pkg/entutil"

	"entgo.io/ent/dialect/sql"
)

func sumEarnedPoints(current, incoming int64) int64 {
	if incoming > 0 && current > math.MaxInt64-incoming {
		return math.MaxInt64
	}
	return current + incoming
}

func (w earnedWindow) post(ctx context.Context, tx *ent.Tx, ids []uint64, now time.Time) error {
	// Lock missing rows too, or an absolute balance write can be lost between the read and upsert.
	err := tx.Balance.MapCreateBulk(ids, func(c *ent.BalanceCreate, i int) {
		c.SetUserID(w.user).SetViewerID(ids[i]).SetCreatedAt(now).SetUpdatedAt(now)
	}).OnConflict(sql.ConflictColumns(balance.FieldUserID, balance.FieldViewerID)).Ignore().Exec(ctx)
	if err != nil {
		return err
	}
	rows, err := w.balances(ctx, tx, ids)
	if err != nil {
		return err
	}
	return tx.Balance.MapCreateBulk(rows, func(c *ent.BalanceCreate, i int) {
		row := rows[i]
		sum := w.sums[balKey{w.user, row.ViewerID}]
		c.SetUserID(w.user).SetViewerID(row.ViewerID).SetPoints(sumEarnedPoints(row.Points, sum.points)).
			SetWatchSeconds(row.WatchSeconds + sum.watchSeconds).
			SetViewerLogin(displayUpdate(row.ViewerLogin, sum.login)).SetViewerName(displayUpdate(row.ViewerName, sum.name)).
			SetCreatedAt(now).SetUpdatedAt(now)
	}).OnConflict(sql.ConflictColumns(balance.FieldUserID, balance.FieldViewerID)).
		UpdatePoints().UpdateWatchSeconds().UpdateViewerLogin().UpdateViewerName().UpdateUpdatedAt().Exec(ctx)
}

func (w earnedWindow) balances(ctx context.Context, tx *ent.Tx, ids []uint64) ([]ent.Balance, error) {
	var rows []ent.Balance
	err := tx.Balance.Query().Where(balance.UserIDEQ(w.user), balance.ViewerIDIn(ids...), entutil.ForUpdate).Order(balance.ByViewerID()).
		Select(balance.FieldViewerID, balance.FieldWatchSeconds, balance.FieldPoints, balance.FieldViewerLogin, balance.FieldViewerName).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.WatchSeconds > math.MaxUint64-w.sums[balKey{w.user, row.ViewerID}].watchSeconds {
			return nil, fmt.Errorf("%w: watch balance overflow", ErrInvalidInput)
		}
	}
	return rows, nil
}
