// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"database/sql"

	"ItsBagelBot/app/db/commands/ent"
	"ItsBagelBot/app/db/commands/ent/commands"
	"ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/db"
)

func lockWatermark(ctx context.Context, tx *ent.Tx, userID uint64) error {
	return tx.CommandWatermark.Create().SetID(userID).SetPosition(0).OnConflict().Ignore().Exec(ctx)
}

func withCommandTx[T any](ctx context.Context, client *ent.Client, userID uint64, apply func(*ent.Tx) (T, error)) (T, error) {
	return db.RetryWithTxResult(ctx, client, func(tx *ent.Tx) (T, error) {
		if err := lockWatermark(ctx, tx, userID); err != nil {
			var zero T
			return zero, err
		}
		return apply(tx)
	})
}

func (r *Commands) readSnapshot(ctx context.Context, userID uint64) (projection.CommandsReply, error) {
	return db.WithQuery(ctx, func(ctx context.Context) (projection.CommandsReply, error) {
		starter := db.TxWithOptions[*ent.Tx]{
			Begin:   r.client.BeginTx,
			Options: &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true},
		}
		return db.WithTxResult(ctx, starter, func(tx *ent.Tx) (projection.CommandsReply, error) {
			var reply projection.CommandsReply
			mark, err := tx.CommandWatermark.Get(ctx, userID)
			if err != nil && !ent.IsNotFound(err) {
				return reply, err
			}
			if mark != nil {
				reply.ChangeID = mark.Position
			}
			reply.Commands, err = listCommands(ctx, tx.Commands, userID)
			return reply, err
		})
	})
}

func listCommands(ctx context.Context, client *ent.CommandsClient, userID uint64) ([]CommandView, error) {
	rows, err := client.Query().Where(commands.UserIDEQ(userID), commands.MovingEQ(false)).All(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]CommandView, len(rows))
	for i, row := range rows {
		views[i] = commandView(row)
	}
	return views, nil
}
