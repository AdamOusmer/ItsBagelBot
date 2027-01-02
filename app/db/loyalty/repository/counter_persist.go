// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"iter"
	"maps"
	"slices"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/counter"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/db"
	"ItsBagelBot/pkg/monitor"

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
		monitor.NoticeError(txn, err)
	}
	return err
}

func (sums counterSums) apply(ctx context.Context, tx *ent.Tx, ids []uint64) error {
	trials := sums.trialUsers(ids)
	unpromoted, err := sums.carryTrials(ctx, tx, trials)
	if err != nil {
		return err
	}
	if err := writeCounterSums(ctx, tx, sums); err != nil {
		return err
	}
	return verifyTrialPromotions(ctx, tx, unpromoted)
}

func counterOwners(events []data.CounterBumpedDTO) iter.Seq[data.CounterChannel] {
	return func(yield func(data.CounterChannel) bool) {
		for _, dto := range events {
			for _, owner := range dto.Owners() {
				if !yield(owner) {
					return
				}
			}
		}
	}
}

func counterEventUserIDs(events []data.CounterBumpedDTO) []uint64 {
	users := make(map[uint64]bool)
	for event := range counterOwners(events) {
		if event.UserID != 0 {
			users[event.UserID] = true
		}
	}
	return slices.Sorted(maps.Keys(users))
}

func collectCounterSums(events []data.CounterBumpedDTO, states map[uint64]loyaltyAccountState) (counterSums, error) {
	sums := make(counterSums)
	for event := range counterOwners(events) {
		if states[event.UserID].deleted {
			continue
		}
		if err := sums.collectEvent(event); err != nil {
			return nil, err
		}
	}
	return sums, nil
}

func (sums counterSums) collectEvent(event data.CounterChannel) error {
	for _, bump := range event.Bumps {
		if err := sums.collectBatchBump(event.UserID, bump); err != nil {
			return err
		}
	}
	return nil
}

func (sums counterSums) trialUsers(ids []uint64) []uint64 {
	var trials []uint64
	for _, id := range ids {
		if batchTrialBumps(id, sums) != (trialTotals{}) {
			trials = append(trials, id)
		}
	}
	return trials
}

func trialPromotions(tx *ent.Tx, ids []uint64) *ent.CounterQuery {
	return tx.Counter.Query().Where(counter.UserIDIn(ids...), counter.NameEQ(data.CounterTrialPromoted))
}

func (sums counterSums) carryTrials(ctx context.Context, tx *ent.Tx, ids []uint64) ([]uint64, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := trialPromotions(tx, ids).Select(counter.FieldUserID).All(ctx)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return ids, nil
	}
	promoted := make(map[uint64]bool, len(rows))
	for _, row := range rows {
		if err := sums.collectTrialCarry(row.UserID); err != nil {
			return nil, err
		}
		promoted[row.UserID] = true
	}
	return slices.DeleteFunc(ids, func(id uint64) bool { return promoted[id] }), nil
}

func (sums counterSums) collectTrialCarry(id uint64) error {
	for _, carry := range batchTrialBumps(id, sums).carried() {
		bump := data.CounterBumpEntry{Name: carry.name, Scope: data.CounterScopeChannel, Delta: carry.delta}
		if err := sums.collectBatchBump(id, bump); err != nil {
			return err
		}
	}
	return nil
}

func verifyTrialPromotions(ctx context.Context, tx *ent.Tx, ids []uint64) error {
	if len(ids) == 0 {
		return nil
	}
	promoted, err := trialPromotions(tx, ids).Exist(ctx)
	if err != nil {
		return err
	}
	if promoted {
		return errTrialPromotedMidBatch
	}
	return nil
}
