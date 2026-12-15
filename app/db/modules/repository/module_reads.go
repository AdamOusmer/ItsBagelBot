// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"

	"ItsBagelBot/app/db/modules/ent"
	"ItsBagelBot/app/db/modules/ent/modules"
	"ItsBagelBot/pkg/batch"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/cache"
	"ItsBagelBot/pkg/db"
)

type moduleRead struct {
	id    uint64
	ctx   context.Context
	views []ModuleView
}

func (r *Modules) newModuleReads() *batch.Group[*moduleRead] {
	const queryIDs, idBytes = 500, 8
	return batch.NewGroup(batch.GroupConfig[*moduleRead]{
		MaxRows: queryIDs, MaxBytes: queryIDs * idBytes,
		Size:    func(*moduleRead) int { return idBytes },
		Timeout: bus.DefaultRPCTimeout, Concurrency: db.QueryConcurrency(), Log: r.log,
	}, r.readModuleBatch)
}

func (r *Modules) List(ctx context.Context, userID uint64) ([]ModuleView, error) {
	return r.views.GetOrLoad(ctx, cache.UserKey(modulesKeyPrefix, userID), func(ctx context.Context) ([]ModuleView, error) {
		read := &moduleRead{id: userID, ctx: ctx}
		if err := r.reads.Submit(ctx, read); err != nil {
			return nil, err
		}
		return read.views, ctx.Err()
	})
}

func (r *Modules) readOneModuleList(ctx context.Context, read *moduleRead) error {
	if err := read.ctx.Err(); err != nil {
		return err
	}
	views, err := r.loadModuleViews(ctx, read.id)
	read.views = views
	return err
}

func (r *Modules) readModuleBatch(ctx context.Context, reads []*moduleRead) error {
	if len(reads) == 1 {
		return r.readOneModuleList(ctx, reads[0])
	}
	ids := make([]uint64, 0, len(reads))
	for _, read := range reads {
		if read.ctx.Err() == nil {
			ids = append(ids, read.id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := db.WithRead(ctx, func(ctx context.Context) ([]*ent.Modules, error) {
		return r.client.Modules.Query().Where(modules.UserIDIn(ids...)).All(ctx)
	})
	if err != nil {
		return err
	}
	owners := make(map[uint64][]*ent.Modules, len(ids))
	for _, row := range rows {
		owners[row.UserID] = append(owners[row.UserID], row)
	}
	for _, read := range reads {
		read.views = r.projectableModuleViews(owners[read.id])
	}
	return nil
}

func (r *Modules) loadModuleViews(ctx context.Context, userID uint64) ([]ModuleView, error) {
	return db.WithRead(ctx, func(ctx context.Context) ([]ModuleView, error) {
		rows, err := r.client.Modules.Query().Where(modules.UserIDEQ(userID)).All(ctx)
		if err != nil {
			return nil, err
		}
		return r.projectableModuleViews(rows), nil
	})
}

func (r *Modules) projectableModuleViews(rows []*ent.Modules) []ModuleView {
	views := make([]ModuleView, 0, len(rows))
	for _, row := range rows {
		if !r.mayProjectModule(row) {
			continue
		}
		views = append(views, ModuleView{
			AccountCreatedAt: accountInstance(row.Configs),
			Name:             row.Name, IsEnabled: row.IsEnabled, Configs: row.Configs, Revision: row.Revision,
		})
	}
	return views
}

func (r *Modules) mayProjectModule(row *ent.Modules) bool {
	if row.Name != "loyalty" {
		return true
	}
	if r.instanceResolver == nil {
		return true
	}
	return accountInstance(row.Configs) != 0
}
