// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"slices"
	"time"

	"ItsBagelBot/app/db/commands/ent"
	"ItsBagelBot/app/db/commands/ent/commandmove"
	"ItsBagelBot/app/db/commands/ent/commands"
	"ItsBagelBot/app/db/commands/ent/commandwatermark"
	"ItsBagelBot/app/db/commands/ent/predicate"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/db"
)

func (r *Commands) SetAccountInstanceResolver(resolve func(context.Context, uint64) (int64, error)) {
	r.instanceResolver = resolve
}

func (r *Commands) account(ctx context.Context, userID uint64) (int64, error) {
	if r.instanceResolver == nil {
		return 0, nil
	}
	epoch, err := r.instanceResolver(ctx, userID)
	if err != nil {
		return 0, err
	}
	if epoch <= 0 {
		return 0, ErrCommandConflict
	}
	return epoch, nil
}

func accountMatch(epoch int64) predicate.Commands {
	return commands.Or(commands.AccountCreatedAtEQ(epoch), commands.And(commands.AccountCreatedAtEQ(0), commands.CreatedAtGTE(time.UnixMicro(epoch).UTC())))
}

func (r *Commands) Snapshot(ctx context.Context, userID uint64) (projection.CommandsReply, error) {
	reply, err := r.readSnapshot(ctx, userID)
	if err != nil || r.instanceResolver == nil {
		return reply, err
	}
	if !slices.ContainsFunc(reply.Commands, func(v CommandView) bool { return v.AccountCreatedAt == 0 }) {
		return reply, nil
	}
	epoch, err := r.instanceResolver(ctx, userID)
	if err != nil {
		return projection.CommandsReply{}, err
	}
	if epoch <= 0 {
		return projection.CommandsReply{}, nil
	}
	return db.WithQuery(ctx, func(ctx context.Context) (projection.CommandsReply, error) {
		return withCommandTx(ctx, r.client, userID, func(tx *ent.Tx) (projection.CommandsReply, error) {
			return backfillSnapshot(ctx, tx, userID, epoch)
		})
	})
}

func backfillSnapshot(ctx context.Context, tx *ent.Tx, userID uint64, epoch int64) (projection.CommandsReply, error) {
	mark, err := tx.CommandWatermark.Get(ctx, userID)
	if err != nil {
		return projection.CommandsReply{}, err
	}
	if mark.RetiredThrough >= epoch {
		return projection.CommandsReply{}, ErrCommandConflict
	}
	legacy := commands.And(commands.UserIDEQ(userID), commands.AccountCreatedAtEQ(0), commands.MovingEQ(false), accountMatch(epoch))
	if err := tx.Commands.Update().Where(legacy).SetAccountCreatedAt(epoch).Exec(ctx); err != nil {
		return projection.CommandsReply{}, err
	}
	rows, err := listCommands(ctx, tx.Commands, userID)
	rows = slices.DeleteFunc(rows, func(row CommandView) bool { return row.AccountCreatedAt != epoch })
	return projection.CommandsReply{ChangeID: mark.Position, Commands: rows}, err
}

func (r *Commands) DeleteAllForUser(ctx context.Context, userID uint64, cutoff time.Time) error {
	return r.EraseAccount(ctx, data.UserDeletedDTO{UserID: userID}, cutoff)
}

func (r *Commands) EraseAccount(ctx context.Context, dto data.UserDeletedDTO, cutoff time.Time) error {
	epoch := dto.AccountCreatedAt
	match := commands.And(commands.AccountCreatedAtEQ(0), commands.CreatedAtLTE(cutoff))
	if epoch > 0 {
		match = commands.Or(match, commands.And(commands.AccountCreatedAtGT(0), commands.AccountCreatedAtLTE(epoch)))
	}
	if _, err := r.deleteMatching(ctx, dto.UserID, commands.And(commands.UserIDEQ(dto.UserID), match), epoch); err != nil {
		return err
	}
	return r.invalidations.Publish(invalidate.ScopeCommands, dto.UserID)
}

func retireMoves(ctx context.Context, tx *ent.Tx, dto data.UserDeletedDTO, rows []*ent.Commands) error {
	if dto.AccountCreatedAt <= 0 {
		if slices.ContainsFunc(rows, func(row *ent.Commands) bool { return row.Moving }) {
			return ErrCommandConflict
		}
		return nil
	}
	if err := tx.CommandWatermark.Update().Where(commandwatermark.IDEQ(dto.UserID), commandwatermark.RetiredThroughLT(dto.AccountCreatedAt)).SetRetiredThrough(dto.AccountCreatedAt).Exec(ctx); err != nil {
		return err
	}
	for _, row := range rows {
		if row.Moving {
			_, err := tx.CommandMove.Delete().Where(commandmove.UserIDEQ(dto.UserID), commandmove.CommandIDEQ(row.ID)).Exec(ctx)
			return err
		}
	}
	return nil
}
