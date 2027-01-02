// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"

	"ItsBagelBot/app/db/commands/ent"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/db"
	"ItsBagelBot/pkg/tmpl"
)

func (r *Commands) SetActive(ctx context.Context, userID uint64, target CommandTarget, active bool) (*CommandView, error) {
	if err := r.prepareTarget(ctx, userID, &target); err != nil {
		return nil, err
	}
	unlock, err := r.editOrder.acquire(ctx, userID, true)
	if err != nil {
		return nil, err
	}
	defer unlock()
	row, err := r.setActiveRow(ctx, userID, target, active)
	if err != nil {
		return nil, err
	}
	if row == nil && target.guarded() {
		return nil, ErrCommandConflict
	}
	if row == nil {
		return nil, nil
	}
	view := commandView(row)
	r.Invalidate(userID)
	r.dispatchChanges(ctx)
	return &view, nil
}

func (r *Commands) setActiveRow(ctx context.Context, userID uint64, target CommandTarget, active bool) (*ent.Commands, error) {
	return db.WithQuery(ctx, func(ctx context.Context) (*ent.Commands, error) {
		return withCommandTx(ctx, r.client, userID, func(tx *ent.Tx) (*ent.Commands, error) {
			match := target.match(userID)
			n, err := tx.Commands.Update().Where(match, accountMatch(target.accountCreatedAt)).SetAccountCreatedAt(target.accountCreatedAt).SetIsActive(active).AddRevision(1).Save(ctx)
			if err != nil {
				return nil, err
			}
			if n == 0 {
				return nil, nil
			}
			row, err := tx.Commands.Query().Where(CommandTarget{Name: target.Name}.match(userID)).Only(ctx)
			if err != nil {
				return nil, err
			}
			return row, queueChange(ctx, tx, commandState(row))
		})
	})
}

func (r *Commands) prepareTarget(ctx context.Context, userID uint64, target *CommandTarget) error {
	target.Name = tmpl.NormalizeName(target.Name)
	if err := validate.UserID(userID); err != nil {
		return err
	}
	if err := validate.CommandName(target.Name); err != nil {
		return err
	}
	epoch, err := r.account(ctx, userID)
	if err != nil {
		return err
	}
	target.accountCreatedAt = epoch
	return nil
}
