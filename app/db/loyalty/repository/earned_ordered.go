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
	writer := entutil.OrderedWriter[data.LoyaltyEarnedDTO]{Write: r.persistEarnings, Invalid: ErrInvalidInput, Reject: r.warnDroppedCounter}
	return writer.Apply(ctx, subject, batch)
}

func (r *Loyalty) persistEarnings(ctx context.Context, subject string, batch []EarnedDelivery) error {
	var applied []data.LoyaltyEarnedDTO
	err := db.WithExec(ctx, func(ctx context.Context) error {
		return db.RetryWithTx(ctx, r.client, func(tx *ent.Tx) error {
			applied = nil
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
	for _, event := range applied {
		r.publishEarned(event.UserID, event.Entries)
	}
	return nil
}

func (r *Loyalty) applyEarningEvents(ctx context.Context, tx *ent.Tx, subject string, events []data.LoyaltyEarnedDTO) ([]data.LoyaltyEarnedDTO, error) {
	events, err := unseenEarnings(ctx, tx, subject, events)
	if err != nil {
		return nil, err
	}
	retired, err := earningFences(ctx, tx, subject, events)
	if err != nil {
		return nil, err
	}
	applied := events[:0]
	for _, event := range events {
		if retired[event.UserID] {
			continue
		}
		if err := r.writeEarnedTransaction(ctx, tx, event); err != nil {
			return nil, err
		}
		applied = append(applied, event)
	}
	return applied, nil
}

func earningsSubject(subject string, userID uint64) bool {
	return subject == data.SubjectLoyaltyEarned || subject == data.EarnedSubject(userID)
}

func earningFences(ctx context.Context, tx *ent.Tx, subject string, events []data.LoyaltyEarnedDTO) (map[uint64]bool, error) {
	users := make(map[uint64]struct{}, len(events))
	for _, event := range events {
		if event.UserID == 0 || !earningsSubject(subject, event.UserID) {
			return nil, fmt.Errorf("%w: invalid earnings owner", ErrInvalidInput)
		}
		users[event.UserID] = struct{}{}
	}
	return lockCounterFences(ctx, tx, slices.Sorted(maps.Keys(users)))
}
