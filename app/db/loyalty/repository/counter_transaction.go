// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/db"
	"ItsBagelBot/pkg/entutil"
)

func (o offsetStore) forSubject(subject string) entutil.Offset {
	return entutil.Offset{Subject: subject, Lock: o.lock, Advance: o.advance}
}

func (r *Loyalty) commitCounterItems(ctx context.Context, subject string, items []CounterDelivery) error {
	return db.WithTx(ctx, r.client, func(tx *ent.Tx) error {
		return entutil.ApplyOrdered(ctx, offsetStore{tx}.forSubject(subject), items, func(events []data.CounterBumpedDTO) error {
			retired, err := lockCounterFences(ctx, tx, counterEventUserIDs(events))
			if err != nil {
				return err
			}
			return applyCounterEvents(ctx, tx, events, retired)
		})
	})
}
