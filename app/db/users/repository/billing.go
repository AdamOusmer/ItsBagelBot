// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"errors"
	"slices"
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
	if err := createReceipt(ctx, tx, req); err != nil {
		return skip, err
	}
	users, err := loadBillingUsers(ctx, tx, req)
	if err != nil {
		return skip, err
	}
	return applyToUsers(ctx, tx, users, req)
}

func createReceipt(ctx context.Context, tx *ent.Tx, req billingrpc.ApplyRequest) error {
	if req.Action == billingrpc.ActionSettle {
		return nil
	}
	err := tx.BillingReceipt.Create().SetID(req.EventID).Exec(ctx)
	if ent.IsConstraintError(err) {
		return errBillingReplay
	}
	return err
}

func applyToUsers(ctx context.Context, tx *ent.Tx, users billingUsers, req billingrpc.ApplyRequest) (billingWrite, error) {
	write, err := applyEvent(ctx, tx, users, req)
	skipped := errors.Is(err, errBillingSkip)
	if err != nil && !skipped {
		return write, err
	}
	for _, step := range []accountStep{restoreStaffPlan, storeAgreementState} {
		changed, stepErr := step(ctx, tx, req)
		if stepErr != nil {
			return write, stepErr
		}
		skipped = skipped && !changed
	}
	if skipped {
		return write, errBillingSkip
	}
	return billingWrite{outcome: billingApplied}, nil
}

type accountStep func(ctx context.Context, tx *ent.Tx, req billingrpc.ApplyRequest) (changed bool, err error)

func restoreStaffPlan(ctx context.Context, tx *ent.Tx, req billingrpc.ApplyRequest) (bool, error) {
	u, err := tx.User.Get(ctx, req.UserID)
	if err != nil || !lostStaffPlan(u) {
		return false, err
	}
	return true, tx.User.UpdateOneID(u.ID).
		SetStatus(user.StatusPaid).
		SetSubscriptionSource(string(account.SourceAdmin)).
		SetSubscriptionExpiresAt(*u.StaffPaidUntil).
		SetSubscriptionCancelPending(false).
		SetSubscriptionPaymentFailed(false).
		Exec(ctx)
}

func lostStaffPlan(u *ent.User) bool {
	if !isFuture(u.StaffPaidUntil) {
		return false
	}
	return u.Status == user.StatusFree || onTebexPlan(u) && u.SubscriptionExpiresAt.Before(*u.StaffPaidUntil)
}

func storeAgreementState(ctx context.Context, tx *ent.Tx, req billingrpc.ApplyRequest) (bool, error) {
	if req.Agreement == nil {
		return false, nil
	}
	u, err := tx.User.Get(ctx, req.UserID)
	if err != nil || !countsLastEvent(u, req) {
		return false, err
	}
	before := storedAgreementState(u)
	after := *req.Agreement
	if !onTebexPlan(u) {
		after.CancelPending, after.PaymentFailed = before.CancelPending, before.PaymentFailed
	}
	if after == before {
		return false, nil
	}
	q := tx.User.UpdateOneID(u.ID).
		SetSubscriptionCancelPending(after.CancelPending).
		SetSubscriptionPaymentFailed(after.PaymentFailed).
		SetSubscriptionRef(after.Reference)
	if after.Reference == "" {
		q.ClearSubscriptionRef()
	}
	return true, q.Exec(ctx)
}

func storedAgreementState(u *ent.User) billingrpc.AgreementState {
	state := billingrpc.AgreementState{CancelPending: u.SubscriptionCancelPending, PaymentFailed: u.SubscriptionPaymentFailed}
	if u.SubscriptionRef != nil {
		state.Reference = *u.SubscriptionRef
	}
	return state
}

func countsLastEvent(u *ent.User, req billingrpc.ApplyRequest) bool {
	return u.BillingEventID == nil || slices.Contains(req.CountedEvents, *u.BillingEventID)
}

func applyEvent(ctx context.Context, tx *ent.Tx, users billingUsers, req billingrpc.ApplyRequest) (billingWrite, error) {
	skip := billingWrite{outcome: billingSkip}
	if req.Action == billingrpc.ActionSettle {
		return settleFromLog(ctx, tx, users.recipient, req)
	}
	req.OtherPaidKnown = settlesPlan(users.recipient, req)
	if req.OtherPaidKnown {
		req.OccurredAt = lastEventAt(users.recipient, req)
		return commitBillingEffect(ctx, tx, users, req)
	}
	if endedBeforeLastEvent(users.recipient, req) {
		return clearEndedReference(ctx, tx, req.UserID)
	}
	if returnedBeforeLastEvent(users.recipient, req) {
		return endReturnedPlan(ctx, tx, users.recipient, req)
	}
	if missedPurchase(users.recipient, req) {
		req.OccurredAt = *users.recipient.BillingEventAt
	}
	switch billingOutcomeFor(users.recipient, req) {
	case billingSkip:
		return skip, errBillingSkip
	case billingReplay:
		return skip, errBillingReplay
	}
	return commitBillingEffect(ctx, tx, users, req)
}

func settleFromLog(ctx context.Context, tx *ent.Tx, u *ent.User, req billingrpc.ApplyRequest) (billingWrite, error) {
	running := settlesPlan(u, req) && !endsAt(u, req.OtherPaidUntil)
	if !running && !startsPlan(u, req) {
		return billingWrite{outcome: billingSkip}, errBillingSkip
	}
	q := tx.User.Update().Where(user.IDEQ(u.ID))
	if isFuture(req.OtherPaidUntil) {
		q.SetStatus(user.StatusPaid).
			SetSubscriptionSource(string(account.SourceTebex)).
			SetSubscriptionExpiresAt(*req.OtherPaidUntil)
	} else {
		clearPlan(q)
	}
	return billingWrite{outcome: billingApplied}, q.Exec(ctx)
}

func startsPlan(u *ent.User, req billingrpc.ApplyRequest) bool {
	if onTebexPlan(u) || !logAfterStaffChange(u, req) {
		return false
	}
	return req.OtherPaidKnown && countsLastEvent(u, req) && outlastsPlan(u, req.OtherPaidUntil)
}

func logAfterStaffChange(u *ent.User, req billingrpc.ApplyRequest) bool {
	if u.BillingEventID != nil || u.BillingEventAt == nil {
		return true
	}
	return req.OccurredAt.After(*u.BillingEventAt)
}

func outlastsPlan(u *ent.User, end *time.Time) bool {
	if u.Status == user.StatusVip || !isFuture(end) {
		return false
	}
	return u.SubscriptionExpiresAt == nil || coversLater(end, u.SubscriptionExpiresAt)
}

func endsAt(u *ent.User, end *time.Time) bool {
	return end != nil && u.SubscriptionExpiresAt != nil && endsTogether(*u.SubscriptionExpiresAt, *end)
}

func settlesPlan(u *ent.User, req billingrpc.ApplyRequest) bool {
	return req.OtherPaidKnown && onTebexPlan(u) && countsLastEvent(u, req)
}

func lastEventAt(u *ent.User, req billingrpc.ApplyRequest) time.Time {
	if u.BillingEventAt != nil && u.BillingEventAt.After(req.OccurredAt) {
		return *u.BillingEventAt
	}
	return req.OccurredAt
}

func clearEndedReference(ctx context.Context, tx *ent.Tx, id uint64) (billingWrite, error) {
	err := tx.User.UpdateOneID(id).ClearSubscriptionRef().Exec(ctx)
	return billingWrite{outcome: billingApplied}, err
}

func endReturnedPlan(ctx context.Context, tx *ent.Tx, u *ent.User, req billingrpc.ApplyRequest) (billingWrite, error) {
	q := tx.User.Update().Where(user.IDEQ(req.UserID))
	endPurchase(q, u, req)
	return billingWrite{outcome: billingApplied}, q.Exec(ctx)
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
	case endsHeldAgreement(u, req):
		return billingProceed
	case skippedForVIP(u, req) || outsideCurrentPlan(u, req):
		return billingSkip
	}
	return billingProceed
}

func skippedForVIP(u *ent.User, req billingrpc.ApplyRequest) bool {
	return u.Status == user.StatusVip && !activatesDatedAgreement(req)
}

func activatesDatedAgreement(req billingrpc.ApplyRequest) bool {
	if req.Action != billingrpc.ActionActivate || req.ExpiryEstimated {
		return false
	}
	return req.RecurringReference != ""
}

func endsHeldAgreement(u *ent.User, req billingrpc.ApplyRequest) bool {
	return u.SubscriptionSource != string(account.SourceTebex) && endsStoredAgreement(u, req)
}

func endedBeforeLastEvent(u *ent.User, req billingrpc.ApplyRequest) bool {
	return isStaleBilling(u, req) && endsStoredAgreement(u, req)
}

func endsStoredAgreement(u *ent.User, req billingrpc.ApplyRequest) bool {
	if req.Action != billingrpc.ActionRevoke || req.AgreementContinues {
		return false
	}
	return namesStoredAgreement(u, req)
}

func returnedBeforeLastEvent(u *ent.User, req billingrpc.ApplyRequest) bool {
	if !isStaleBilling(u, req) || u.SubscriptionSource != string(account.SourceTebex) {
		return false
	}
	return returnsStoredPeriod(u, req)
}

func paysForPlan(u *ent.User, req billingrpc.ApplyRequest) bool {
	if req.Reinstates {
		return u.BillingEventID != nil
	}
	return req.Action == billingrpc.ActionActivate && !req.ExpiryEstimated
}

func missedPurchase(u *ent.User, req billingrpc.ApplyRequest) bool {
	if !paysForPlan(u, req) {
		return false
	}
	return isStaleBilling(u, req) && isFuture(req.ExpiresAt) && lacksPurchase(u, req)
}

func lacksPurchase(u *ent.User, req billingrpc.ApplyRequest) bool {
	return u.Status == user.StatusFree || restoresLongerPurchase(u, req)
}

func returnsStoredPeriod(u *ent.User, req billingrpc.ApplyRequest) bool {
	if !req.AgreementContinues || req.ExpiresAt == nil {
		return false
	}
	if namesStoredAgreement(u, req) {
		return !coversLater(u.SubscriptionExpiresAt, req.ExpiresAt)
	}
	return onOneTimePurchase(u) && req.RecurringReference == "" && endsTogether(*u.SubscriptionExpiresAt, *req.ExpiresAt)
}

func onOneTimePurchase(u *ent.User) bool {
	return hasRunningPlan(u) && u.SubscriptionRef == nil
}

func endsTogether(stored, event time.Time) bool {
	return stored.Sub(event).Abs() <= time.Second
}

func isStaleBilling(u *ent.User, req billingrpc.ApplyRequest) bool {
	if u.BillingEventAt == nil || activatesAfterStaffChange(u, req) {
		return false
	}
	return req.OccurredAt.Before(*u.BillingEventAt)
}

func activatesAfterStaffChange(u *ent.User, req billingrpc.ApplyRequest) bool {
	return u.BillingEventID == nil && req.Action == billingrpc.ActionActivate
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
		user.Or(user.BillingEventAtIsNil(), user.BillingEventIDIsNil(), user.BillingEventAtLTE(req.OccurredAt)),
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
		if !req.OtherPaidKnown && runningPlanOutlasts(u, req) {
			recordWithinRunningPlan(q, u, req)
			return
		}
		applyPaidUpdate(q, u, req, false)
		q.SetSubscriptionPaymentFailed(false)
	},
	billingrpc.ActionCancelAborted: func(q *ent.UserUpdate, u *ent.User, req billingrpc.ApplyRequest) {
		applyCancellation(q, u, req, besideStoredAgreement(u, req) && u.SubscriptionCancelPending)
	},
	billingrpc.ActionCancelRequested: func(q *ent.UserUpdate, u *ent.User, req billingrpc.ApplyRequest) {
		applyCancellation(q, u, req, true)
	},
	billingrpc.ActionPaymentFailed: func(q *ent.UserUpdate, _ *ent.User, req billingrpc.ApplyRequest) {
		q.SetSubscriptionPaymentFailed(true).
			SetBillingEventAt(req.OccurredAt).
			SetBillingEventID(req.EventID)
	},
	billingrpc.ActionRevoke: func(q *ent.UserUpdate, u *ent.User, req billingrpc.ApplyRequest) {
		if !req.AgreementContinues && !namesAnotherAgreement(u, req) {
			q.ClearSubscriptionRef()
		}
		if u.SubscriptionSource != string(account.SourceTebex) {
			return
		}
		endPurchase(q, u, req)
		q.SetBillingEventAt(req.OccurredAt).SetBillingEventID(req.EventID)
	},
}

func endPurchase(q *ent.UserUpdate, u *ent.User, req billingrpc.ApplyRequest) {
	if !isFuture(req.OtherPaidUntil) {
		clearPlan(q)
		return
	}
	q.SetSubscriptionExpiresAt(*req.OtherPaidUntil)
	if req.AgreementContinues || besideStoredAgreement(u, req) {
		return
	}
	q.SetSubscriptionCancelPending(false).
		SetSubscriptionPaymentFailed(false)
}

func besideStoredAgreement(u *ent.User, req billingrpc.ApplyRequest) bool {
	return u.SubscriptionRef != nil && *u.SubscriptionRef != req.RecurringReference
}

func namesAnotherAgreement(u *ent.User, req billingrpc.ApplyRequest) bool {
	return bothReferencesKnown(u, req) && *u.SubscriptionRef != req.RecurringReference
}

func clearPlan(q *ent.UserUpdate) {
	q.SetStatus(user.StatusFree).
		SetSubscriptionSource("").
		SetSubscriptionCancelPending(false).
		SetSubscriptionPaymentFailed(false).
		ClearSubscriptionExpiresAt()
}

func applyBillingAction(q *ent.UserUpdate, u *ent.User, req billingrpc.ApplyRequest) error {
	handler, ok := billingHandlers[req.Action]
	if !ok {
		return errors.New("invalid billing action")
	}
	handler(q, u, req)
	return nil
}

const (
	purchaseExpirySlack = 24 * time.Hour
	shortestMonth       = 28 * 24 * time.Hour
)

func outsideCurrentPlan(u *ent.User, req billingrpc.ApplyRequest) bool {
	if req.Reinstates {
		return !reinstatesPlan(u, req)
	}
	switch req.Action {
	case billingrpc.ActionRevoke, billingrpc.ActionPaymentFailed,
		billingrpc.ActionCancelRequested, billingrpc.ActionCancelAborted:
		return u.SubscriptionSource != string(account.SourceTebex) || forAnotherPurchase(u, req)
	}
	return false
}

func reinstatesPlan(u *ent.User, req billingrpc.ApplyRequest) bool {
	if u.Status == user.StatusPaid {
		return restoresLongerPurchase(u, req)
	}
	return purchaseExpiry(req).After(time.Now())
}

func restoresLongerPurchase(u *ent.User, req billingrpc.ApplyRequest) bool {
	if !onTebexPlan(u) || u.SubscriptionExpiresAt == nil {
		return false
	}
	return purchaseExpiry(req).After(*u.SubscriptionExpiresAt)
}

func onTebexPlan(u *ent.User) bool {
	return u.Status == user.StatusPaid && u.SubscriptionSource == string(account.SourceTebex)
}

func forAnotherPurchase(u *ent.User, req billingrpc.ApplyRequest) bool {
	if bothReferencesKnown(u, req) {
		return namesAnotherAgreement(u, req)
	}
	return giftBesideSubscription(u, req) || coversLater(u.SubscriptionExpiresAt, eventCoverageEnd(req))
}

func eventCoverageEnd(req billingrpc.ApplyRequest) *time.Time {
	if req.ExpiresAt == nil && req.RecurringReference != "" {
		return &req.OccurredAt
	}
	return req.ExpiresAt
}

func bothReferencesKnown(u *ent.User, req billingrpc.ApplyRequest) bool {
	return u.SubscriptionRef != nil && req.RecurringReference != ""
}

func giftBesideSubscription(u *ent.User, req billingrpc.ApplyRequest) bool {
	return u.SubscriptionRef != nil && req.GifterID != 0
}

func coversLater(stored, event *time.Time) bool {
	if stored == nil || event == nil {
		return false
	}
	return stored.Sub(*event) > purchaseExpirySlack
}

func runningPlanOutlasts(u *ent.User, req billingrpc.ApplyRequest) bool {
	if u.Status == user.StatusVip {
		return true
	}
	if !hasRunningPlan(u) || renewsStoredAgreement(u, req) {
		return false
	}
	return req.ExpiryEstimated || u.SubscriptionExpiresAt.After(purchaseExpiry(req))
}

func recordWithinRunningPlan(q *ent.UserUpdate, u *ent.User, req billingrpc.ApplyRequest) {
	if req.ExpiryEstimated {
		return
	}
	q.SetBillingEventAt(req.OccurredAt).SetBillingEventID(req.EventID)
	if storesReference(u, req) {
		q.SetSubscriptionRef(req.RecurringReference)
	}
}

func storesReference(u *ent.User, req billingrpc.ApplyRequest) bool {
	if req.RecurringReference == "" {
		return false
	}
	if u.SubscriptionSource != string(account.SourceTebex) {
		return true
	}
	return u.SubscriptionRef == nil && boughtWithStoredPlan(u, req)
}

func boughtWithStoredPlan(u *ent.User, req billingrpc.ApplyRequest) bool {
	if u.BillingEventAt == nil || req.OccurredAt.Sub(*u.BillingEventAt) > purchaseExpirySlack {
		return false
	}
	end, timeLeft := purchaseExpiry(req), u.SubscriptionExpiresAt.Sub(req.OccurredAt)
	return !coversLater(u.SubscriptionExpiresAt, &end) && timeLeft >= shortestMonth-purchaseExpirySlack
}

func hasRunningPlan(u *ent.User) bool {
	return u.Status == user.StatusPaid && isFuture(u.SubscriptionExpiresAt)
}

func renewsStoredAgreement(u *ent.User, req billingrpc.ApplyRequest) bool {
	return u.SubscriptionSource == string(account.SourceTebex) && namesStoredAgreement(u, req)
}

func namesStoredAgreement(u *ent.User, req billingrpc.ApplyRequest) bool {
	return bothReferencesKnown(u, req) && *u.SubscriptionRef == req.RecurringReference
}

func purchaseExpiry(req billingrpc.ApplyRequest) time.Time {
	if req.ExpiresAt != nil {
		return *req.ExpiresAt
	}
	return req.OccurredAt.AddDate(0, 1, 0)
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

func keepsRunningPlan(u *ent.User, req billingrpc.ApplyRequest) bool {
	if req.Reinstates {
		return false
	}
	return hasRunningPlan(u) && u.SubscriptionRef == nil
}

func applyCancellation(q *ent.UserUpdate, u *ent.User, req billingrpc.ApplyRequest, pending bool) {
	if keepsRunningPlan(u, req) {
		q.SetSubscriptionCancelPending(pending).
			SetBillingEventAt(req.OccurredAt).
			SetBillingEventID(req.EventID)
		return
	}
	applyPaidUpdate(q, u, req, pending)
}

func applyPaidUpdate(q *ent.UserUpdate, u *ent.User, req billingrpc.ApplyRequest, cancelPending bool) {
	q.SetStatus(user.StatusPaid).
		SetSubscriptionSource(string(account.SourceTebex)).
		SetSubscriptionCancelPending(cancelPending).
		SetBillingEventAt(req.OccurredAt).
		SetBillingEventID(req.EventID)
	if req.ExpiresAt != nil || u.SubscriptionExpiresAt == nil {
		q.SetSubscriptionExpiresAt(purchaseExpiry(req))
	}
	switch {
	case req.Reinstates:
	case req.RecurringReference != "":
		q.SetSubscriptionRef(req.RecurringReference)
	case u.SubscriptionSource != string(account.SourceTebex):
		q.ClearSubscriptionRef()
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
		q.SetSubscriptionSource(string(account.SourceAdmin)).SetSubscriptionExpiresAt(*expiresAt).SetStaffPaidUntil(*expiresAt)
		return
	}
	q.SetSubscriptionSource("").ClearSubscriptionExpiresAt().ClearStaffPaidUntil()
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
		clearPlan(q)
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
