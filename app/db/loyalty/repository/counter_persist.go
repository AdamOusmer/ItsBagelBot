// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"maps"
	"slices"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/counter"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/db"
	"github.com/newrelic/go-agent/v3/newrelic"
)

func (r *Loyalty) persistCounterItems(ctx context.Context, subject string, items []CounterDelivery) error {
	if len(items) == 0 {
		return nil
	}
	txn := r.app.StartTransaction("persist counter batch")
	defer txn.End()
	ctx = newrelic.NewContext(ctx, txn)
	err := db.WithExec(ctx, func(ctx context.Context) error {
		return retryTx(ctx, func(ctx context.Context) error { return r.commitCounterItems(ctx, subject, items) }, errTrialPromotedMidBatch)
	})
	if err != nil {
		txn.NoticeError(err)
	}
	return err
}

func applyCounterEvents(ctx context.Context, tx *ent.Tx, events []data.CounterBumpedDTO, states map[uint64]loyaltyAccountState) error {
	windows, err := collectCounterWindows(events, states)
	if err != nil {
		return err
	}
	promoted, err := promotedTrialUsers(ctx, tx, trialWindowUsers(windows))
	if err != nil {
		return err
	}
	bumps, unpromoted, err := prepareCounterWindows(windows, promoted)
	if err != nil {
		return err
	}
	if err := writeCounterSums(ctx, tx, bumps); err != nil {
		return err
	}
	return verifyTrialPromotions(ctx, tx, unpromoted)
}

func counterEventUserIDs(events []data.CounterBumpedDTO) []uint64 {
	users := make(map[uint64]bool)
	for _, event := range events {
		if event.UserID != 0 {
			users[event.UserID] = true
		}
	}
	return slices.Sorted(maps.Keys(users))
}

func collectCounterWindows(events []data.CounterBumpedDTO, states map[uint64]loyaltyAccountState) (map[uint64]*Loyalty, error) {
	windows := make(map[uint64]*Loyalty)
	for _, event := range events {
		if states[event.UserID].deleted {
			continue
		}
		if err := collectCounterEvent(counterWindow(windows, event.UserID), event); err != nil {
			return nil, err
		}
	}
	return windows, nil
}

func counterWindow(windows map[uint64]*Loyalty, id uint64) *Loyalty {
	if window := windows[id]; window != nil {
		return window
	}
	window := &Loyalty{bumpPend: make(map[bumpKey]*bumpSum)}
	windows[id] = window
	return window
}

func collectCounterEvent(window *Loyalty, event data.CounterBumpedDTO) error {
	for _, bump := range event.Bumps {
		if err := window.collectBatchBump(event.UserID, bump); err != nil {
			return err
		}
	}
	return nil
}

func trialWindowUsers(windows map[uint64]*Loyalty) []uint64 {
	var users []uint64
	for _, id := range slices.Sorted(maps.Keys(windows)) {
		if batchTrialBumps(id, windows[id].bumpPend) != (trialTotals{}) {
			users = append(users, id)
		}
	}
	return users
}

func prepareCounterWindows(windows map[uint64]*Loyalty, promoted map[uint64]bool) (map[bumpKey]*bumpSum, []uint64, error) {
	bumps := make(map[bumpKey]*bumpSum)
	var unpromoted []uint64
	for _, id := range slices.Sorted(maps.Keys(windows)) {
		window := windows[id]
		needsRecheck, err := redirectCounterTrial(id, window, promoted[id])
		if err != nil {
			return nil, nil, err
		}
		if needsRecheck {
			unpromoted = append(unpromoted, id)
		}
		maps.Copy(bumps, window.bumpPend)
	}
	return bumps, unpromoted, nil
}

func redirectCounterTrial(id uint64, window *Loyalty, promoted bool) (bool, error) {
	trial := batchTrialBumps(id, window.bumpPend)
	if trial == (trialTotals{}) {
		return false, nil
	}
	if !promoted {
		return true, nil
	}
	return false, collectTrialCarry(window, id, trial)
}

func collectTrialCarry(window *Loyalty, id uint64, trial trialTotals) error {
	for _, carry := range trial.carried() {
		bump := data.CounterBumpEntry{Name: carry.name, Scope: data.CounterScopeChannel, Delta: carry.delta}
		if err := window.collectBatchBump(id, bump); err != nil {
			return err
		}
	}
	return nil
}

func promotedTrialUsers(ctx context.Context, tx *ent.Tx, ids []uint64) (map[uint64]bool, error) {
	promoted := make(map[uint64]bool, len(ids))
	if len(ids) == 0 {
		return promoted, nil
	}
	rows, err := tx.Counter.Query().
		Where(counter.UserIDIn(ids...), counter.NameEQ(data.CounterTrialPromoted)).
		Select(counter.FieldUserID).
		All(ctx)
	for _, row := range rows {
		promoted[row.UserID] = true
	}
	return promoted, err
}

func verifyTrialPromotions(ctx context.Context, tx *ent.Tx, ids []uint64) error {
	promoted, err := promotedTrialUsers(ctx, tx, ids)
	if err != nil {
		return err
	}
	if len(promoted) > 0 {
		return errTrialPromotedMidBatch
	}
	return nil
}
