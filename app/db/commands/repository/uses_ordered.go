// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"errors"
	"time"

	"ItsBagelBot/app/db/commands/ent"
	"ItsBagelBot/app/db/commands/ent/deliveryoffset"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/db"
	"ItsBagelBot/pkg/entutil"
	"ItsBagelBot/pkg/tmpl"
	"entgo.io/ent/dialect/sql"
	"go.uber.org/zap"
)

type UseDelivery = entutil.Delivery[data.CommandUsedDTO]
type useOffset struct{ tx *ent.Tx }

func (o useOffset) lock(ctx context.Context, subject string) (entutil.Position, error) {
	read := func(ctx context.Context) (*ent.DeliveryOffset, error) {
		return o.tx.DeliveryOffset.Query().Where(deliveryoffset.IDEQ(subject), entutil.ForUpdate).Only(ctx)
	}
	row, err := entutil.LockOrCreate(ctx, read, ent.IsNotFound, func(ctx context.Context) error {
		return o.tx.DeliveryOffset.Create().SetID(subject).SetLastSeq(0).SetUpdatedAt(time.Now().Unix()).OnConflict(sql.DoNothing()).Exec(ctx)
	})
	if err != nil {
		return entutil.Position{}, err
	}
	return entutil.Position{UpdatedAt: row.UpdatedAt, Sequence: row.LastSeq, StreamCreated: row.StreamCreated}, nil
}

func (o useOffset) advance(ctx context.Context, subject string, position entutil.Position, now int64) error {
	return o.tx.DeliveryOffset.Update().Where(deliveryoffset.IDEQ(subject)).
		SetLastSeq(position.Sequence).SetStreamCreated(position.StreamCreated).SetUpdatedAt(now).Exec(ctx)
}

var errInvalidUse = errors.New("invalid command use")

func (r *Commands) ApplyUses(ctx context.Context, subject string, batch []UseDelivery) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if subject == data.SubjectCommandUsed {
		batch = entutil.WithBatchIDs(batch, func(event *data.CommandUsedDTO) *string { return &event.BatchID })
	}
	w := entutil.OrderedWriter[data.CommandUsedDTO]{Write: r.persistUses, Invalid: errInvalidUse, Reject: r.rejectUse}
	return w.Apply(ctx, subject, batch)
}

func (r *Commands) rejectUse(subject string, seq uint64, err error) {
	r.log.Warn("dropping invalid command use", zap.String("subject", subject), zap.Uint64("sequence", seq), zap.Error(err))
}

func (r *Commands) persistUses(ctx context.Context, subject string, batch []UseDelivery) error {
	var landed []commandUseBatch
	check := false
	err := db.RetryTx(ctx, func(ctx context.Context) error {
		landed = nil
		return db.WithExec(ctx, func(ctx context.Context) error {
			return db.WithTx(ctx, r.client, func(tx *ent.Tx) error {
				o := useOffset{tx}
				offset := entutil.Offset{Subject: subject, Lock: o.lock, Advance: o.advance}
				return entutil.ApplyOrdered(ctx, offset, batch, func(events []data.CommandUsedDTO) error {
					var err error
					landed, err = orderedRollups(ctx, tx, subject, events)
					if err != nil {
						return err
					}
					return applyUses(ctx, tx, landed, &check)
				})
			})
		})
	}, errUseCheck)
	if errors.Is(err, errUseOverflow) || errors.Is(err, errUsePayload) {
		return errors.Join(errInvalidUse, err)
	}
	if err == nil && len(landed) > 0 {
		r.afterUses(landed)
	}
	return err
}

func orderedRollups(ctx context.Context, tx *ent.Tx, subject string, events []data.CommandUsedDTO) ([]commandUseBatch, error) {
	items := make([]commandUseBatch, 0, len(events))
	for _, event := range events {
		item, err := readUse(subject, event)
		if err != nil {
			return nil, errors.Join(errInvalidUse, err)
		}
		items = append(items, item)
	}
	if subject != data.SubjectCommandUsed {
		return collapseUses(items)
	}
	fresh, err := unseenUses(ctx, tx, items)
	if err != nil {
		return nil, err
	}
	return collapseUses(fresh)
}

func readUse(subject string, event data.CommandUsedDTO) (commandUseBatch, error) {
	b := commandUseBatch{id: event.BatchID, userID: event.UserID, commandID: event.CommandID, name: tmpl.NormalizeName(event.Name), count: event.Count}
	if !b.matchesSubject(subject) {
		return b, errInvalidUse
	}
	if b.count == 0 {
		b.count = 1
	}
	return b, b.validate()
}

func (b commandUseBatch) matchesSubject(subject string) bool {
	if subject == data.SubjectCommandUsed {
		return b.commandID == 0
	}
	return b.commandID > 0 && data.CommandUseSubject(b.userID) == subject
}
