// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"database/sql"
	"errors"
	"maps"
	"slices"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/accountfence"
	"ItsBagelBot/pkg/db"

	entsql "entgo.io/ent/dialect/sql"
)

func readLocked[T any](ctx context.Context, locked, plain func(context.Context) (T, error)) (T, error) {
	rows, err := locked(ctx)
	if db.RowLocksUnsupported(err) {
		return plain(ctx)
	}
	return rows, err
}

func skippedConflict(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	return err
}

func lockCounterFences(ctx context.Context, tx *ent.Tx, ids []uint64) (map[uint64]bool, error) {
	retired := make(map[uint64]bool, len(ids))
	for chunk := range slices.Chunk(ids, upsertChunk) {
		fences, err := lockCounterFenceChunk(ctx, tx, chunk)
		if err != nil {
			return nil, err
		}
		maps.Copy(retired, fences)
	}
	return retired, nil
}

func lockCounterFenceChunk(ctx context.Context, tx *ent.Tx, ids []uint64) (map[uint64]bool, error) {
	fences, err := readCounterFences(ctx, tx, ids)
	if err != nil {
		return nil, err
	}
	missing := slices.DeleteFunc(slices.Clone(ids), func(id uint64) bool { _, found := fences[id]; return found })
	if len(missing) == 0 {
		return fences, nil
	}
	if err := createCounterFences(ctx, tx, missing); err != nil {
		return nil, err
	}
	created, err := readCounterFences(ctx, tx, missing)
	maps.Copy(fences, created)
	return fences, err
}

func readCounterFences(ctx context.Context, tx *ent.Tx, ids []uint64) (map[uint64]bool, error) {
	query := tx.AccountFence.Query().Where(accountfence.IDIn(ids...)).Order(ent.Asc(accountfence.FieldID))
	rows, err := readLocked(ctx, query.Clone().ForShare().All, query.All)
	if err != nil {
		return nil, err
	}
	fences := make(map[uint64]bool, len(rows))
	for _, row := range rows {
		fences[row.ID] = row.Deleted != 0
	}
	return fences, nil
}

func createCounterFences(ctx context.Context, tx *ent.Tx, ids []uint64) error {
	err := tx.AccountFence.MapCreateBulk(ids, func(create *ent.AccountFenceCreate, i int) {
		create.SetID(ids[i]).SetAccountCreatedAt(0)
	}).OnConflict(entsql.DoNothing()).Exec(ctx)
	return skippedConflict(err)
}
