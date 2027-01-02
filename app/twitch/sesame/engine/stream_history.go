// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"

	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
)

type StreamChange struct {
	BroadcasterID    uint64
	AccountCreatedAt int64
	Live             bool
	AtMs             int64
}

type StreamHistory interface {
	RecordStream(context.Context, StreamChange) error
}

func (l *LoyaltyRPC) RecordStream(ctx context.Context, change StreamChange) error {
	req := loyaltyrpc.StreamRecordRequest{UserID: fmtID(change.BroadcasterID), AccountCreatedAt: change.AccountCreatedAt, Live: change.Live, AtMs: change.AtMs}
	_, err := requestLoyalty[loyaltyrpc.StreamRecorded](ctx, l, loyaltyrpc.VerbStreamRecord, req)
	return err
}

func (s *ValkeyLoyaltyStore) RecordStream(ctx context.Context, change StreamChange) error {
	return s.rpc.RecordStream(ctx, change)
}
