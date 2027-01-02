// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"ItsBagelBot/pkg/entutil"
	"context"
	"time"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/balance"
	"ItsBagelBot/app/db/loyalty/ent/freezebalance"
	"ItsBagelBot/app/db/loyalty/ent/predicate"
	"ItsBagelBot/app/db/loyalty/ent/snapshot"
	"ItsBagelBot/pkg/db"

	"github.com/nats-io/nuid"
)

type SnapshotOwner string

type SnapshotRequest struct {
	UserID    uint64
	Owner     SnapshotOwner
	ExpiresAt time.Time
}

type snapshotKey struct {
	userID uint64
	id     SnapshotID
}

type snapshotCopy struct {
	userID          uint64
	owner           SnapshotOwner
	asOf, expiresAt time.Time
}

func (r *Loyalty) CreateSnapshot(ctx context.Context, req SnapshotRequest) (FreezeState, error) {
	if req.UserID == 0 || !req.validOwner() {
		return FreezeState{}, ErrInvalidInput
	}
	return withStandingsRow(ctx, r, req.UserID, func(ctx context.Context, tx *ent.Tx, _ FreezeState) (FreezeState, error) {
		return req.create(ctx, tx)
	})
}

func (req SnapshotRequest) validOwner() bool {
	return len(req.Owner) > 0 && len(req.Owner) <= 255
}

func (req SnapshotRequest) create(ctx context.Context, tx *ent.Tx) (FreezeState, error) {
	row, err := tx.Snapshot.Query().Where(snapshot.IDEQ(req.UserID), snapshot.OwnerEQ([]byte(req.Owner))).Only(ctx)
	now := time.Now().Truncate(time.Millisecond)
	if err == nil {
		return activeSnapshot(row, now)
	}
	if !ent.IsNotFound(err) {
		return FreezeState{}, err
	}
	end := req.ExpiresAt.Truncate(time.Millisecond)
	if !end.After(now) {
		return FreezeState{}, ErrInvalidInput
	}
	return copyStandings(ctx, tx, snapshotCopy{userID: req.UserID, owner: req.Owner, asOf: now, expiresAt: end})
}

func activeSnapshot(row *ent.Snapshot, now time.Time) (FreezeState, error) {
	state := standingsState(row.SnapshotID, row.AsOfMs, row.ExpiresAtMs)
	if !state.Active(now) {
		return FreezeState{}, ErrSnapshotGone
	}
	return state, nil
}

func copyStandings(ctx context.Context, tx *ent.Tx, c snapshotCopy) (FreezeState, error) {
	account, err := tx.AccountFence.Get(ctx, c.userID)
	if err != nil && !ent.IsNotFound(err) {
		return FreezeState{}, err
	}
	if account != nil && account.Deleted != 0 {
		return FreezeState{}, ErrStandingsAccountRetired
	}
	state := FreezeState{SnapshotID: SnapshotID(nuid.Next()), AsOf: c.asOf, ExpiresAt: c.expiresAt}
	create := tx.Snapshot.Create().SetID(c.userID).SetSnapshotID(string(state.SnapshotID)).SetAsOfMs(c.asOf.UnixMilli()).SetExpiresAtMs(c.expiresAt.UnixMilli())
	if c.owner != "" {
		create.SetOwner([]byte(c.owner))
	}
	if err := create.Exec(ctx); err != nil {
		return FreezeState{}, err
	}
	return state, snapshotKey{c.userID, state.SnapshotID}.copyBalances(ctx, tx)
}

func (k snapshotKey) copyBalances(ctx context.Context, tx *ent.Tx) error {
	var after uint64
	for {
		var rows []ent.Balance
		err := tx.Balance.Query().Where(balance.UserIDEQ(k.userID), balance.ViewerIDGT(after)).Order(balance.ByViewerID()).Limit(upsertChunk).
			Select(balance.FieldViewerID, balance.FieldPoints, balance.FieldWatchSeconds, balance.FieldViewerLogin, balance.FieldViewerName).Scan(ctx, &rows)
		if err != nil || len(rows) == 0 {
			return err
		}
		err = tx.FreezeBalance.MapCreateBulk(rows, func(c *ent.FreezeBalanceCreate, i int) {
			row := rows[i]
			c.SetID(k.userID).SetSnapshotID(string(k.id)).SetViewerID(row.ViewerID).SetPoints(row.Points).SetWatchSeconds(row.WatchSeconds).SetLogin(row.ViewerLogin).SetViewerName(row.ViewerName)
		}).Exec(ctx)
		if err != nil {
			return err
		}
		after = rows[len(rows)-1].ViewerID
	}
}

func (k snapshotKey) match() predicate.Snapshot {
	return snapshot.And(snapshot.IDEQ(k.userID), snapshot.SnapshotIDEQ(string(k.id)))
}

func (k snapshotKey) balances() predicate.FreezeBalance {
	return freezebalance.And(freezebalance.IDEQ(k.userID), freezebalance.SnapshotIDEQ(string(k.id)))
}

func (r *Loyalty) DropSnapshot(ctx context.Context, userID uint64, id SnapshotID) (bool, error) {
	if userID == 0 || id == "" {
		return false, ErrInvalidInput
	}
	return db.WithQuery(ctx, func(ctx context.Context) (bool, error) {
		key := snapshotKey{userID, id}
		now := time.Now().UnixMilli()
		n, err := r.client.Snapshot.Update().Where(key.match(), snapshot.OwnerNotNil(), snapshot.ExpiresAtMsGT(now)).SetExpiresAtMs(now).Save(ctx)
		return n != 0, err
	})
}

func privateRead[T any](ctx context.Context, client *ent.Client, key snapshotKey, read func(*ent.FreezeBalanceQuery) (T, error)) (T, error) {
	return db.WithTxResult(ctx, client, func(tx *ent.Tx) (T, error) {
		var zero T
		q := tx.Snapshot.Query().Where(key.match(), snapshot.OwnerNotNil(), snapshot.ExpiresAtMsGT(time.Now().UnixMilli()))
		_, err := entutil.ReadLocked(ctx, q.Clone().ForShare().Only, q.Only)
		if ent.IsNotFound(err) {
			return zero, ErrSnapshotGone
		}
		if err != nil {
			return zero, err
		}
		return read(tx.FreezeBalance.Query().Where(key.balances()))
	})
}

func (r *Loyalty) SnapshotBalance(ctx context.Context, userID, viewerID uint64, id SnapshotID) (*ent.Balance, bool, error) {
	row, err := db.WithRead(ctx, func(ctx context.Context) (*ent.FreezeBalance, error) {
		return privateRead(ctx, r.client, snapshotKey{userID, id}, func(q *ent.FreezeBalanceQuery) (*ent.FreezeBalance, error) {
			return q.Where(freezebalance.ViewerIDEQ(viewerID)).Only(ctx)
		})
	})
	if ent.IsNotFound(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return frozenBalance(row), true, nil
}
