// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/db"
	"ItsBagelBot/pkg/entutil"
)

type EarnedDelivery = entutil.Delivery[data.LoyaltyEarnedDTO]

func (r *Loyalty) ApplyEarnings(ctx context.Context, subject string, batch []EarnedDelivery) error {
	ctx, cancel := context.WithTimeout(ctx, counterSQLTimeout)
	defer cancel()
	if subject == data.SubjectLoyaltyEarned {
		batch = entutil.WithBatchIDs(batch, func(event *data.LoyaltyEarnedDTO) *string { return &event.BatchID })
	}
	cloned := subject == data.SubjectLoyaltyEarned
	for i := range batch {
		if batch[i].Event.AccountCreatedAt != 0 || batch[i].StoredAt.IsZero() {
			continue
		}
		if !cloned {
			batch = slices.Clone(batch)
			cloned = true
		}
		batch[i].Event.StoredAt = batch[i].StoredAt.UnixMicro()
	}
	writer := entutil.OrderedWriter[data.LoyaltyEarnedDTO]{Write: r.persistEarnings, Invalid: ErrInvalidInput, Reject: r.warnDroppedCounter}
	return writer.Apply(ctx, subject, batch)
}

func (r *Loyalty) persistEarnings(ctx context.Context, subject string, batch []EarnedDelivery) error {
	var applied earningsCommit
	err := db.WithExec(ctx, func(ctx context.Context) error {
		return db.RetryWithTx(ctx, r.client, func(tx *ent.Tx) error {
			applied = earningsCommit{}
			return entutil.ApplyOrdered(ctx, offsetStore{tx}.forSubject(subject), batch, func(events []data.LoyaltyEarnedDTO) error {
				var err error
				applied, err = r.applyEarningEvents(ctx, tx, subject, events)
				return err
			})
		})
	})
	if err != nil {
		return err
	}
	for _, id := range applied.replaced {
		r.publishAccountChange(id)
	}
	for _, event := range applied.events {
		r.publishEarned(event.UserID, event.Entries)
	}
	return nil
}

type earningsCommit struct {
	events   []data.LoyaltyEarnedDTO
	replaced []uint64
}

func (r *Loyalty) applyEarningEvents(ctx context.Context, tx *ent.Tx, subject string, events []data.LoyaltyEarnedDTO) (earningsCommit, error) {
	var applied earningsCommit
	events, err := unseenEarnings(ctx, tx, subject, events)
	if err != nil {
		return applied, err
	}
	users, err := earningOwners(subject, events)
	if err != nil {
		return applied, err
	}
	states, replaced, err := r.earningFences(ctx, tx, users)
	if err != nil {
		return applied, err
	}
	applied.replaced = replaced
	applied.events = events[:0]
	for _, event := range events {
		if !states[event.UserID].acceptsEarning(event) {
			continue
		}
		if err := r.writeEarnedTransaction(ctx, tx, event); err != nil {
			return applied, err
		}
		applied.events = append(applied.events, event)
	}
	return applied, nil
}

func (a loyaltyAccountState) acceptsEarning(event data.LoyaltyEarnedDTO) bool {
	if a.deleted {
		return false
	}
	if event.AccountCreatedAt == 0 {
		return a.instance == 0 || event.StoredAt >= a.instance
	}
	return event.AccountCreatedAt == a.instance
}

func earningsSubject(subject string, userID uint64) bool {
	return subject == data.SubjectLoyaltyEarned || subject == data.EarnedSubject(userID)
}

func earningOwners(subject string, events []data.LoyaltyEarnedDTO) (map[uint64]int64, error) {
	users := make(map[uint64]int64, len(events))
	for _, event := range events {
		if event.AccountCreatedAt < 0 {
			return nil, fmt.Errorf("%w: invalid earnings account", ErrInvalidInput)
		}
		if event.UserID == 0 || !earningsSubject(subject, event.UserID) {
			return nil, fmt.Errorf("%w: invalid earnings owner", ErrInvalidInput)
		}
		users[event.UserID] = max(users[event.UserID], event.AccountCreatedAt)
	}
	return users, nil
}

func (r *Loyalty) earningFences(ctx context.Context, tx *ent.Tx, users map[uint64]int64) (map[uint64]loyaltyAccountState, []uint64, error) {
	var replaced []uint64
	ids := slices.Sorted(maps.Keys(users))
	states, err := lockCounterFences(ctx, tx, ids)
	if err != nil {
		return nil, nil, err
	}
	for _, id := range ids {
		instance := users[id]
		if instance <= states[id].instance {
			continue
		}
		changed, err := r.restoreUser(ctx, tx, id, instance)
		if err != nil {
			return nil, nil, err
		}
		states[id] = loyaltyAccountState{instance: instance}
		if changed {
			replaced = append(replaced, id)
		}
	}
	return states, replaced, nil
}
