// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/db"
)

func counterItemEvents(items []counterItem, after uint64) []data.CounterBumpedDTO {
	var events []data.CounterBumpedDTO
	for _, item := range items {
		if !item.skip && item.sequence > after {
			events = append(events, item.event)
		}
	}
	return events
}

func highestCounterSequence(items []counterItem) uint64 {
	var highest uint64
	for _, item := range items {
		highest = max(highest, item.sequence)
	}
	return highest
}

func (r *Loyalty) commitCounterItems(ctx context.Context, subject string, items []counterItem) error {
	return db.WithTx(ctx, r.client, func(tx *ent.Tx) error {
		return runCounterTransaction(ctx, tx, subject, items)
	})
}

func runCounterTransaction(ctx context.Context, tx *ent.Tx, subject string, items []counterItem) error {
	retired, err := lockCounterFences(ctx, tx, counterEventUserIDs(counterItemEvents(items, 0)))
	if err != nil {
		return err
	}
	last, err := lockCounterOffset(ctx, tx, subject)
	if err != nil {
		return err
	}
	if err := applyCounterEvents(ctx, tx, counterItemEvents(items, last), retired); err != nil {
		return err
	}
	if highest := highestCounterSequence(items); highest > last {
		return advanceCounterOffset(ctx, tx, subject, highest)
	}
	return nil
}
