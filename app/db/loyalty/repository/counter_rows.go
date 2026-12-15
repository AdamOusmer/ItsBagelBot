// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"cmp"
	"context"
	"maps"
	"slices"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/counter"
	"ItsBagelBot/app/db/loyalty/ent/counterentry"
	"ItsBagelBot/app/db/loyalty/ent/predicate"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/entutil"

	entsql "entgo.io/ent/dialect/sql"
)

type counterPlan struct {
	key   bumpKey
	scope string
	delta int64
}

type counterWrite struct {
	plan  counterPlan
	value int64
}

type entryWrite struct {
	key   bumpKey
	login string
	name  string
	value int64
}

func (k bumpKey) sameCounter(other bumpKey) bool {
	return k.userID == other.userID && k.name == other.name
}

func writeCounterSums(ctx context.Context, tx *ent.Tx, bumps map[bumpKey]*bumpSum) error {
	keys := slices.SortedFunc(maps.Keys(bumps), compareBumpKeys)
	if err := writeCounters(ctx, tx, counterPlans(keys, bumps)); err != nil {
		return err
	}
	return writeCounterEntries(ctx, tx, keys, bumps)
}

func counterPlans(keys []bumpKey, bumps map[bumpKey]*bumpSum) []counterPlan {
	var plans []counterPlan
	var previous bumpKey
	for _, key := range keys {
		if !key.sameCounter(previous) {
			plans = append(plans, newCounterPlan(key, bumps[key]))
		}
		previous = key
	}
	return plans
}

func newCounterPlan(key bumpKey, sum *bumpSum) counterPlan {
	plan := counterPlan{key: bumpKey{userID: key.userID, name: key.name}, scope: sum.scope}
	if !data.CounterScope(sum.scope).HasEntries() {
		plan.delta = sum.delta
	}
	return plan
}

func addCounterValue(current, delta int64) (int64, bool) {
	if delta > 0 && current > data.MaxCounter-delta {
		return current, false
	}
	return max(current+delta, 0), true
}

func writeCounters(ctx context.Context, tx *ent.Tx, plans []counterPlan) error {
	for chunk := range slices.Chunk(plans, upsertChunk) {
		if err := writeCounterChunk(ctx, tx, chunk); err != nil {
			return err
		}
	}
	return nil
}

func writeCounterChunk(ctx context.Context, tx *ent.Tx, plans []counterPlan) error {
	current, err := lockCounterValues(ctx, tx, plans)
	if err != nil {
		return err
	}
	if err := createMissingCounters(ctx, tx, plans, current); err != nil {
		return err
	}
	return saveCounters(ctx, tx, changedCounters(plans, current))
}

func createMissingCounters(ctx context.Context, tx *ent.Tx, plans []counterPlan, current map[bumpKey]int64) error {
	var missing []counterPlan
	for _, plan := range plans {
		if _, found := current[plan.key]; !found {
			missing = append(missing, plan)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	if err := ensureCounters(ctx, tx, missing); err != nil {
		return err
	}
	created, err := lockCounterValues(ctx, tx, missing)
	maps.Copy(current, created)
	return err
}

func counterBulk(tx *ent.Tx, writes []counterWrite) *ent.CounterCreateBulk {
	return tx.Counter.MapCreateBulk(writes, func(create *ent.CounterCreate, i int) {
		create.SetUserID(writes[i].plan.key.userID).
			SetName(writes[i].plan.key.name).
			SetScope(writes[i].plan.scope).
			SetValue(writes[i].value)
	})
}

func ensureCounters(ctx context.Context, tx *ent.Tx, plans []counterPlan) error {
	writes := make([]counterWrite, len(plans))
	for i, plan := range plans {
		writes[i] = counterWrite{plan: plan}
	}
	return entutil.IgnoreSkippedInsert(counterBulk(tx, writes).OnConflict(entsql.DoNothing()).Exec(ctx))
}

func lockCounterValues(ctx context.Context, tx *ent.Tx, plans []counterPlan) (map[bumpKey]int64, error) {
	values := make(map[bumpKey]int64, len(plans))
	targets := make([]predicate.Counter, len(plans))
	for i, plan := range plans {
		targets[i] = counter.And(counter.UserIDEQ(plan.key.userID), counter.NameEQ(plan.key.name))
	}
	rows, err := tx.Counter.Query().Where(counter.Or(targets...), entutil.ForUpdate).
		Order(ent.Asc(counter.FieldUserID), ent.Asc(counter.FieldName)).
		Select(counter.FieldUserID, counter.FieldName, counter.FieldValue).All(ctx)
	for _, row := range rows {
		values[bumpKey{userID: row.UserID, name: row.Name}] = row.Value
	}
	return values, err
}

func changedCounters(plans []counterPlan, current map[bumpKey]int64) []counterWrite {
	var writes []counterWrite
	for _, plan := range plans {
		if plan.delta == 0 {
			continue
		}
		if value, changed := addCounterValue(current[plan.key], plan.delta); changed {
			writes = append(writes, counterWrite{plan: plan, value: value})
		}
	}
	return writes
}

func saveCounters(ctx context.Context, tx *ent.Tx, writes []counterWrite) error {
	if len(writes) == 0 {
		return nil
	}
	return counterBulk(tx, writes).
		OnConflictColumns(counter.FieldUserID, counter.FieldName).
		Update(func(upsert *ent.CounterUpsert) {
			upsert.UpdateValue().UpdateUpdatedAt()
		}).
		Exec(ctx)
}

func entryKeys(keys []bumpKey, bumps map[bumpKey]*bumpSum) []bumpKey {
	var entries []bumpKey
	for _, key := range keys {
		if data.CounterScope(bumps[key].scope).HasEntries() {
			entries = append(entries, key)
		}
	}
	return entries
}

func writeCounterEntries(ctx context.Context, tx *ent.Tx, keys []bumpKey, bumps map[bumpKey]*bumpSum) error {
	for chunk := range slices.Chunk(entryKeys(keys, bumps), upsertChunk) {
		if err := writeEntryChunk(ctx, tx, chunk, bumps); err != nil {
			return err
		}
	}
	return nil
}

func writeEntryChunk(ctx context.Context, tx *ent.Tx, keys []bumpKey, bumps map[bumpKey]*bumpSum) error {
	current, err := lockEntries(ctx, tx, keys)
	if err != nil {
		return err
	}
	if err := createMissingEntries(ctx, tx, keys, bumps, current); err != nil {
		return err
	}
	return saveEntries(ctx, tx, changedEntries(keys, bumps, current))
}

func createMissingEntries(ctx context.Context, tx *ent.Tx, keys []bumpKey, bumps map[bumpKey]*bumpSum, current map[bumpKey]*ent.CounterEntry) error {
	var missing []bumpKey
	for _, key := range keys {
		if current[key] == nil && bumps[key].delta >= 0 {
			missing = append(missing, key)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	if err := ensureEntries(ctx, tx, missing); err != nil {
		return err
	}
	created, err := lockEntries(ctx, tx, missing)
	maps.Copy(current, created)
	return err
}

func entryBulk(tx *ent.Tx, writes []entryWrite) *ent.CounterEntryCreateBulk {
	return tx.CounterEntry.MapCreateBulk(writes, func(create *ent.CounterEntryCreate, i int) {
		write := writes[i]
		create.SetUserID(write.key.userID).
			SetName(write.key.name).
			SetCommand(write.key.command).
			SetViewerID(write.key.viewerID).
			SetViewerLogin(write.login).
			SetViewerName(write.name).
			SetValue(write.value)
	})
}

func ensureEntries(ctx context.Context, tx *ent.Tx, keys []bumpKey) error {
	writes := make([]entryWrite, len(keys))
	for i, key := range keys {
		writes[i] = entryWrite{key: key}
	}
	return entutil.IgnoreSkippedInsert(entryBulk(tx, writes).OnConflict(entsql.DoNothing()).Exec(ctx))
}

func lockEntries(ctx context.Context, tx *ent.Tx, keys []bumpKey) (map[bumpKey]*ent.CounterEntry, error) {
	targets := make([]predicate.CounterEntry, len(keys))
	for i, key := range keys {
		targets[i] = counterentry.And(
			counterentry.UserIDEQ(key.userID),
			counterentry.NameEQ(key.name),
			counterentry.CommandEQ(key.command),
			counterentry.ViewerIDEQ(key.viewerID),
		)
	}
	rows, err := tx.CounterEntry.Query().Where(counterentry.Or(targets...), entutil.ForUpdate).
		Order(ent.Asc(counterentry.FieldUserID), ent.Asc(counterentry.FieldName), ent.Asc(counterentry.FieldCommand), ent.Asc(counterentry.FieldViewerID)).
		Select(counterentry.FieldUserID, counterentry.FieldName, counterentry.FieldCommand, counterentry.FieldViewerID,
			counterentry.FieldValue, counterentry.FieldViewerLogin, counterentry.FieldViewerName).All(ctx)
	current := make(map[bumpKey]*ent.CounterEntry, len(rows))
	for _, row := range rows {
		current[bumpKey{userID: row.UserID, name: row.Name, command: row.Command, viewerID: row.ViewerID}] = row
	}
	return current, err
}

func changedEntries(keys []bumpKey, bumps map[bumpKey]*bumpSum, current map[bumpKey]*ent.CounterEntry) []entryWrite {
	var writes []entryWrite
	for _, key := range keys {
		row := current[key]
		if row == nil {
			continue
		}
		if write, changed := nextEntry(key, row, bumps[key]); changed {
			writes = append(writes, write)
		}
	}
	return writes
}

func nextEntry(key bumpKey, row *ent.CounterEntry, sum *bumpSum) (entryWrite, bool) {
	value, changed := addCounterValue(row.Value, sum.delta)
	return entryWrite{
		key:   key,
		login: cmp.Or(sum.login, row.ViewerLogin),
		name:  cmp.Or(sum.name, row.ViewerName),
		value: value,
	}, changed
}

func saveEntries(ctx context.Context, tx *ent.Tx, writes []entryWrite) error {
	if len(writes) == 0 {
		return nil
	}
	return entryBulk(tx, writes).
		OnConflictColumns(counterentry.FieldUserID, counterentry.FieldName, counterentry.FieldCommand, counterentry.FieldViewerID).
		Update(func(upsert *ent.CounterEntryUpsert) {
			upsert.UpdateValue().UpdateViewerLogin().UpdateViewerName().UpdateUpdatedAt()
		}).
		Exec(ctx)
}
