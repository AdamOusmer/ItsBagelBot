// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"fmt"
	"time"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/counteroffset"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/entutil"
	"ItsBagelBot/pkg/tmpl"

	entsql "entgo.io/ent/dialect/sql"
	"go.uber.org/zap"
)

const (
	counterMaxBumps   = 4096
	counterSQLTimeout = 30 * time.Second
)

type CounterDelivery = entutil.Delivery[data.CounterBumpedDTO]

func (r *Loyalty) ApplyCounters(ctx context.Context, subject string, batch []CounterDelivery) error {
	ctx, cancel := context.WithTimeout(ctx, counterSQLTimeout)
	defer cancel()
	writer := entutil.OrderedWriter[data.CounterBumpedDTO]{Write: r.persistCounterItems, Invalid: ErrInvalidInput, Reject: r.warnDroppedCounter}
	return writer.Apply(ctx, subject, r.screenCounters(subject, batch))
}

func (r *Loyalty) screenCounters(subject string, batch []CounterDelivery) []CounterDelivery {
	items := make([]CounterDelivery, len(batch))
	for i, delivery := range batch {
		event, err := screenCounterEvent(subject, delivery.Event)
		if err != nil {
			r.warnDroppedCounter(subject, delivery.Sequence, err)
		}
		items[i] = CounterDelivery{StreamCreated: delivery.StreamCreated, Sequence: delivery.Sequence, Event: event, Malformed: delivery.Malformed || err != nil}
	}
	return items
}

func (r *Loyalty) warnDroppedCounter(subject string, sequence uint64, err error) {
	if r.log == nil {
		return
	}
	r.log.Warn("loyalty: dropping invalid ordered batch", zap.String("subject", subject), zap.Uint64("sequence", sequence), zap.Error(err))
}

type offsetStore struct{ tx *ent.Tx }

func (o offsetStore) lock(ctx context.Context, subject string) (entutil.Position, error) {
	read := func(ctx context.Context) (*ent.CounterOffset, error) {
		return o.tx.CounterOffset.Query().Where(counteroffset.IDEQ(subject), entutil.ForUpdate).Only(ctx)
	}
	row, err := entutil.LockOrCreate(ctx, read, ent.IsNotFound, func(ctx context.Context) error {
		return o.tx.CounterOffset.Create().SetID(subject).SetLastSeq(0).SetUpdatedAt(time.Now().Unix()).OnConflict(entsql.DoNothing()).Exec(ctx)
	})
	if err != nil {
		return entutil.Position{}, err
	}
	return entutil.Position{UpdatedAt: row.UpdatedAt, Sequence: row.LastSeq, StreamCreated: row.StreamCreated}, nil
}

func (o offsetStore) advance(ctx context.Context, subject string, position entutil.Position, now int64) error {
	return o.tx.CounterOffset.Update().Where(counteroffset.IDEQ(subject)).
		SetLastSeq(position.Sequence).SetStreamCreated(position.StreamCreated).SetUpdatedAt(now).Exec(ctx)
}

func screenCounterEvent(subject string, event data.CounterBumpedDTO) (data.CounterBumpedDTO, error) {
	if event.Channels != nil {
		return event, event.ValidatePartition(subject)
	}
	event.Bumps = append([]data.CounterBumpEntry(nil), event.Bumps...)
	for i := range event.Bumps {
		bump := &event.Bumps[i]
		bump.Name = tmpl.NormalizeName(bump.Name)
		if bump.Scope == "" {
			bump.Scope = data.CounterScopeChannel
		}
	}
	return event, validateCounterEvent(event)
}

func validateCounterEvent(dto data.CounterBumpedDTO) error {
	if len(dto.Bumps) == 0 || len(dto.Bumps) > counterMaxBumps {
		return fmt.Errorf("%w: counter batch size", ErrInvalidInput)
	}
	sums := make(map[bumpKey]int64, len(dto.Bumps))
	for _, bump := range dto.Bumps {
		key, err := validatedCounterTarget(dto.UserID, bump)
		if err != nil {
			return err
		}
		delta, err := addCounterDelta(sums[key], bump.Delta)
		if err != nil {
			return err
		}
		sums[key] = delta
	}
	return nil
}

func validatedCounterTarget(userID uint64, bump data.CounterBumpEntry) (bumpKey, error) {
	name := bump.Name
	if !usableCounterName(name) {
		return bumpKey{}, fmt.Errorf("%w: counter name", ErrInvalidInput)
	}
	scope, err := ValidScope(bump.Scope)
	if err != nil {
		return bumpKey{}, err
	}
	bump.Scope = scope
	if err := validateCounterNamespace(userID, bump); err != nil {
		return bumpKey{}, err
	}
	if data.SystemCounter(name) && bump.Delta < 0 {
		return bumpKey{}, fmt.Errorf("%w: negative system counter delta", ErrInvalidInput)
	}
	key, _ := scopeKey(userID, name, bump)
	return key, nil
}

func validateCounterNamespace(userID uint64, bump data.CounterBumpEntry) error {
	if (userID == 0) != (bump.Scope == data.CounterScopeBot) {
		return fmt.Errorf("%w: counter namespace or viewer", ErrInvalidInput)
	}
	if data.CounterScope(bump.Scope).ViewerScoped() && bump.ViewerID == 0 {
		return fmt.Errorf("%w: counter namespace or viewer", ErrInvalidInput)
	}
	return nil
}

func addCounterDelta(current, delta int64) (int64, error) {
	if err := validateBatchDelta(current, delta); err != nil {
		return 0, fmt.Errorf("%w: counter delta exceeds signed range", ErrInvalidInput)
	}
	return current + delta, nil
}
