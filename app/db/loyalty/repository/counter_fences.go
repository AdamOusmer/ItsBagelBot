// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"slices"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/accountfence"
	"ItsBagelBot/pkg/entutil"

	entsql "entgo.io/ent/dialect/sql"
)

func lockCounterFences(ctx context.Context, tx *ent.Tx, ids []uint64) (map[uint64]loyaltyAccountState, error) {
	states := make(map[uint64]loyaltyAccountState, len(ids))
	for chunk := range slices.Chunk(ids, upsertChunk) {
		if err := lockCounterFenceChunk(ctx, tx, chunk, states); err != nil {
			return nil, err
		}
	}
	return states, nil
}

func lockCounterFenceChunk(ctx context.Context, tx *ent.Tx, ids []uint64, states map[uint64]loyaltyAccountState) error {
	if err := readCounterFences(ctx, tx, ids, states); err != nil {
		return err
	}
	var missing []uint64
	for _, id := range ids {
		if _, found := states[id]; !found {
			missing = append(missing, id)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	if err := createCounterFences(ctx, tx, missing); err != nil {
		return err
	}
	return readCounterFences(ctx, tx, missing, states)
}

func readCounterFences(ctx context.Context, tx *ent.Tx, ids []uint64, states map[uint64]loyaltyAccountState) error {
	query := tx.AccountFence.Query().Where(accountfence.IDIn(ids...)).Order(ent.Asc(accountfence.FieldID))
	rows, err := entutil.ReadLocked(ctx, query.Clone().ForShare().All, query.All)
	if err != nil {
		return err
	}
	for _, row := range rows {
		states[row.ID] = loyaltyAccountState{instance: row.AccountCreatedAt, deleted: row.Deleted != 0}
	}
	return nil
}

func createCounterFences(ctx context.Context, tx *ent.Tx, ids []uint64) error {
	err := tx.AccountFence.MapCreateBulk(ids, func(create *ent.AccountFenceCreate, i int) {
		create.SetID(ids[i]).SetAccountCreatedAt(0)
	}).OnConflict(entsql.DoNothing()).Exec(ctx)
	return entutil.IgnoreSkippedInsert(err)
}
