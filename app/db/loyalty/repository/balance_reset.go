// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"fmt"
	"time"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/balance"
)

func (r *Loyalty) BalanceReset(ctx context.Context, userID uint64) (int64, error) {
	if userID == 0 {
		return 0, fmt.Errorf("%w: user_id", ErrInvalidInput)
	}
	return withStandingsRow(ctx, r, userID, func(ctx context.Context, tx *ent.Tx, state FreezeState) (int64, error) {
		now := time.Now()
		if state.Active(now) {
			return 0, ErrFrozen
		}
		n, err := tx.Balance.Update().Where(balance.UserIDEQ(userID), balance.PointsNEQ(0)).SetPoints(0).SetUpdatedAt(now).Save(ctx)
		return int64(n), err
	})
}
