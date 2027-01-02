// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"context"
	"errors"
	"time"

	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/internal/domain/trial"

	"github.com/google/uuid"

	"go.uber.org/zap"
)

const batchStateTTL = 2 * time.Minute

const errBatchBusy expectedNackError = "ordered output batch is already owned by another worker"

var (
	errBatchStoreUnavailable = errors.New("outgress batch store unavailable")
	errNestedBatch           = errors.New("nested outgress batch")
)

type BatchStore interface {
	Acquire(context.Context, BatchLease, time.Duration) (bool, error)
	Next(context.Context, string) (int, error)
	SaveNext(context.Context, BatchLease, int, time.Duration) error
	Release(context.Context, BatchLease) error
}

type BatchLease struct {
	ID    string
	Owner string
}

func (w *Worker) processBatch(ctx context.Context, batch *outgress.Batch, broadcasterID, owner string) error {
	lease, proceed, err := w.acquireBatch(ctx, batch, owner)
	if err != nil || !proceed {
		return err
	}

	runErr := w.resumeBatch(ctx, batch, broadcasterID, lease)
	w.releaseBatch(lease)
	return runErr
}

func (w *Worker) acquireBatch(ctx context.Context, batch *outgress.Batch, owner string) (BatchLease, bool, error) {
	if !batch.Valid() {
		w.log.Error("dropping malformed outgress batch")
		return BatchLease{}, false, nil
	}
	if w.batch == nil {
		return BatchLease{}, false, errBatchStoreUnavailable
	}

	lease := BatchLease{ID: batch.ID, Owner: owner + ":" + uuid.NewString()}
	acquired, err := w.batch.Acquire(ctx, lease, batchStateTTL)
	if err != nil {
		return BatchLease{}, false, err
	}
	if !acquired {
		return BatchLease{}, false, errBatchBusy
	}
	return lease, true, nil
}

func (w *Worker) resumeBatch(ctx context.Context, batch *outgress.Batch, broadcasterID string, lease BatchLease) error {
	next, err := w.batch.Next(ctx, batch.ID)
	if err != nil {
		return err
	}
	if next >= len(batch.Items) {
		return nil
	}
	return runBatchItems(batch.Items, next,
		func(next int) error { return w.batch.SaveNext(ctx, lease, next, batchStateTTL) },
		func(item outgress.Message) error { return w.processBatchItem(ctx, item, broadcasterID) },
	)
}

func (w *Worker) processBatchItem(ctx context.Context, item outgress.Message, broadcasterID string) error {
	if item.Origin == trial.Origin {
		w.logTrialBlocked(&item)
		return nil
	}
	if item.Type == outgress.TypeBatch {
		return errNestedBatch
	}
	if item.BroadcasterID == "" {
		item.BroadcasterID = broadcasterID
	}
	return w.processPayload(ctx, &item)
}

func (w *Worker) releaseBatch(lease BatchLease) {
	releaseCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := w.batch.Release(releaseCtx, lease); err != nil {
		w.log.Warn("failed to release outgress batch lock", zap.String("batch_id", lease.ID), zap.Error(err))
	}
}

func runBatchItems(items []outgress.Message, start int, saveNext func(int) error, execute func(outgress.Message) error) error {
	for i := max(start, 0); i < len(items); i++ {
		run := runClaimedItem
		if retriesSafely(items[i].Type) {
			run = runRetriedItem
		}
		if err := run(items[i], i+1, saveNext, execute); err != nil {
			return err
		}
	}
	return nil
}

func retriesSafely(itemType string) bool {
	switch itemType {
	case outgress.TypeRedemptionUpdate, outgress.TypeRewardUpdate, outgress.TypeRewardRestore,
		outgress.TypePollEnd, outgress.TypePredictionEnd, outgress.TypeRaidCancel,
		outgress.TypeBan, outgress.TypeTimeout, outgress.TypeUnban, outgress.TypeUnbanResolve, outgress.TypeDelete,
		outgress.TypeModAdd, outgress.TypeModRemove, outgress.TypeVIPAdd, outgress.TypeVIPRemove,
		outgress.TypeShieldMode, outgress.TypeChatSettings, outgress.TypeBrandedContent, outgress.TypeChannelUpdate:
		return true
	}
	return false
}

func runClaimedItem(item outgress.Message, next int, saveNext func(int) error, execute func(outgress.Message) error) error {
	if err := saveNext(next); err != nil {
		return err
	}
	return execute(item)
}

// Only for items that are harmless to send twice, like a value set again or a settled redemption: the checkpoint waits for the outcome, so a failure sends them again.
func runRetriedItem(item outgress.Message, next int, saveNext func(int) error, execute func(outgress.Message) error) error {
	if err := execute(item); err != nil {
		return err
	}
	return saveNext(next)
}
