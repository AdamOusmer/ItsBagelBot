// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"errors"
	"time"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/freeze"
	"ItsBagelBot/app/db/loyalty/ent/snapshot"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	"ItsBagelBot/pkg/db"
)

type SnapshotID string

type FreezeRequest struct {
	UserID  uint64
	Minutes int
}

type FreezeState struct {
	SnapshotID SnapshotID
	AsOf       time.Time
	ExpiresAt  time.Time
}

func (s FreezeState) Active(now time.Time) bool {
	return s.SnapshotID != "" && now.Before(s.ExpiresAt)
}

var (
	ErrFrozen                  = errors.New(loyaltyrpc.RefusalFrozen)
	ErrStaleFreezePin          = errors.New(loyaltyrpc.RefusalStalePin)
	ErrSnapshotGone            = errors.New(string(loyaltyrpc.RefusalSnapshotGone))
	ErrStandingsAccountRetired = errors.New("loyalty account retired")
)

func (r *Loyalty) Freeze(ctx context.Context, req FreezeRequest) (FreezeState, error) {
	if !req.valid() {
		return FreezeState{}, ErrInvalidInput
	}
	return withStandingsRow(ctx, r, req.UserID, func(ctx context.Context, tx *ent.Tx, prior FreezeState) (FreezeState, error) {
		if err := closePublicSnapshot(ctx, tx, snapshotKey{req.UserID, prior.SnapshotID}); err != nil {
			return FreezeState{}, err
		}
		now := time.Now().Truncate(time.Millisecond)
		state, err := copyStandings(ctx, tx, snapshotCopy{userID: req.UserID, asOf: now, expiresAt: now.Add(time.Duration(req.Minutes) * time.Minute)})
		if err != nil {
			return FreezeState{}, err
		}
		err = tx.Freeze.UpdateOneID(req.UserID).SetSnapshotID(string(state.SnapshotID)).SetAsOfMs(state.AsOf.UnixMilli()).SetExpiresAtMs(state.ExpiresAt.UnixMilli()).Exec(ctx)
		return state, err
	})
}

func (req FreezeRequest) valid() bool {
	return req.UserID != 0 && loyaltyrpc.ValidFreezeMinutes(req.Minutes)
}

func (r *Loyalty) ReleaseFreeze(ctx context.Context, userID uint64) (bool, error) {
	if userID == 0 {
		return false, ErrInvalidInput
	}
	return withStandingsRow(ctx, r, userID, func(ctx context.Context, tx *ent.Tx, state FreezeState) (bool, error) {
		if !state.Active(time.Now()) {
			return false, nil
		}
		if err := closePublicSnapshot(ctx, tx, snapshotKey{userID, state.SnapshotID}); err != nil {
			return false, err
		}
		err := tx.Freeze.UpdateOneID(userID).SetSnapshotID("").SetAsOfMs(0).SetExpiresAtMs(0).Exec(ctx)
		return err == nil, err
	})
}

func closePublicSnapshot(ctx context.Context, tx *ent.Tx, key snapshotKey) error {
	now := time.Now().UnixMilli()
	return tx.Snapshot.Update().Where(key.match(), snapshot.ExpiresAtMsGT(now)).SetExpiresAtMs(now).Exec(ctx)
}

func (r *Loyalty) FreezeStatus(ctx context.Context, userID uint64) (FreezeState, error) {
	return db.WithRead(ctx, func(ctx context.Context) (FreezeState, error) {
		return freezeStatus(r.client.Freeze.Get(ctx, userID))
	})
}

func freezeStatus(row *ent.Freeze, err error) (FreezeState, error) {
	if ent.IsNotFound(err) {
		return FreezeState{}, nil
	}
	if err != nil || row.SnapshotID == "" {
		return FreezeState{}, err
	}
	return standingsState(row.SnapshotID, row.AsOfMs, row.ExpiresAtMs), nil
}

func standingsState(id string, start, end int64) FreezeState {
	return FreezeState{SnapshotID: SnapshotID(id), AsOf: time.UnixMilli(start), ExpiresAt: time.UnixMilli(end)}
}

type standingsMutation[T any] func(context.Context, *ent.Tx, FreezeState) (T, error)

func withStandingsRow[T any](ctx context.Context, r *Loyalty, userID uint64, fn standingsMutation[T]) (T, error) {
	return db.WithQuery(ctx, func(ctx context.Context) (T, error) {
		var result T
		err := retryTx(ctx, func(ctx context.Context) error {
			var err error
			result, err = mutateStandingsRow(ctx, r, userID, fn)
			return err
		})
		return result, err
	})
}

func mutateStandingsRow[T any](ctx context.Context, r *Loyalty, userID uint64, fn standingsMutation[T]) (T, error) {
	var zero T
	tx, err := r.client.BeginTx(ctx, db.ReadCommittedTx(r.dialect))
	if err != nil {
		return zero, err
	}
	defer tx.Rollback()
	state, err := r.lockFreezeRow(ctx, tx, userID)
	if err != nil {
		return zero, err
	}
	result, err := fn(ctx, tx, state)
	if err != nil {
		return zero, err
	}
	return result, tx.Commit()
}

func (r *Loyalty) lockFreezeRow(ctx context.Context, tx *ent.Tx, userID uint64) (FreezeState, error) {
	if err := createFreezeRow(ctx, tx, userID); err != nil {
		return FreezeState{}, err
	}
	q := tx.Freeze.Query().Where(freeze.IDEQ(userID))
	return freezeStatus(readLocked(ctx, q.Clone().ForUpdate().Only, q.Only))
}

func createFreezeRow(ctx context.Context, tx *ent.Tx, userID uint64) error {
	return tx.Freeze.Create().SetID(userID).OnConflictColumns(freeze.FieldID).Ignore().Exec(ctx)
}
