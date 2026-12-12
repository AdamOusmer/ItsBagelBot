// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/freezebalance"
	"ItsBagelBot/app/db/loyalty/ent/snapshot"
	"ItsBagelBot/pkg/db"

	"entgo.io/ent/dialect/sql"
)

func (r *Loyalty) publicRows(key snapshotKey) *ent.FreezeBalanceQuery {
	return r.client.FreezeBalance.Query().Where(key.balances(), func(s *sql.Selector) {
		t := sql.Table(snapshot.Table)
		s.Where(sql.Exists(sql.Select(t.C(snapshot.FieldID)).From(t).Where(sql.And(
			sql.EQ(t.C(snapshot.FieldID), key.userID), sql.EQ(t.C(snapshot.FieldSnapshotID), string(key.id)),
			sql.IsNull(t.C(snapshot.FieldOwner)), sql.EQ(t.C(snapshot.FieldPruning), 0)))))
	})
}

func (r *Loyalty) FrozenTopPage(ctx context.Context, userID uint64, id SnapshotID, q TopQuery) (TopPage, error) {
	key := snapshotKey{userID, id}
	return db.WithRead(ctx, func(ctx context.Context) (TopPage, error) {
		if q.searchesViewer() {
			return r.frozenViewerPage(ctx, key, q)
		}
		return r.frozenRankedPage(ctx, key, q)
	})
}

func (r *Loyalty) frozenRankedPage(ctx context.Context, key snapshotKey, q TopQuery) (TopPage, error) {
	var page TopPage
	offset := clampOffset(q.Offset)
	if err := r.countFrozenPage(ctx, key, offset, &page); err != nil {
		return TopPage{}, err
	}
	rows, err := r.publicRows(key).Order(freezebalance.ByPoints(sql.OrderDesc()), freezebalance.ByViewerID()).Limit(clampLimit(q.Limit)).Offset(offset).All(ctx)
	if err != nil {
		return TopPage{}, err
	}
	for _, row := range rows {
		page.Rows = append(page.Rows, RankedBalance{Balance: frozenBalance(row)})
	}
	positionRanks(offset, page.Rows)
	return page, nil
}

func (r *Loyalty) countFrozenPage(ctx context.Context, key snapshotKey, offset int, page *TopPage) error {
	if offset == 0 {
		return nil
	}
	count, err := r.publicRows(key).Unique(false).Count(ctx)
	page.Total = int64(count)
	return err
}

func (r *Loyalty) frozenViewerPage(ctx context.Context, key snapshotKey, q TopQuery) (TopPage, error) {
	row, err := r.lookupFrozen(ctx, key, q)
	if ent.IsNotFound(err) {
		return TopPage{}, nil
	}
	if err != nil {
		return TopPage{}, err
	}
	rank, err := r.boardRank(ctx, key, row)
	return TopPage{Rows: []RankedBalance{{Balance: row, Rank: rank}}, Total: 1}, err
}

func (r *Loyalty) lookupFrozen(ctx context.Context, key snapshotKey, q TopQuery) (*ent.Balance, error) {
	query := r.publicRows(key)
	if q.ViewerID != 0 {
		query.Where(freezebalance.ViewerIDEQ(q.ViewerID))
	} else {
		query.Where(freezebalance.LoginEQ(q.ViewerLogin)).Order(freezebalance.ByViewerID())
	}
	row, err := query.First(ctx)
	if err != nil {
		return nil, err
	}
	return frozenBalance(row), nil
}

func frozenBalance(row *ent.FreezeBalance) *ent.Balance {
	return &ent.Balance{UserID: row.ID, ViewerID: row.ViewerID, Points: row.Points, WatchSeconds: row.WatchSeconds, ViewerLogin: row.Login, ViewerName: row.ViewerName}
}

func (r *Loyalty) FreezeEpoch(ctx context.Context, userID uint64, id SnapshotID) (FreezeState, error) {
	return db.WithRead(ctx, func(ctx context.Context) (FreezeState, error) {
		key := snapshotKey{userID, id}
		row, err := r.client.Snapshot.Query().Where(key.match(), snapshot.PruningEQ(0), snapshot.OwnerIsNil()).Only(ctx)
		if ent.IsNotFound(err) {
			return FreezeState{}, ErrStaleFreezePin
		}
		if err != nil {
			return FreezeState{}, err
		}
		return standingsState(row.SnapshotID, row.AsOfMs, row.ExpiresAtMs), nil
	})
}
