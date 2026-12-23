// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/accountfence"
	"ItsBagelBot/app/db/loyalty/ent/balance"
	"ItsBagelBot/app/db/loyalty/ent/counter"
	"ItsBagelBot/app/db/loyalty/ent/counterentry"
	"ItsBagelBot/app/db/loyalty/ent/freeze"
	"ItsBagelBot/app/db/loyalty/ent/freezebalance"
	"ItsBagelBot/app/db/loyalty/ent/snapshot"
	"ItsBagelBot/app/db/loyalty/ent/streamsession"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/watchtime"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/db"
	"ItsBagelBot/pkg/entutil"
)

func (r *Loyalty) fence(ctx context.Context, tx *ent.Tx, id uint64, instance int64) (loyaltyAccountState, error) {
	query := tx.AccountFence.Query().Where(accountfence.IDEQ(id))
	state, err := readExistingFence(ctx, query.Clone())
	if !ent.IsNotFound(err) {
		return state, err
	}
	err = tx.AccountFence.Create().SetID(id).SetAccountCreatedAt(instance).Exec(ctx)
	if ent.IsConstraintError(err) {
		return readExistingFence(ctx, query)
	}
	return loyaltyAccountState{instance: instance, created: err == nil}, err
}

func readExistingFence(ctx context.Context, query *ent.AccountFenceQuery) (loyaltyAccountState, error) {
	row, err := entutil.ReadLocked(ctx, query.Clone().ForUpdate().Only, query.Only)
	if err != nil {
		return loyaltyAccountState{}, err
	}
	return loyaltyAccountState{instance: row.AccountCreatedAt, deleted: row.Deleted != 0}, nil
}

func (r *Loyalty) ApplyWatchAward(ctx context.Context, a data.WatchAwardDTO) error {
	if err := watchtime.ValidateAward(a); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}
	body, err := codec.Marshal(a)
	if err != nil {
		return err
	}
	digest := sha256.Sum256(body)
	posting := watchPosting{award: a, postedAt: time.Now(), hash: hex.EncodeToString(digest[:])}
	return r.applyWatchAward(ctx, posting)
}

func (r *Loyalty) RestoreUser(ctx context.Context, id uint64, instance int64) error {
	if id == 0 || instance <= 0 {
		return nil
	}
	return r.changeAccount(ctx, id, func(ctx context.Context, tx *ent.Tx) (bool, error) {
		return r.restoreUser(ctx, tx, id, instance)
	})
}

func (r *Loyalty) restoreUser(ctx context.Context, tx *ent.Tx, id uint64, instance int64) (bool, error) {
	account, err := r.fence(ctx, tx, id, instance)
	if err != nil {
		return false, err
	}
	if instance <= account.instance {
		return false, nil
	}
	if err := r.replaceLoyaltyAccount(ctx, tx, loyaltyAccountReplacement{userID: id, prior: account.instance, next: instance}); err != nil {
		return false, err
	}
	return !account.created, nil
}

func (r *Loyalty) DeleteAccount(ctx context.Context, id uint64, instance int64) error {
	if id == 0 {
		return fmt.Errorf("%w: user_id", ErrInvalidInput)
	}
	return r.changeAccount(ctx, id, func(ctx context.Context, tx *ent.Tx) (bool, error) {
		return r.retireLoyaltyAccount(ctx, tx, id, instance)
	})
}

func (r *Loyalty) changeAccount(ctx context.Context, id uint64, change func(context.Context, *ent.Tx) (bool, error)) error {
	changed, err := db.RetryWithTxResult(ctx, r.client, func(tx *ent.Tx) (bool, error) {
		return change(ctx, tx)
	})
	if err == nil && changed {
		r.publishAccountChange(id)
	}
	return err
}

type watchAdmission struct {
	allowed  bool
	replaced bool
}

func (r *Loyalty) admitWatchAward(ctx context.Context, tx *ent.Tx, a data.WatchAwardDTO) (watchAdmission, error) {
	account, err := r.fence(ctx, tx, a.UserID, a.AccountCreatedAt)
	if err != nil {
		return watchAdmission{}, err
	}
	allowed, err := r.admitAccount(ctx, tx, loyaltyAccountReplacement{userID: a.UserID, prior: account.instance, next: a.AccountCreatedAt}, account.deleted)
	return watchAdmission{allowed: allowed, replaced: !account.created && a.AccountCreatedAt > account.instance}, err
}

func (r *Loyalty) watchWindowOpen(ctx context.Context, tx *ent.Tx, a data.WatchAwardDTO) (bool, error) {
	finalized, err := r.readWatchRetention(ctx, tx)
	if err != nil {
		return false, err
	}
	if finalized <= 0 {
		return true, nil
	}
	return watchtime.WindowStartUnixMilli(a) > finalized, nil
}

type loyaltyAccountState struct {
	instance int64
	deleted  bool
	created  bool
}

type loyaltyAccountReplacement struct {
	userID uint64
	prior  int64
	next   int64
}

func (r *Loyalty) admitAccount(ctx context.Context, tx *ent.Tx, incoming loyaltyAccountReplacement, deleted bool) (bool, error) {
	if incoming.next > incoming.prior {
		err := r.replaceLoyaltyAccount(ctx, tx, incoming)
		return err == nil, err
	}
	if deleted {
		return false, nil
	}
	return incoming.prior == incoming.next, nil
}

func (r *Loyalty) replaceLoyaltyAccount(ctx context.Context, tx *ent.Tx, replacement loyaltyAccountReplacement) error {
	if replacement.prior > 0 {
		if err := r.deleteLoyaltyRows(ctx, tx, replacement.userID); err != nil {
			return err
		}
	}
	return tx.AccountFence.UpdateOneID(replacement.userID).SetAccountCreatedAt(replacement.next).SetDeleted(0).Exec(ctx)
}

func (r *Loyalty) deleteLoyaltyRows(ctx context.Context, tx *ent.Tx, id uint64) error {
	if err := createFreezeRow(ctx, tx, id); err != nil {
		return err
	}
	deletes := []func(context.Context) (int, error){
		tx.Freeze.Delete().Where(freeze.IDEQ(id)).Exec,
		tx.Snapshot.Delete().Where(snapshot.IDEQ(id)).Exec,
		tx.FreezeBalance.Delete().Where(freezebalance.IDEQ(id)).Exec,
		tx.Balance.Delete().Where(balance.UserIDEQ(id)).Exec,
		tx.CounterEntry.Delete().Where(counterentry.UserIDEQ(id)).Exec,
		tx.Counter.Delete().Where(counter.UserIDEQ(id)).Exec,
		tx.StreamSession.Delete().Where(streamsession.UserIDEQ(id)).Exec,
	}
	for _, remove := range deletes {
		if _, err := remove(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (r *Loyalty) retireLoyaltyAccount(ctx context.Context, tx *ent.Tx, id uint64, instance int64) (bool, error) {
	account, err := r.fence(ctx, tx, id, instance)
	if err != nil {
		return false, err
	}
	instance, allowed := retirementInstance(instance, account.instance)
	if !allowed {
		return false, nil
	}
	if err := tx.AccountFence.UpdateOneID(id).SetAccountCreatedAt(instance).SetDeleted(1).Exec(ctx); err != nil {
		return false, err
	}
	err = r.deleteLoyaltyRows(ctx, tx, id)
	return err == nil, err
}

func retirementInstance(instance, current int64) (int64, bool) {
	if instance == 0 && current > 0 {
		return current, false
	}
	if instance > 0 && instance < current {
		return current, false
	}
	return max(instance, current), true
}
