// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"errors"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/internal/watchtime"
	"ItsBagelBot/pkg/db"
)

type watchOperation struct {
	exists    bool
	completed bool
}

func (p watchPosting) operation(ctx context.Context, client *ent.WatchOperationClient) (watchOperation, error) {
	row, err := client.Get(ctx, watchtime.OperationID(p.award))
	if ent.IsNotFound(err) {
		return watchOperation{}, nil
	}
	if err != nil {
		return watchOperation{}, err
	}
	if row.PayloadHash != p.hash {
		return watchOperation{}, errors.New("watch operation payload mismatch")
	}
	return watchOperation{exists: true, completed: row.Completed != 0}, nil
}

type watchChunk struct {
	posting watchPosting
	viewers []watchViewer
	final   bool
}

func (r *Loyalty) applyWatchAward(ctx context.Context, posting watchPosting) error {
	operation, err := db.WithQuery(ctx, func(ctx context.Context) (watchOperation, error) {
		return posting.operation(ctx, r.client.WatchOperation)
	})
	if err != nil || operation.completed {
		return err
	}
	viewers := watchViewers(posting.award)
	for len(viewers) > 0 {
		n := watchChunkSize(viewers)
		chunk := watchChunk{posting: posting, viewers: viewers[:n], final: n == len(viewers)}
		done, err := r.retryWatchChunk(ctx, chunk)
		if err != nil || done {
			return err
		}
		viewers = viewers[n:]
	}
	return nil
}

func (r *Loyalty) retryWatchChunk(ctx context.Context, chunk watchChunk) (bool, error) {
	var done bool
	err := retryTx(ctx, func(ctx context.Context) error {
		return db.WithExec(ctx, func(ctx context.Context) error {
			var err error
			done, err = r.commitWatchChunk(ctx, chunk)
			return err
		})
	})
	return done, err
}

func (r *Loyalty) commitWatchChunk(ctx context.Context, chunk watchChunk) (bool, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	open, err := r.watchWindowOpen(ctx, tx, chunk.posting.award)
	if err != nil {
		return false, err
	}
	if !open {
		return true, chunk.posting.refused(ctx, tx)
	}
	admission, err := r.admitWatchAward(ctx, tx, chunk.posting.award)
	if err != nil {
		return false, err
	}
	if !admission.allowed {
		return true, chunk.posting.commitRefused(ctx, tx)
	}
	return r.commitAdmittedWatchChunk(ctx, tx, chunk, admission)
}

func (r *Loyalty) commitAdmittedWatchChunk(ctx context.Context, tx *ent.Tx, chunk watchChunk, admission watchAdmission) (bool, error) {
	result, err := r.applyWatchChunk(ctx, tx, chunk)
	if err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	userID := chunk.posting.award.UserID
	if admission.replaced {
		r.publishAccountChange(userID)
	}
	if len(result.viewers) > 0 {
		r.publishBalanceChange(userID, result.viewers...)
	}
	return result.done, nil
}

type watchChunkResult struct {
	done    bool
	viewers []uint64
}

func (r *Loyalty) applyWatchChunk(ctx context.Context, tx *ent.Tx, chunk watchChunk) (watchChunkResult, error) {
	posting := chunk.posting
	completed, err := r.prepareWatchOperation(ctx, tx, posting)
	if err != nil || completed {
		return watchChunkResult{done: true}, err
	}
	admitted, err := r.postWatchChunk(ctx, tx, posting, chunk.viewers)
	if err != nil {
		return watchChunkResult{}, err
	}
	result := watchChunkResult{done: chunk.final, viewers: make([]uint64, 0, len(admitted))}
	for _, viewer := range admitted {
		result.viewers = append(result.viewers, viewer.entry.ViewerID)
	}
	if !chunk.final {
		return result, nil
	}
	return result, posting.complete(ctx, tx)
}

func (p watchPosting) commitRefused(ctx context.Context, tx *ent.Tx) error {
	operation, err := p.operation(ctx, tx.WatchOperation)
	if err != nil {
		return err
	}
	if !operation.exists {
		return tx.Commit()
	}
	if err := p.complete(ctx, tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (p watchPosting) complete(ctx context.Context, tx *ent.Tx) error {
	return tx.WatchOperation.UpdateOneID(watchtime.OperationID(p.award)).SetCompleted(1).Exec(ctx)
}

func (r *Loyalty) prepareWatchOperation(ctx context.Context, tx *ent.Tx, posting watchPosting) (bool, error) {
	operation, err := posting.operation(ctx, tx.WatchOperation)
	if err != nil || operation.exists {
		return operation.completed, err
	}
	return false, r.startWatchOperation(ctx, tx, posting)
}

func (r *Loyalty) startWatchOperation(ctx context.Context, tx *ent.Tx, posting watchPosting) error {
	if err := r.preflightWatchBalances(ctx, tx, posting); err != nil {
		return err
	}
	a := posting.award
	return tx.WatchOperation.Create().SetID(watchtime.OperationID(a)).SetPayloadHash(posting.hash).SetUserID(a.UserID).SetCreatedAt(posting.postedAt.Unix()).SetWindowStartedAtMs(watchtime.WindowStartUnixMilli(a)).SetCompleted(0).Exec(ctx)
}

func (p watchPosting) refused(ctx context.Context, tx *ent.Tx) error {
	operation, err := p.operation(ctx, tx.WatchOperation)
	if err != nil {
		return err
	}
	if operation.exists && !operation.completed {
		return errors.New("watch window finalized during incomplete award")
	}
	return nil
}
