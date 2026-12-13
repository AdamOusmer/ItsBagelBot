// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"errors"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/counter"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/db"
)

var errTrialTotalsMoved = errors.New("trial totals changed during promotion")

type trialTotals struct {
	decoded  int64
	answered int64
}

type trialCarry struct {
	name  string
	delta int64
}

func (t trialTotals) carried() []trialCarry {
	return []trialCarry{
		{data.CounterCommandsAnswered, t.answered},
		{data.CounterEventsProcessed, t.decoded},
		{data.CounterMessagesProcessed, t.decoded},
	}
}

func (r *Loyalty) PromoteTrial(ctx context.Context, userID uint64) (bool, error) {
	promoted := false
	err := db.WithExec(ctx, func(ctx context.Context) error {
		return retryTx(ctx, func(ctx context.Context) error {
			done, err := r.promoteTrialTx(ctx, userID)
			promoted = done
			return err
		}, errTrialTotalsMoved)
	})
	return promoted, err
}

// Counter rows lock in ascending name order like flushBumps; reordering these steps can deadlock.
func (r *Loyalty) promoteTrialTx(ctx context.Context, userID uint64) (bool, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	seen, skip, err := r.readPromotableTotals(ctx, tx, userID)
	if err != nil || skip {
		return false, err
	}
	p := trialPromotion{tx: tx, userID: userID}
	if err := p.addTotals(ctx, seen); err != nil {
		return false, err
	}
	if err := p.verifyTotals(ctx, seen); err != nil {
		return false, err
	}
	claimed, err := p.claim(ctx)
	if err != nil || !claimed {
		return false, err
	}
	return true, tx.Commit()
}

func (r *Loyalty) readPromotableTotals(ctx context.Context, tx *ent.Tx, userID uint64) (trialTotals, bool, error) {
	account, err := r.fence(ctx, tx, userID, 0)
	if err != nil || account.deleted {
		return trialTotals{}, true, err
	}
	return readTrialTotals(ctx, tx, userID)
}

type trialPromotion struct {
	tx     *ent.Tx
	userID uint64
}

func readTrialTotals(ctx context.Context, tx *ent.Tx, userID uint64) (trialTotals, bool, error) {
	rows, err := tx.Counter.Query().Where(counter.UserIDEQ(userID), counter.NameIn(data.CounterTrialAnswered, data.CounterTrialDecoded, data.CounterTrialPromoted)).All(ctx)
	var totals trialTotals
	var promoted bool
	for _, row := range rows {
		switch row.Name {
		case data.CounterTrialAnswered:
			totals.answered = row.Value
		case data.CounterTrialDecoded:
			totals.decoded = row.Value
		case data.CounterTrialPromoted:
			promoted = true
		}
	}
	return totals, promoted, err
}

func (p trialPromotion) addTotals(ctx context.Context, totals trialTotals) error {
	for _, add := range totals.carried() {
		if add.delta <= 0 {
			continue
		}
		err := p.tx.Counter.Create().SetUserID(p.userID).SetName(add.name).SetValue(add.delta).
			OnConflictColumns(counter.FieldUserID, counter.FieldName).AddValue(add.delta).UpdateUpdatedAt().Exec(ctx)
		if err != nil {
			return err
		}
	}
	return nil
}

func (p trialPromotion) verifyTotals(ctx context.Context, seen trialTotals) error {
	answered := bumpKey{userID: p.userID, name: data.CounterTrialAnswered}
	decoded := bumpKey{userID: p.userID, name: data.CounterTrialDecoded}
	plans := []counterPlan{{key: answered, scope: data.CounterScopeChannel}, {key: decoded, scope: data.CounterScopeChannel}}
	if err := ensureCounters(ctx, p.tx, plans); err != nil {
		return err
	}
	values, err := lockCounterValues(ctx, p.tx, plans)
	if err != nil {
		return err
	}
	if (trialTotals{decoded: values[decoded], answered: values[answered]}) != seen {
		return errTrialTotalsMoved
	}
	return nil
}

func (p trialPromotion) claim(ctx context.Context) (bool, error) {
	err := p.tx.Counter.Create().SetUserID(p.userID).SetName(data.CounterTrialPromoted).SetValue(1).Exec(ctx)
	if ent.IsConstraintError(err) {
		return false, nil
	}
	return err == nil, err
}
