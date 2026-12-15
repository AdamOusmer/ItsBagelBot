// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"maps"
	"slices"
	"strconv"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/counter"
	"ItsBagelBot/app/db/loyalty/ent/counterentry"
	"ItsBagelBot/internal/domain/event/data"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/db"
)

type counterImport struct {
	command string
	ids     []uint64
	targets map[uint64]SetTarget
}

func (r *Loyalty) ImportCounter(ctx context.Context, ref CounterRef, req loyaltyrpc.Request) ([]loyaltyrpc.CounterEntry, error) {
	name, err := writableCounterName(ref.UserID, ref.Name)
	if err != nil {
		return nil, err
	}
	if ref.UserID == 0 {
		return nil, ErrInvalidInput
	}
	b := counterImport{command: normalizeCommand(req.Command), targets: make(map[uint64]SetTarget)}
	if err := b.prepare(req.Entries); err != nil {
		return nil, err
	}
	return db.WithQuery(ctx, func(ctx context.Context) ([]loyaltyrpc.CounterEntry, error) {
		return db.RetryWithTxResult(ctx, r.client, func(tx *ent.Tx) ([]loyaltyrpc.CounterEntry, error) {
			q := tx.Counter.Query().Where(counter.UserIDEQ(ref.UserID), counter.NameEQ(name), counter.ScopeEQ(req.Scope))
			if req.Apply && r.dialect != "sqlite3" {
				q.ForUpdate()
			}
			row, err := q.Only(ctx)
			if err != nil {
				return nil, err
			}
			return b.run(ctx, tx.Client(), row, req.Apply)
		})
	})
}

func (b *counterImport) prepare(entries []loyaltyrpc.CounterEntry) error {
	if len(entries) == 0 {
		return ErrInvalidInput
	}
	for _, e := range entries {
		id, err := strconv.ParseUint(e.ViewerID, 10, 64)
		if err != nil || id == 0 {
			return ErrInvalidInput
		}
		if _, duplicate := b.targets[id]; duplicate || e.Value < 0 {
			return ErrInvalidInput
		}
		login := validate.NormalizeLogin(e.ViewerLogin)
		if validate.Login(login) != nil {
			return ErrInvalidInput
		}
		b.ids = append(b.ids, id)
		b.targets[id] = SetTarget{ViewerID: id, ViewerLogin: login, Command: b.command, Value: e.Value}
	}
	return nil
}

func (b *counterImport) run(ctx context.Context, client *ent.Client, row *ent.Counter, apply bool) ([]loyaltyrpc.CounterEntry, error) {
	expected := data.CounterScopeViewer
	if b.command != "" {
		expected = data.CounterScopeViewerCommand
	}
	if row.Scope != expected {
		return nil, ErrInvalidInput
	}
	rows, err := b.existing(ctx, client, row)
	if err != nil {
		return nil, err
	}
	existing := make([]loyaltyrpc.CounterEntry, 0, len(rows))
	for _, e := range rows {
		existing = append(existing, loyaltyrpc.CounterEntry{ViewerID: strconv.FormatUint(e.ViewerID, 10), Value: e.Value})
	}
	if !apply || len(rows) == len(b.ids) {
		return existing, nil
	}
	return existing, b.insert(ctx, client, row, rows)
}

func (b *counterImport) existing(ctx context.Context, client *ent.Client, row *ent.Counter) ([]*ent.CounterEntry, error) {
	var rows []*ent.CounterEntry
	for ids := range slices.Chunk(b.ids, upsertChunk) {
		batch, err := client.CounterEntry.Query().Where(
			counterentry.UserIDEQ(row.UserID), counterentry.NameEQ(row.Name),
			counterentry.CommandEQ(b.command), counterentry.ViewerIDIn(ids...),
		).Select(counterentry.FieldViewerID, counterentry.FieldValue).All(ctx)
		if err != nil {
			return nil, err
		}
		rows = append(rows, batch...)
	}
	return rows, nil
}

func (b *counterImport) insert(ctx context.Context, client *ent.Client, row *ent.Counter, rows []*ent.CounterEntry) error {
	missing := maps.Clone(b.targets)
	for _, e := range rows {
		delete(missing, e.ViewerID)
	}
	creates := make([]*ent.CounterEntryCreate, 0, len(missing))
	for _, target := range missing {
		creates = append(creates, newCounterEntry(client, row, target))
	}
	for batch := range slices.Chunk(creates, upsertChunk) {
		if err := client.CounterEntry.CreateBulk(batch...).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}
