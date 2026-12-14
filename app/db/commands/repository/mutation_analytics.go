// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"

	"ItsBagelBot/app/db/commands/ent"
	catalog "ItsBagelBot/internal/domain/analytics"

	"ItsBagelBot/pkg/db"
)

func (r *Commands) commitCommandBatch(ctx context.Context, items []commandEdit) error {
	committed := make([]CommandView, len(items))
	created, err := db.WithTxResult(ctx, r.client, func(tx *ent.Tx) (int, error) {
		if err := lockEditors(ctx, tx, items); err != nil {
			return 0, err
		}
		return writeCommandBatch(ctx, tx, items, committed)
	})
	if err != nil {
		return err
	}
	for i, item := range items {
		if item.result != nil {
			*item.result = committed[i]
		}
	}
	r.analytics.Add(catalog.CustomCommands, int64(created), "created")
	return nil
}

func writeCommandBatch(ctx context.Context, tx *ent.Tx, items []commandEdit, committed []CommandView) (int, error) {
	created := 0
	for i, item := range items {
		item.result = &committed[i]
		inserted, err := upsertCommand(ctx, tx, item)
		if err != nil {
			return 0, err
		}
		if inserted {
			created++
		}
	}
	return created, nil
}

func lockEditors(ctx context.Context, tx *ent.Tx, items []commandEdit) error {
	for _, id := range distinctUsers(commandKeys(items)) {
		if err := lockWatermark(ctx, tx, id); err != nil {
			return err
		}
	}
	return nil
}
