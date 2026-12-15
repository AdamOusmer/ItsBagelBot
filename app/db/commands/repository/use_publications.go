// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"ItsBagelBot/pkg/monitor"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"ItsBagelBot/app/db/commands/ent"
	"ItsBagelBot/app/db/commands/ent/commands"
	"ItsBagelBot/app/db/commands/ent/predicate"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/db"
	"github.com/newrelic/go-agent/v3/newrelic"
	"go.uber.org/zap"
)

const usePublishTimeout = 3 * time.Second

func (r *Commands) publishDirtyUses(keys []commandKey) []commandKey {
	for len(keys) > 0 {
		n := usePublicationSize(keys)
		if err := r.publishUseChunk(keys[:n]); err != nil {
			return keys
		}
		keys = keys[n:]
	}
	return nil
}

func usePublicationSize(keys []commandKey) int {
	n, bytes := 0, 0
	for _, key := range keys {
		size := 32 + 4*len(key.name)
		if n > 0 && bytes+size > useMaxBytes {
			break
		}
		n++
		bytes += size
		if n == useMaxRows {
			break
		}
	}
	return n
}

func (r *Commands) publishUseChunk(keys []commandKey) error {
	ctx, cancel := context.WithTimeout(context.Background(), usePublishTimeout)
	defer cancel()
	txn := r.app.StartTransaction("publish command uses")
	defer txn.End()
	ctx = newrelic.NewContext(ctx, txn)
	for _, userID := range distinctUsers(keys) {
		r.Invalidate(userID)
	}
	states, err := r.rowStates(ctx, keys)
	if err != nil {
		monitor.NoticeError(txn, err)
		r.log.Warn("failed to load rows after uses flush", zap.Error(err))
		return err
	}
	return r.publishUseStates(ctx, states)
}

func distinctUsers(items []commandKey) []uint64 {
	ids := make([]uint64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.userID)
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

func (r *Commands) rowStates(ctx context.Context, keys []commandKey) ([]*ent.Commands, error) {
	if len(keys) == 0 {
		return nil, nil
	}
	pairs := make([]predicate.Commands, len(keys))
	for i, key := range keys {
		identity := commands.NameEQ(key.name)
		if key.id > 0 {
			identity = commands.IDEQ(key.id)
		}
		pairs[i] = commands.And(commands.UserIDEQ(key.userID), identity)
	}
	return db.WithQuery(ctx, r.client.Commands.Query().Where(commands.Or(pairs...), commands.UsesDirtyEQ(true), commands.MovingEQ(false)).All)
}

func (r *Commands) beginUse(ctx context.Context, row *ent.Commands) commandPublication {
	payload, err := codec.Marshal(commandState(row))
	if err != nil {
		return commandPublication{err: err}
	}
	return r.beginPublication(ctx, fmt.Sprintf("command-uses:%d:%d", row.ID, row.Uses), payload)
}

func (r *Commands) publishUseStates(ctx context.Context, rows []*ent.Commands) error {
	pending := beginCommandBatch(ctx, rows, r.beginUse)
	confirmed := make([]predicate.Commands, 0, len(pending))
	var failed error
	for i, publication := range pending {
		row := rows[i]
		if err := publication.await(ctx); err != nil {
			failed = err
			r.log.Error("failed to publish command uses change", zap.Uint64("user_id", row.UserID), zap.String("command", row.Name), zap.Error(err))
			continue
		}
		confirmed = append(confirmed, commands.And(commands.IDEQ(row.ID), commands.UsesEQ(row.Uses)))
	}
	return errors.Join(failed, ctx.Err(), r.clearConfirmedUses(ctx, confirmed))
}

func (r *Commands) clearConfirmedUses(ctx context.Context, confirmed []predicate.Commands) error {
	if len(confirmed) == 0 {
		return nil
	}
	return settlePublications(ctx, r.client.Commands.Update().Where(commands.UsesDirtyEQ(true), commands.Or(confirmed...)).SetUsesDirty(false).Exec)
}

func (r *Commands) recoverDirtyUses(ctx context.Context) {
	after := 0
	cutoff := time.Now().Add(-usePublishTimeout)
	for ctx.Err() == nil {
		query := r.client.Commands.Query().Where(commands.UsesDirtyEQ(true), commands.MovingEQ(false), commands.UpdatedAtLTE(cutoff), commands.IDGT(after)).Order(ent.Asc(commands.FieldID)).Limit(flushMaxSize)
		query.Select(commands.FieldID, commands.FieldUserID)
		rows, err := db.WithQuery(ctx, query.All)
		if err != nil {
			r.log.Warn("pending command uses scan failed", zap.Error(err))
			return
		}
		keys := make([]commandKey, len(rows))
		for i, row := range rows {
			keys[i] = commandKey{userID: row.UserID, id: row.ID}
			after = row.ID
		}
		if len(keys) > 0 {
			r.publications.Mark(keys)
		}
		if len(rows) < flushMaxSize {
			return
		}
	}
}
