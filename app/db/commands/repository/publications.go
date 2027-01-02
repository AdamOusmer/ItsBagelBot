// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"errors"
	"math"
	"strconv"
	"sync"
	"time"

	"ItsBagelBot/app/db/commands/ent"
	"ItsBagelBot/app/db/commands/ent/commandpublication"
	"ItsBagelBot/app/db/commands/ent/commandwatermark"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/db"
	"ItsBagelBot/pkg/entutil"
	"go.uber.org/zap"
)

const (
	publicationLease   = 10 * time.Second
	publicationTimeout = 3 * time.Second
)

func queueChange(ctx context.Context, tx *ent.Tx, change data.CommandChangedDTO) error {
	_, err := storeChange(ctx, tx, change)
	return err
}

func storeChange(ctx context.Context, tx *ent.Tx, change data.CommandChangedDTO) (int, error) {
	payload, err := codec.Marshal(change)
	if err != nil {
		return 0, err
	}
	row, err := tx.CommandPublication.Create().SetPayload(payload).Save(ctx)
	if err != nil {
		return 0, err
	}
	update := tx.CommandWatermark.UpdateOneID(change.UserID).SetPosition(row.ID)
	if !change.Deleted && change.AccountCreatedAt > 0 {
		update.Where(commandwatermark.RetiredThroughLT(change.AccountCreatedAt))
	}
	if err := update.Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return 0, ErrCommandConflict
		}
		return 0, err
	}
	return row.ID, nil
}

func (r *Commands) StartPublications(ctx context.Context, call MoveCall) {
	r.deliveryMu.Lock()
	defer r.deliveryMu.Unlock()
	if r.deliveryStopped || r.deliveryDone != nil {
		return
	}
	r.moveCall = call
	ctx, r.cancelDelivery = context.WithCancel(ctx)
	r.deliveryDone = make(chan struct{})
	r.changesReady = make(chan struct{}, 1)
	go r.runPublications(ctx)
}

func (r *Commands) runPublications(ctx context.Context) {
	defer close(r.deliveryDone)
	var workers sync.WaitGroup
	workers.Go(func() { pollDelivery(ctx, r.changesReady, r.drainChanges) })
	workers.Go(func() { pollDelivery(ctx, nil, r.recoverDirtyUses) })
	workers.Go(func() { pollDelivery(ctx, nil, r.retryMoves) })
	workers.Wait()
}

func pollDelivery(ctx context.Context, ready <-chan struct{}, work func(context.Context)) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-ready:
		}
		work(ctx)
	}
}

func (r *Commands) stopDelivery(ctx context.Context) error {
	r.deliveryMu.Lock()
	r.deliveryStopped = true
	r.deliveryMu.Unlock()
	if r.cancelDelivery != nil {
		r.cancelDelivery()
		select {
		case <-r.deliveryDone:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if err := r.deliveryGate.Acquire(ctx, math.MaxInt64); err != nil {
		return err
	}
	defer r.deliveryGate.Release(math.MaxInt64)
	return r.deliverAvailable(ctx)
}

func (r *Commands) beginDrain() bool {
	r.deliveryMu.Lock()
	defer r.deliveryMu.Unlock()
	return !r.deliveryStopped && r.deliveryGate.TryAcquire(1)
}

func (r *Commands) dispatchChanges(ctx context.Context) {
	r.deliveryMu.Lock()
	ready := r.changesReady
	r.deliveryMu.Unlock()
	if ready == nil {
		r.drainChanges(ctx)
		return
	}
	select {
	case ready <- struct{}{}:
	default:
	}
}

func (r *Commands) drainChanges(ctx context.Context) {
	if !r.draining.TryLock() {
		return
	}
	defer r.draining.Unlock()
	if !r.beginDrain() {
		return
	}
	defer r.deliveryGate.Release(1)
	ctx, cancel := context.WithTimeout(ctx, publicationTimeout)
	defer cancel()
	if err := r.deliverAvailable(ctx); err != nil {
		r.log.Warn("command changes pending delivery", zap.Error(err))
	}
}

func (r *Commands) deliverAvailable(ctx context.Context) error {
	for {
		n, err := r.publishChanges(ctx, 0)
		if err != nil || n < flushMaxSize {
			return err
		}
	}
}

var invalidPublication = errors.New("invalid command publication")

type commandPublication struct {
	future bus.PublishFuture
	err    error
}

func (p commandPublication) await(ctx context.Context) error {
	if p.err != nil {
		return p.err
	}
	return p.future.Await(ctx)
}

func (r *Commands) beginPublication(ctx context.Context, id string, payload []byte) commandPublication {
	event := bus.Publication{Subject: data.SubjectCommandChanged, ID: id, Payload: payload}
	future, err := bus.BeginConfirmed(ctx, r.pub, event)
	return commandPublication{future: future, err: err}
}

func (r *Commands) beginChange(ctx context.Context, row *ent.CommandPublication) commandPublication {
	var change map[string]codec.NoCopyRawMessage
	if err := codec.Unmarshal(row.Payload, &change); err != nil {
		return commandPublication{err: errors.Join(invalidPublication, err)}
	}
	if change["user_id"] == nil || change["command_id"] == nil {
		return commandPublication{err: invalidPublication}
	}
	id := strconv.Itoa(row.ID)
	change["change_id"] = codec.NoCopyRawMessage(id)
	payload, err := codec.Marshal(change)
	if err != nil {
		return commandPublication{err: errors.Join(invalidPublication, err)}
	}
	return r.beginPublication(ctx, "command-change:"+id, payload)
}

func beginCommandBatch[T any](ctx context.Context, rows []T, begin func(context.Context, T) commandPublication) []commandPublication {
	pending := make([]commandPublication, 0, len(rows))
	for _, row := range rows {
		if ctx.Err() != nil {
			break
		}
		pending = append(pending, begin(ctx, row))
	}
	return pending
}

type publicationClaim struct {
	until                   int64
	rows                    []*ent.CommandPublication
	sent, quarantine, retry []int
}

func claimChanges(ctx context.Context, tx *ent.Tx, id int) (publicationClaim, error) {
	now := time.Now()
	query := tx.CommandPublication.Query().Where(commandpublication.LeaseUntilLTE(now.UnixNano()), entutil.SkipLocked)
	if id > 0 {
		query.Where(commandpublication.IDEQ(id))
	}
	rows, err := query.Order(ent.Asc(commandpublication.FieldID)).Limit(flushMaxSize).All(ctx)
	if err != nil || len(rows) == 0 {
		return publicationClaim{}, err
	}
	claim := publicationClaim{until: now.Add(publicationLease).UnixNano(), rows: rows}
	ids := make([]int, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	err = tx.CommandPublication.Update().Where(commandpublication.IDIn(ids...)).SetLeaseUntil(claim.until).Exec(ctx)
	return claim, err
}

func (r *Commands) publishChanges(ctx context.Context, id int) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, publicationTimeout)
	defer cancel()
	claim, err := db.WithQuery(ctx, func(ctx context.Context) (publicationClaim, error) {
		return db.RetryWithTxResult(ctx, r.client, func(tx *ent.Tx) (publicationClaim, error) { return claimChanges(ctx, tx, id) })
	})
	if err != nil || len(claim.rows) == 0 {
		return 0, err
	}
	for i, publication := range beginCommandBatch(ctx, claim.rows, r.beginChange) {
		claim.record(r.log, claim.rows[i].ID, publication.await(ctx))
	}
	err = settlePublications(ctx, func(ctx context.Context) error {
		return db.RetryWithTx(ctx, r.client, func(tx *ent.Tx) error { return claim.settle(ctx, tx) })
	})
	return len(claim.rows), err
}

func settlePublications(ctx context.Context, write func(context.Context) error) error {
	ackCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()
	return db.WithExec(ackCtx, write)
}

func (c *publicationClaim) record(log *zap.Logger, id int, err error) {
	switch {
	case err == nil:
		c.sent = append(c.sent, id)
	case errors.Is(err, invalidPublication):
		c.quarantine = append(c.quarantine, id)
		log.Error("quarantined invalid command change", zap.Int("change_id", id), zap.Error(err))
	default:
		c.retry = append(c.retry, id)
		log.Warn("command change pending delivery", zap.Int("change_id", id), zap.Error(err))
	}
}

func (c *publicationClaim) settle(ctx context.Context, tx *ent.Tx) error {
	if err := c.acknowledge(ctx, tx); err != nil {
		return err
	}
	if err := c.reschedule(ctx, tx, c.quarantine, math.MaxInt64); err != nil {
		return err
	}
	if err := c.reschedule(ctx, tx, c.retry, time.Now().Add(time.Second).UnixNano()); err != nil {
		return err
	}
	remaining := c.rows[len(c.sent)+len(c.retry)+len(c.quarantine):]
	ids := make([]int, len(remaining))
	for i, row := range remaining {
		ids[i] = row.ID
	}
	return c.reschedule(ctx, tx, ids, 0)
}

func (c *publicationClaim) acknowledge(ctx context.Context, tx *ent.Tx) error {
	if len(c.sent) == 0 {
		return nil
	}
	_, err := tx.CommandPublication.Delete().Where(commandpublication.LeaseUntilEQ(c.until), commandpublication.IDIn(c.sent...)).Exec(ctx)
	return err
}

func (c *publicationClaim) reschedule(ctx context.Context, tx *ent.Tx, ids []int, until int64) error {
	if len(ids) == 0 {
		return nil
	}
	return tx.CommandPublication.Update().Where(commandpublication.LeaseUntilEQ(c.until), commandpublication.IDIn(ids...)).SetLeaseUntil(until).Exec(ctx)
}

func (r *Commands) afterEdits(ctx context.Context, landed []commandEdit) {
	for _, userID := range distinctUsers(commandKeys(landed)) {
		r.Invalidate(userID)
	}
	r.dispatchChanges(ctx)
}
