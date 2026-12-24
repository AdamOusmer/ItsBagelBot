// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"errors"
	"time"

	"ItsBagelBot/app/db/users/ent"
	"ItsBagelBot/app/db/users/ent/user"
	"ItsBagelBot/internal/domain/account"
	catalog "ItsBagelBot/internal/domain/analytics"
	billingrpc "ItsBagelBot/internal/domain/rpc/billing"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/db"
)

type billingOutcome int

const (
	billingProceed billingOutcome = iota
	billingSkip
	billingReplay
	billingApplied
)

func (r *Users) ApplyBilling(ctx context.Context, req billingrpc.ApplyRequest) (bool, error) {
	if err := validateApply(req); err != nil {
		return false, err
	}
	write, err := r.applyBillingTx(ctx, req)
	if err != nil {
		return false, err
	}
	switch write.outcome {
	case billingReplay:
		return true, r.publishChanged(ctx, req.UserID)
	case billingApplied:
		r.analytics.Count(catalog.BillingEvents, string(req.Action))
		return true, r.finishBilling(ctx, req)
	}
	return false, nil
}

type billingWrite struct {
	outcome billingOutcome
}

func (r *Users) applyBillingTx(ctx context.Context, req billingrpc.ApplyRequest) (billingWrite, error) {
	var write billingWrite
	err := db.RetryTx(ctx, func(ctx context.Context) error {
		var err error
		write, err = db.WithQuery(ctx, func(ctx context.Context) (billingWrite, error) {
			return db.WithTxResult(ctx, r.client, func(tx *ent.Tx) (billingWrite, error) {
				return applyBillingReceipt(ctx, tx, req)
			})
		})
		return err
	})
	if errors.Is(err, errBillingReplay) {
		return billingWrite{outcome: billingReplay}, nil
	}
	if errors.Is(err, errBillingSkip) {
		return billingWrite{outcome: billingSkip}, nil
	}
	return write, err
}

var errBillingReplay = errors.New("billing receipt already recorded")
var errBillingSkip = errors.New("billing event skipped")

func applyBillingReceipt(ctx context.Context, tx *ent.Tx, req billingrpc.ApplyRequest) (billingWrite, error) {
	skip := billingWrite{outcome: billingSkip}
	err := tx.BillingReceipt.Create().SetID(req.EventID).Exec(ctx)
	if ent.IsConstraintError(err) {
		return skip, errBillingReplay
	}
	if err != nil {
		return skip, err
	}
	users, err := loadBillingUsers(ctx, tx, req)
	if err != nil {
		return skip, err
	}
	switch billingOutcomeFor(users.recipient, req) {
	case billingSkip:
		return skip, errBillingSkip
	case billingReplay:
		return skip, errBillingReplay
	}
	return commitBillingEffect(ctx, tx, users, req)
}

func commitBillingEffect(ctx context.Context, tx *ent.Tx, users billingUsers, req billingrpc.ApplyRequest) (billingWrite, error) {
	skip := billingWrite{outcome: billingSkip}
	updated, err := saveBilling(ctx, tx, users.recipient, req)
	if err != nil {
		return skip, err
	}
	if updated == 0 {
		return skip, errBillingSkip
	}
	if err := countGiftForGifter(ctx, tx, users.gifter); err != nil {
		return skip, err
	}
	return billingWrite{outcome: billingApplied}, nil
}

func validateApply(req billingrpc.ApplyRequest) error {
	if err := validate.UserID(req.UserID); err != nil {
		return err
	}
	if req.EventID == "" || req.OccurredAt.IsZero() {
		return errors.New("billing event id and timestamp are required")
	}
	return nil
}

type billingUsers struct {
	recipient *ent.User
	gifter    *ent.User
}

func loadBillingUsers(ctx context.Context, tx *ent.Tx, req billingrpc.ApplyRequest) (billingUsers, error) {
	var users billingUsers
	ids := []uint64{req.UserID}
	if giftedByAnother(req) {
		ids = append(ids, req.GifterID)
	}
	q := tx.User.Query().Where(user.IDIn(ids...)).Order(ent.Asc(user.FieldID))
	rows, err := q.Clone().ForUpdate().All(ctx)
	if db.RowLocksUnsupported(err) {
		rows, err = q.All(ctx)
	}
	if err != nil {
		return users, err
	}
	for _, row := range rows {
		if row.ID == req.UserID {
			users.recipient = row
		} else {
			users.gifter = row
		}
	}
	if users.recipient == nil {
		return users, &ent.NotFoundError{}
	}
	return users, nil
}

func billingOutcomeFor(u *ent.User, req billingrpc.ApplyRequest) billingOutcome {
	switch {
	case isStaleBilling(u, req):
		return billingSkip
	case isReplayedBilling(u, req):
		return billingReplay
	case u.Status == user.StatusVip || ignoresTebexScoped(u, req):
		return billingSkip
	}
	return billingProceed
}

func isStaleBilling(u *ent.User, req billingrpc.ApplyRequest) bool {
	return u.BillingEventAt != nil && req.OccurredAt.Before(*u.BillingEventAt)
}

func isReplayedBilling(u *ent.User, req billingrpc.ApplyRequest) bool {
	if u.BillingEventAt == nil || !req.OccurredAt.Equal(*u.BillingEventAt) {
		return false
	}
	return u.BillingEventID != nil && *u.BillingEventID == req.EventID
}

func saveBilling(ctx context.Context, tx *ent.Tx, u *ent.User, req billingrpc.ApplyRequest) (int, error) {
	q := tx.User.Update().Where(
		user.IDEQ(req.UserID),
		user.Or(user.BillingEventAtIsNil(), user.BillingEventAtLTE(req.OccurredAt)),
	)
	if err := applyBillingAction(q, u, req); err != nil {
		return 0, err
	}
	return q.Save(ctx)
}

func (r *Users) finishBilling(ctx context.Context, req billingrpc.ApplyRequest) error {
	if err := r.projectAccess(ctx, req.UserID, time.Now().UTC()); err != nil {
		return err
	}
	return r.publishChanged(ctx, req.UserID)
}

type billingHandler func(q *ent.UserUpdate, u *ent.User, req billingrpc.ApplyRequest)

var billingHandlers = map[billingrpc.Action]billingHandler{
	billingrpc.ActionActivate: func(q *ent.UserUpdate, u *ent.User, req billingrpc.ApplyRequest) {
		applyPaidUpdate(q, req, false, u.SubscriptionExpiresAt)
		q.SetSubscriptionPaymentFailed(false)
	},
	billingrpc.ActionCancelAborted: func(q *ent.UserUpdate, u *ent.User, req billingrpc.ApplyRequest) {
		applyPaidUpdate(q, req, false, u.SubscriptionExpiresAt)
	},
	billingrpc.ActionCancelRequested: func(q *ent.UserUpdate, u *ent.User, req billingrpc.ApplyRequest) {
		applyPaidUpdate(q, req, true, u.SubscriptionExpiresAt)
	},
	billingrpc.ActionPaymentFailed: func(q *ent.UserUpdate, _ *ent.User, req billingrpc.ApplyRequest) {
		q.SetSubscriptionPaymentFailed(true).
			SetBillingEventAt(req.OccurredAt).
			SetBillingEventID(req.EventID)
	},
	billingrpc.ActionRevoke: func(q *ent.UserUpdate, _ *ent.User, req billingrpc.ApplyRequest) {
		clearSubscription(q)
		q.SetBillingEventAt(req.OccurredAt).SetBillingEventID(req.EventID)
	},
}

func clearSubscription(q *ent.UserUpdate) {
	q.SetStatus(user.StatusFree).
		SetSubscriptionSource("").
		SetSubscriptionCancelPending(false).
		SetSubscriptionPaymentFailed(false).
		ClearSubscriptionExpiresAt().
		ClearSubscriptionRef()
}

func applyBillingAction(q *ent.UserUpdate, u *ent.User, req billingrpc.ApplyRequest) error {
	handler, ok := billingHandlers[req.Action]
	if !ok {
		return errors.New("invalid billing action")
	}
	handler(q, u, req)
	return nil
}

func tebexScoped(action billingrpc.Action) bool {
	return action == billingrpc.ActionRevoke || action == billingrpc.ActionPaymentFailed
}

func ignoresTebexScoped(u *ent.User, req billingrpc.ApplyRequest) bool {
	if !tebexScoped(req.Action) {
		return false
	}
	return u.SubscriptionSource != string(account.SourceTebex) || refMismatch(u, req)
}

func refMismatch(u *ent.User, req billingrpc.ApplyRequest) bool {
	if req.RecurringReference == "" || u.SubscriptionRef == nil {
		return false
	}
	return *u.SubscriptionRef != req.RecurringReference
}

func countGiftForGifter(ctx context.Context, tx *ent.Tx, gifter *ent.User) error {
	if gifter == nil {
		return nil
	}
	_, err := tx.User.Update().Where(user.IDEQ(gifter.ID)).AddGiftsSent(1).Save(ctx)
	return err
}

func giftedByAnother(req billingrpc.ApplyRequest) bool {
	return req.Action == billingrpc.ActionActivate && req.GifterID != 0 && req.GifterID != req.UserID
}

func applyPaidUpdate(q *ent.UserUpdate, req billingrpc.ApplyRequest, cancelPending bool, storedExpiresAt *time.Time) {
	q.SetStatus(user.StatusPaid).
		SetSubscriptionSource(string(account.SourceTebex)).
		SetSubscriptionCancelPending(cancelPending).
		SetBillingEventAt(req.OccurredAt).
		SetBillingEventID(req.EventID)
	switch {
	case req.ExpiresAt != nil:
		q.SetSubscriptionExpiresAt(*req.ExpiresAt)
	case storedExpiresAt == nil:
		q.SetSubscriptionExpiresAt(req.OccurredAt.AddDate(0, 1, 0))
	}
	if req.RecurringReference != "" {
		q.SetSubscriptionRef(req.RecurringReference)
	}
}

func validateAdminStatus(status user.Status, expiresAt *time.Time) error {
	if err := validate.Status(string(status)); err != nil {
		return err
	}
	if status == user.StatusPaid && !isFuture(expiresAt) {
		return errors.New("paid status requires a future expiry")
	}
	return nil
}

func isFuture(t *time.Time) bool {
	return t != nil && t.After(time.Now())
}

func (r *Users) SetAdminStatus(ctx context.Context, id uint64, status user.Status, expiresAt *time.Time) error {
	if err := validate.UserID(id); err != nil {
		return err
	}
	if err := validateAdminStatus(status, expiresAt); err != nil {
		return err
	}

	err := db.WithExec(ctx, func(ctx context.Context) error {
		q := r.client.User.UpdateOneID(id).
			SetStatus(status).
			SetSubscriptionCancelPending(false).
			SetSubscriptionPaymentFailed(false).
			ClearSubscriptionRef().
			SetBillingEventAt(time.Now()).
			ClearBillingEventID()
		applyAdminSource(q, status, expiresAt)
		return q.Exec(ctx)
	})
	if err != nil {
		return err
	}

	if err := r.projectAccess(ctx, id, time.Now().UTC()); err != nil {
		return err
	}
	return r.publishChanged(ctx, id)
}

func applyAdminSource(q *ent.UserUpdateOne, status user.Status, expiresAt *time.Time) {
	if status == user.StatusPaid {
		q.SetSubscriptionSource(string(account.SourceAdmin)).SetSubscriptionExpiresAt(*expiresAt)
		return
	}
	q.SetSubscriptionSource("").ClearSubscriptionExpiresAt()
}

func (r *Users) expiredCandidates(ctx context.Context, now time.Time, tebexGrace time.Duration) ([]*ent.User, error) {
	return db.WithQuery(ctx, func(ctx context.Context) ([]*ent.User, error) {
		return r.client.User.Query().Where(
			user.StatusEQ(user.StatusPaid),
			user.SubscriptionExpiresAtNotNil(),
			user.Or(
				user.And(
					user.SubscriptionSourceEQ(string(account.SourceAdmin)),
					user.SubscriptionExpiresAtLTE(now),
				),
				user.And(
					user.SubscriptionSourceEQ(string(account.SourceTebex)),
					user.SubscriptionExpiresAtLTE(now.Add(-tebexGrace)),
				),
			),
		).Select(user.FieldSubscriptionSource).All(ctx)
	})
}

func (r *Users) expireOne(ctx context.Context, candidate *ent.User, now time.Time, tebexGrace time.Duration) (bool, error) {
	cutoff := now
	if candidate.SubscriptionSource == string(account.SourceTebex) {
		cutoff = now.Add(-tebexGrace)
	}

	updated, err := db.WithQuery(ctx, func(ctx context.Context) (int, error) {
		q := r.client.User.Update().Where(
			user.IDEQ(candidate.ID),
			user.StatusEQ(user.StatusPaid),
			user.SubscriptionSourceEQ(candidate.SubscriptionSource),
			user.SubscriptionExpiresAtLTE(cutoff),
		)
		clearSubscription(q)
		return q.Save(ctx)
	})
	if err != nil || updated == 0 {
		return false, err
	}

	r.analytics.Count(catalog.BillingEvents, "expired")
	if err := r.projectAccess(ctx, candidate.ID, now); err != nil {
		return true, err
	}
	return true, r.publishChanged(ctx, candidate.ID)
}

func (r *Users) ExpireSubscriptions(ctx context.Context, now time.Time, tebexGrace time.Duration) (int, error) {
	expired, err := r.expiredCandidates(ctx, now, tebexGrace)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, candidate := range expired {
		done, err := r.expireOne(ctx, candidate, now, tebexGrace)
		if done {
			count++
		}
		if err != nil {
			return count, err
		}
	}
	return count, nil
}
