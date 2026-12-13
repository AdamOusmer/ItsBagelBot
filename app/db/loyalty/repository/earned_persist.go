// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"slices"
	"time"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/db"
)

type earnedOperation struct {
	event    data.LoyaltyEarnedDTO
	identity string
	digest   string
}

func (r *Loyalty) ApplyEarned(ctx context.Context, dto data.LoyaltyEarnedDTO) error {
	if dto.BatchID == "" || dto.UserID == 0 {
		return fmt.Errorf("%w: earned identity", ErrInvalidInput)
	}
	ctx, cancel := context.WithTimeout(ctx, flushTimeout)
	defer cancel()
	body, err := codec.Marshal(dto)
	if err != nil {
		return err
	}
	identity := sha256.Sum256([]byte(dto.BatchID))
	digest := sha256.Sum256(body)
	operation := earnedOperation{event: dto, identity: hex.EncodeToString(identity[:]), digest: hex.EncodeToString(digest[:])}
	err = r.persistEarned(ctx, operation)
	if err == nil {
		r.publishEarned(dto.UserID, dto.Entries)
	}
	return err
}

func (r *Loyalty) persistEarned(ctx context.Context, operation earnedOperation) error {
	return db.WithExec(ctx, func(ctx context.Context) error {
		return retryTx(ctx, func(ctx context.Context) error { return r.commitEarned(ctx, operation) })
	})
}

func (r *Loyalty) commitEarned(ctx context.Context, operation earnedOperation) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := r.applyEarnedDelivery(ctx, tx, operation); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Loyalty) applyEarnedDelivery(ctx context.Context, tx *ent.Tx, operation earnedOperation) error {
	retired, err := lockCounterFences(ctx, tx, []uint64{operation.event.UserID})
	if err != nil {
		return err
	}
	added, err := r.recordEarnedReceipt(ctx, tx, operation)
	if err != nil {
		return err
	}
	if retired[operation.event.UserID] || !added {
		return nil
	}
	return r.writeEarnedTransaction(ctx, tx, operation.event)
}

func (r *Loyalty) recordEarnedReceipt(ctx context.Context, tx *ent.Tx, operation earnedOperation) (bool, error) {
	err := tx.EarnedReceipt.Create().SetID(operation.identity).SetPayloadHash(operation.digest).Exec(ctx)
	if !ent.IsConstraintError(err) {
		return err == nil, err
	}
	previous, err := tx.EarnedReceipt.Get(ctx, operation.identity)
	if err != nil {
		return false, err
	}
	if previous.PayloadHash != operation.digest {
		return false, fmt.Errorf("%w: earned batch payload mismatch", ErrInvalidInput)
	}
	return false, nil
}

type earnedWindow struct {
	user uint64
	sums map[balKey]*earnSum
}

func (r *Loyalty) writeEarnedTransaction(ctx context.Context, tx *ent.Tx, dto data.LoyaltyEarnedDTO) error {
	sums, err := collectEarned(dto)
	if err != nil {
		return err
	}
	window := earnedWindow{user: dto.UserID, sums: sums}
	ids := make([]uint64, 0, len(sums))
	for key := range sums {
		ids = append(ids, key.viewerID)
	}
	slices.Sort(ids)
	for chunk := range slices.Chunk(ids, upsertChunk) {
		if err := window.post(ctx, tx, chunk, time.Now()); err != nil {
			return err
		}
	}
	return nil
}

func collectEarned(dto data.LoyaltyEarnedDTO) (map[balKey]*earnSum, error) {
	window := &Loyalty{earnPend: map[balKey]*earnSum{}}
	for _, e := range dto.Entries {
		if !earnsAnything(e) {
			continue
		}
		key := balKey{dto.UserID, e.ViewerID}
		if old := window.earnPend[key]; old != nil && old.watchSeconds > math.MaxUint64-e.WatchSeconds {
			return nil, fmt.Errorf("%w: earned watch sum overflow", ErrInvalidInput)
		}
		window.foldEarn(key, e)
	}
	return window.earnPend, nil
}
