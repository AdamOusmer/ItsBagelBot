// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package entutil

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"ItsBagelBot/pkg/db"
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

func OffsetFields() []ent.Field {
	return []ent.Field{
		field.String("id").StorageKey("subject").MaxLen(128).Immutable(),
		field.Uint64("last_seq"),
		field.Int64("stream_created").Default(0),
		field.Int64("updated_at"),
	}
}

func ReadLocked[T any](ctx context.Context, locked, plain func(context.Context) (T, error)) (T, error) {
	rows, err := locked(ctx)
	if db.RowLocksUnsupported(err) {
		return plain(ctx)
	}
	return rows, err
}

func IgnoreSkippedInsert(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	return err
}

func LockOrCreate[T any](ctx context.Context, read func(context.Context) (T, error), missing func(error) bool, create func(context.Context) error) (T, error) {
	row, err := read(ctx)
	if !missing(err) {
		return row, err
	}
	if err := IgnoreSkippedInsert(create(ctx)); err != nil {
		var zero T
		return zero, err
	}
	return read(ctx)
}

type Position struct {
	UpdatedAt     int64
	Sequence      uint64
	StreamCreated int64
}

type Offset struct {
	Subject string
	Lock    func(context.Context, string) (Position, error)
	Advance func(context.Context, string, Position, int64) error
}

type Delivery[T any] struct {
	StoredAt      time.Time
	MessageID     string
	StreamCreated int64
	Sequence      uint64
	Event         T
	Malformed     bool
}

func WithBatchIDs[T any](batch []Delivery[T], key func(*T) *string) []Delivery[T] {
	out := slices.Clone(batch)
	for i := range out {
		id := key(&out[i].Event)
		if *id == "" {
			*id = out[i].MessageID
		}
	}
	return out
}

// Only use with one pinned consumer per subject; filtered stream sequences can have gaps.
func ApplyOrdered[T any](ctx context.Context, offset Offset, batch []Delivery[T], apply func([]T) error) error {
	if len(batch) == 0 {
		return nil
	}
	last, err := offset.position(ctx, batch[0].StreamCreated)
	if err != nil {
		return err
	}
	epoch := batch[0].StreamCreated
	events, highest, err := unseen(batch, last.Sequence)
	if err != nil || highest <= last.Sequence {
		return err
	}
	if len(events) > 0 {
		if err := apply(events); err != nil {
			return err
		}
	}
	return offset.Advance(ctx, offset.Subject, Position{Sequence: highest, StreamCreated: epoch}, time.Now().Unix())
}

func (offset Offset) position(ctx context.Context, epoch int64) (Position, error) {
	if offset.Subject == "" {
		return Position{}, errors.New("ordered delivery missing subject")
	}
	last, err := offset.Lock(ctx, offset.Subject)
	if err != nil {
		return Position{}, err
	}
	if last.precedesStream(epoch) {
		return Position{}, fmt.Errorf("unknown prior stream generation for %s, reconcile offset before resuming", offset.Subject)
	}
	if last.StreamCreated != 0 && last.StreamCreated != epoch {
		return Position{}, fmt.Errorf("stream replaced for %s, reconcile offset before resuming", offset.Subject)
	}
	return last, nil
}

func (p Position) precedesStream(epoch int64) bool {
	if p.StreamCreated != 0 || p.Sequence == 0 {
		return false
	}
	return epoch > 0 && p.UpdatedAt <= time.Unix(0, epoch).Unix()
}

func unseen[T any](batch []Delivery[T], last uint64) ([]T, uint64, error) {
	var previous uint64
	events := make([]T, 0, len(batch))
	for _, delivery := range batch {
		if delivery.StreamCreated != batch[0].StreamCreated {
			return nil, 0, errors.New("mixed stream generations")
		}
		if delivery.Sequence <= previous {
			return nil, 0, fmt.Errorf("invalid stream order %d after %d", delivery.Sequence, previous)
		}
		previous = delivery.Sequence
		if previous > last && !delivery.Malformed {
			events = append(events, delivery.Event)
		}
	}
	return events, previous, nil
}

type OrderedWriter[T any] struct {
	Write   func(context.Context, string, []Delivery[T]) error
	Invalid error
	Reject  func(string, uint64, error)
}

func (w OrderedWriter[T]) Apply(ctx context.Context, subject string, batch []Delivery[T]) error {
	if len(batch) == 0 {
		return nil
	}
	err := w.Write(ctx, subject, batch)
	if err == nil || !errors.Is(err, w.Invalid) {
		return err
	}
	if ctx.Err() != nil {
		return err
	}
	if len(batch) == 1 {
		w.Reject(subject, batch[0].Sequence, err)
		return w.Write(ctx, subject, []Delivery[T]{{Sequence: batch[0].Sequence, StreamCreated: batch[0].StreamCreated, Malformed: true}})
	}
	mid := len(batch) / 2
	if err := w.Apply(ctx, subject, batch[:mid]); err != nil {
		return err
	}
	return w.Apply(ctx, subject, batch[mid:])
}
