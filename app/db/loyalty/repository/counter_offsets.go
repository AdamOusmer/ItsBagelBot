// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/counteroffset"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/tmpl"

	entsql "entgo.io/ent/dialect/sql"
	"go.uber.org/zap"
)

const (
	counterMaxBumps   = 4096
	counterSQLTimeout = 30 * time.Second
)

type CounterDelivery struct {
	Sequence  uint64
	Event     data.CounterBumpedDTO
	Malformed bool
}

type counterItem struct {
	sequence uint64
	event    data.CounterBumpedDTO
	skip     bool
}

func (r *Loyalty) ApplyCounters(ctx context.Context, subject string, batch []CounterDelivery) error {
	ctx, cancel := context.WithTimeout(ctx, counterSQLTimeout)
	defer cancel()
	return r.applyCounterItems(ctx, subject, r.screenCounters(subject, batch))
}

func (r *Loyalty) screenCounters(subject string, batch []CounterDelivery) []counterItem {
	items := make([]counterItem, len(batch))
	for i, delivery := range batch {
		event := normalizedCounterEvent(delivery.Event)
		err := validateCounterEvent(event)
		if err != nil {
			r.warnDroppedCounter(subject, delivery.Sequence, err)
		}
		items[i] = counterItem{sequence: delivery.Sequence, event: event, skip: delivery.Malformed || err != nil}
	}
	return items
}

func (r *Loyalty) applyCounterItems(ctx context.Context, subject string, items []counterItem) error {
	err := r.persistCounterItems(ctx, subject, items)
	if !errors.Is(err, ErrInvalidInput) || ctx.Err() != nil {
		return err
	}
	if len(items) == 1 {
		r.warnDroppedCounter(subject, items[0].sequence, err)
		items[0].skip = true
		return r.persistCounterItems(ctx, subject, items)
	}
	middle := len(items) / 2
	if err := r.applyCounterItems(ctx, subject, items[:middle]); err != nil {
		return err
	}
	return r.applyCounterItems(ctx, subject, items[middle:])
}

func (r *Loyalty) warnDroppedCounter(subject string, sequence uint64, err error) {
	if r.log == nil {
		return
	}
	r.log.Warn("loyalty: dropping invalid counter batch", zap.String("subject", subject), zap.Uint64("sequence", sequence), zap.Error(err))
}

func lockCounterOffset(ctx context.Context, tx *ent.Tx, subject string) (uint64, error) {
	err := tx.CounterOffset.Create().
		SetID(subject).
		SetLastSeq(0).
		SetUpdatedAt(time.Now().Unix()).
		OnConflict(entsql.DoNothing()).
		Exec(ctx)
	if err := skippedConflict(err); err != nil {
		return 0, err
	}
	query := tx.CounterOffset.Query().Where(counteroffset.IDEQ(subject))
	rows, err := readLocked(ctx, query.Clone().ForUpdate().All, query.All)
	if err != nil {
		return 0, err
	}
	return rows[0].LastSeq, nil
}

func advanceCounterOffset(ctx context.Context, tx *ent.Tx, subject string, sequence uint64) error {
	return tx.CounterOffset.Update().
		Where(counteroffset.IDEQ(subject)).
		SetLastSeq(sequence).
		SetUpdatedAt(time.Now().Unix()).
		Exec(ctx)
}

func normalizedCounterEvent(event data.CounterBumpedDTO) data.CounterBumpedDTO {
	event.Bumps = append([]data.CounterBumpEntry(nil), event.Bumps...)
	for i := range event.Bumps {
		bump := &event.Bumps[i]
		bump.Name = tmpl.NormalizeName(bump.Name)
		if bump.Scope == "" {
			bump.Scope = data.CounterScopeChannel
		}
	}
	return event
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
	if viewerScoped(bump.Scope) && bump.ViewerID == 0 {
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
