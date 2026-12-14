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
	"ItsBagelBot/app/db/loyalty/ent/earnedreceipt"
	"ItsBagelBot/internal/domain/event/data"
)

func unseenEarnings(ctx context.Context, tx *ent.Tx, subject string, events []data.LoyaltyEarnedDTO) ([]data.LoyaltyEarnedDTO, error) {
	if subject != data.SubjectLoyaltyEarned {
		return events, nil
	}
	ids, err := legacyEarnIDs(events)
	if err != nil {
		return nil, err
	}
	prior, err := tx.EarnedReceipt.Query().Where(earnedreceipt.IDIn(ids...)).IDs(ctx)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(ids))
	for _, id := range prior {
		seen[id] = struct{}{}
	}
	unseen := events[:0]
	for i, id := range ids {
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		unseen = append(unseen, events[i])
	}
	return unseen, nil
}

func legacyEarnIDs(events []data.LoyaltyEarnedDTO) ([]string, error) {
	ids := make([]string, len(events))
	for i, event := range events {
		if event.BatchID == "" {
			return nil, fmt.Errorf("%w: missing legacy batch ID", ErrInvalidInput)
		}
		digest := sha256.Sum256([]byte(event.BatchID))
		ids[i] = hex.EncodeToString(digest[:])
	}
	return ids, nil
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
