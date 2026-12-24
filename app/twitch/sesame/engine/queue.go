// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"time"

	"ItsBagelBot/pkg/playqueue"
)

type QueueStore interface {
	Open(ctx context.Context, channel uint64, opening playqueue.Opening) error
	Close(ctx context.Context, channel uint64, at time.Time) error
	StartStream(ctx context.Context, channel uint64) error
	State(ctx context.Context, channel uint64) (playqueue.State, error)
	Spot(ctx context.Context, channel uint64, viewer playqueue.ViewerID) (playqueue.Spot, error)
	Snapshot(ctx context.Context, channel uint64, limit int) (playqueue.Snapshot, error)
	Find(ctx context.Context, channel uint64, target string) (playqueue.Entry, bool, error)
	Join(ctx context.Context, channel uint64, request playqueue.JoinRequest) (playqueue.JoinResult, error)
	Boost(ctx context.Context, channel uint64, request playqueue.BoostRequest) (playqueue.BoostResult, error)
	Next(ctx context.Context, channel uint64, call playqueue.Call) (playqueue.Called, error)
	Pick(ctx context.Context, channel uint64, now time.Time, viewers ...playqueue.ViewerID) (playqueue.Called, error)
	Remove(ctx context.Context, channel uint64, now time.Time, viewers ...playqueue.ViewerID) (bool, error)
	Move(ctx context.Context, channel uint64, viewer playqueue.ViewerID, spot int64) (int64, error)
	Shuffle(ctx context.Context, channel uint64) (int64, error)
	Clear(ctx context.Context, channel uint64) error
}
