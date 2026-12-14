// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"ItsBagelBot/app/db/commands/ent"
	"ItsBagelBot/app/db/commands/ent/commands"
	"ItsBagelBot/app/db/commands/ent/commandusebatch"
	"ItsBagelBot/app/db/commands/ent/predicate"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/db"
)

const useMaxRows = 64
const useMaxBytes = 256 * 1024

var errUsePayload = errors.New("command use batch ID reused with different payload")
var errUseOverflow = errors.New("command use total exceeds signed int64 range")
var errUseCheck = errors.New("command use keys require classification")

type commandUseBatch struct {
	commandID int
	id        string
	userID    uint64
	name      string
	count     int64
}

func (b commandUseBatch) validate() error {
	if err := validate.UserID(b.userID); err != nil {
		return err
	}
	if b.count < 0 {
		return fmt.Errorf("command use delta must be nonnegative")
	}
	if b.commandID > 0 {
		return nil
	}
	if err := validate.CommandName(b.name); err != nil {
		return err
	}
	if b.id == "" || len(b.id) > 128 {
		return fmt.Errorf("command use batch ID must contain 1..128 bytes")
	}

	return nil
}

func (r *Commands) afterUses(items []commandUseBatch) {
	keys := make([]commandKey, len(items))
	for i, b := range items {
		keys[i] = b.key()
	}
	r.publications.Mark(keys)
}

func applyUses(ctx context.Context, tx *ent.Tx, rollups []commandUseBatch, check *bool) error {
	if err := classifyUseKeys(ctx, tx, rollups, *check); err != nil {
		return err
	}
	updated, err := incrementUses(ctx, tx, rollups)
	if err != nil {
		return err
	}
	if updated == len(rollups) || *check {
		return err
	}
	*check = true
	return errUseCheck
}

func (b commandUseBatch) key() commandKey {
	if b.commandID > 0 {
		return commandKey{userID: b.userID, id: b.commandID}
	}
	return commandKey{userID: b.userID, name: b.name}
}

func (b commandUseBatch) target() predicate.Commands {
	if b.commandID > 0 {
		return commands.IDEQ(b.commandID)
	}
	return commands.NameEQ(b.name)
}

func incrementUses(ctx context.Context, tx *ent.Tx, rollups []commandUseBatch) (int, error) {
	updated := 0
	for _, b := range rollups {
		n, err := tx.Commands.Update().Where(commands.UserIDEQ(b.userID), b.target(), commands.UsesLTE(data.MaxCounter-b.count)).AddUses(b.count).SetUsesDirty(true).Save(ctx)
		if err != nil {
			return 0, err
		}
		updated += n
	}
	return updated, nil
}

func classifyUseKeys(ctx context.Context, tx *ent.Tx, rollups []commandUseBatch, check bool) error {
	if !check {
		return nil
	}
	for _, b := range rollups {
		if err := b.checkOverflow(ctx, tx); err != nil {
			return err
		}
	}
	return nil
}

func unseenUses(ctx context.Context, tx *ent.Tx, items []commandUseBatch) ([]commandUseBatch, error) {
	ids := make([]string, len(items))
	for i, b := range items {
		ids[i] = b.id
	}
	receipts, err := tx.CommandUseBatch.Query().Where(commandusebatch.IDIn(ids...)).All(ctx)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]commandUseBatch, len(items))
	for _, row := range receipts {
		seen[row.ID] = commandUseBatch{id: row.ID, userID: row.UserID, name: row.Name, count: row.Count}
	}
	return filterUses(items, seen)
}

func filterUses(items []commandUseBatch, seen map[string]commandUseBatch) ([]commandUseBatch, error) {
	fresh := make([]commandUseBatch, 0, len(items))
	for _, b := range items {
		previous, exists := seen[b.id]
		if exists && previous != b {
			return nil, errUsePayload
		}
		if exists {
			continue
		}
		seen[b.id] = b
		fresh = append(fresh, b)
	}
	sort.Slice(fresh, func(i, j int) bool { return fresh[i].id < fresh[j].id })
	return fresh, nil
}

func collapseUses(items []commandUseBatch) ([]commandUseBatch, error) {
	totals := make(map[commandKey]int64)
	for _, b := range items {
		key := b.key()
		if totals[key] > data.MaxCounter-b.count {
			return nil, errUseOverflow
		}
		totals[key] += b.count
	}
	out := make([]commandUseBatch, 0, len(totals))
	for key, count := range totals {
		out = append(out, commandUseBatch{userID: key.userID, commandID: key.id, name: key.name, count: count})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].userID != out[j].userID {
			return out[i].userID < out[j].userID
		}
		if out[i].commandID != out[j].commandID {
			return out[i].commandID < out[j].commandID
		}
		return out[i].name < out[j].name
	})
	return out, nil
}

func (b commandUseBatch) checkOverflow(ctx context.Context, tx *ent.Tx) error {
	query := tx.Commands.Query().Where(commands.UserIDEQ(b.userID), b.target())
	row, err := query.Clone().ForUpdate().Only(ctx)
	if db.RowLocksUnsupported(err) {
		row, err = query.Only(ctx)
	}
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if row.Uses > data.MaxCounter-b.count {
		return errUseOverflow
	}
	return nil
}
