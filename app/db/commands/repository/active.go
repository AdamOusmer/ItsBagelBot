// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"

	"ItsBagelBot/app/db/commands/ent"
	"ItsBagelBot/app/db/commands/ent/commands"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/db"
	"ItsBagelBot/pkg/tmpl"
)

func (r *Commands) SetActive(ctx context.Context, userID uint64, name string, active bool) (*CommandView, error) {
	name = tmpl.NormalizeName(name)
	if err := validate.UserID(userID); err != nil {
		return nil, err
	}
	if err := validate.CommandName(name); err != nil {
		return nil, err
	}
	unlock, err := r.editOrder.acquire(ctx, userID, true)
	if err != nil {
		return nil, err
	}
	defer unlock()
	row, err := r.setActiveRow(ctx, commandKey{userID: userID, name: name}, active)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	view := commandView(row)
	return &view, bus.PublishJSON(ctx, r.pub, data.SubjectCommandChanged, commandState(row))
}

func (r *Commands) setActiveRow(ctx context.Context, key commandKey, active bool) (*ent.Commands, error) {
	return db.WithQuery(ctx, func(ctx context.Context) (*ent.Commands, error) {
		return db.RetryWithTxResult(ctx, r.client, func(tx *ent.Tx) (*ent.Commands, error) {
			match := commands.And(commands.UserIDEQ(key.userID), commands.NameEQ(key.name))
			if err := tx.Commands.Update().Where(match).SetIsActive(active).Exec(ctx); err != nil {
				return nil, err
			}
			return tx.Commands.Query().Where(match).Only(ctx)
		})
	})
}
