// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/balance"
	"ItsBagelBot/pkg/db"

	"entgo.io/ent/dialect/sql"
)

type BalanceMinimums struct {
	Points, WatchSeconds int64
}

func (r *Loyalty) BalanceCountAtLeast(ctx context.Context, channel uint64, id SnapshotID, mins BalanceMinimums) (int64, error) {
	if mins.Points < 0 || mins.WatchSeconds < 0 {
		return 0, ErrInvalidInput
	}
	return db.WithRead(ctx, func(ctx context.Context) (int64, error) {
		if id == "" {
			n, err := r.client.Balance.Query().Where(balance.UserIDEQ(channel), mins.filter).Count(ctx)
			return int64(n), err
		}
		return privateRead(ctx, r.client, snapshotKey{channel, id}, func(q *ent.FreezeBalanceQuery) (int64, error) {
			n, err := q.Where(mins.filter).Unique(false).Count(ctx)
			return int64(n), err
		})
	})
}

func (mins BalanceMinimums) filter(s *sql.Selector) {
	if mins.Points > 0 {
		s.Where(sql.GTE(s.C(balance.FieldPoints), mins.Points))
	}
	if mins.WatchSeconds > 0 {
		s.Where(sql.GTE(s.C(balance.FieldWatchSeconds), mins.WatchSeconds))
	}
}
