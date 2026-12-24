// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"ItsBagelBot/app/db/users/ent/user"
	"ItsBagelBot/app/db/users/repository"
	billingrpc "ItsBagelBot/internal/domain/rpc/billing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApplyBillingLifecycleIsMonotonicAndProtectsAdminGrants(t *testing.T) {
	_, _, repo := setup(t)
	ctx := context.Background()
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 1001, Username: "Mavey", DisplayName: "Mavey", Email: "mavey@example.com"}))

	started := time.Now().UTC().Truncate(time.Second)
	expires := started.AddDate(0, 1, 0)
	applied, err := repo.ApplyBilling(ctx, billingrpc.ApplyRequest{
		UserID: 1001, EventID: "evt-start", Action: billingrpc.ActionActivate,
		OccurredAt: started, ExpiresAt: &expires, RecurringReference: "tbx-r-current",
	})
	require.NoError(t, err)
	assert.True(t, applied)

	view, err := repo.Get(ctx, 1001)
	require.NoError(t, err)
	assert.Equal(t, [2]string{"paid", "tebex"}, [2]string{view.Status, view.SubscriptionSource})
	reference := "tbx-r-current"
	assert.Equal(t, &reference, view.SubscriptionRef)
	assert.Equal(t, &expires, view.SubscriptionExpiresAt)

	applied, err = repo.ApplyBilling(ctx, billingrpc.ApplyRequest{
		UserID: 1001, EventID: "evt-old", Action: billingrpc.ActionRevoke,
		OccurredAt: started.Add(-time.Minute), RecurringReference: "tbx-r-current", AgreementContinues: true,
	})
	require.NoError(t, err)
	assert.False(t, applied)

	applied, err = repo.ApplyBilling(ctx, billingrpc.ApplyRequest{
		UserID: 1001, EventID: "evt-other", Action: billingrpc.ActionRevoke,
		OccurredAt: started.Add(time.Minute), RecurringReference: "tbx-r-old",
	})
	require.NoError(t, err)
	assert.False(t, applied)

	grantExpiry := time.Now().AddDate(0, 1, 0)
	require.NoError(t, repo.SetAdminStatus(ctx, 1001, user.StatusPaid, &grantExpiry))
	applied, err = repo.ApplyBilling(ctx, billingrpc.ApplyRequest{
		UserID: 1001, EventID: "evt-refund", Action: billingrpc.ActionRevoke,
		OccurredAt: time.Now().Add(time.Minute), RecurringReference: "tbx-r-current",
	})
	require.NoError(t, err)
	assert.True(t, applied, "the ended agreement is recorded")
	view, err = repo.Get(ctx, 1001)
	require.NoError(t, err)
	assert.Equal(t, [2]string{"paid", "admin"}, [2]string{view.Status, view.SubscriptionSource}, "Tebex must not revoke an operator grant")
}

func TestApplyBillingCountsGiftForGifterIdempotently(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 4001, Username: "Gifter", DisplayName: "Gifter", Email: "gifter@example.com"}))
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 4002, Username: "Recipient", DisplayName: "Recipient", Email: "recipient@example.com"}))

	when := time.Now().UTC().Truncate(time.Second)
	expires := when.AddDate(0, 1, 0)
	gift := billingrpc.ApplyRequest{
		UserID: 4002, EventID: "evt-gift-1", Action: billingrpc.ActionActivate,
		OccurredAt: when, ExpiresAt: &expires, GifterID: 4001,
	}

	applied, err := repo.ApplyBilling(ctx, gift)
	require.NoError(t, err)
	assert.True(t, applied)

	rv, err := repo.Get(ctx, 4002)
	require.NoError(t, err)
	assert.Equal(t, "paid", rv.Status, "recipient still gets premium")

	g := client.User.GetX(ctx, 4001)
	assert.Equal(t, uint32(1), g.GiftsSent, "gifter counter bumped once")

	_, err = repo.ApplyBilling(ctx, gift)
	require.NoError(t, err)
	g = client.User.GetX(ctx, 4001)
	assert.Equal(t, uint32(1), g.GiftsSent, "webhook retry must not double-count")

	_, err = repo.ApplyBilling(ctx, billingrpc.ApplyRequest{
		UserID: 4001, EventID: "evt-self", Action: billingrpc.ActionActivate,
		OccurredAt: when.Add(time.Hour), ExpiresAt: &expires, GifterID: 0,
	})
	require.NoError(t, err)
	g = client.User.GetX(ctx, 4001)
	assert.Equal(t, uint32(1), g.GiftsSent, "self-purchase must not bump the counter")
}

func TestApplyBillingCancellationAndEnd(t *testing.T) {
	_, _, repo := setup(t)
	ctx := context.Background()
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 2002, Username: "Bagel", DisplayName: "Bagel", Email: "bagel@example.com"}))

	started := time.Now().Add(-time.Hour)
	_, err := repo.ApplyBilling(ctx, billingrpc.ApplyRequest{
		UserID: 2002, EventID: "evt-start", Action: billingrpc.ActionActivate,
		OccurredAt: started, RecurringReference: "tbx-r-2",
	})
	require.NoError(t, err)

	_, err = repo.ApplyBilling(ctx, billingrpc.ApplyRequest{
		UserID: 2002, EventID: "evt-cancel", Action: billingrpc.ActionCancelRequested,
		OccurredAt: started.Add(time.Minute), RecurringReference: "tbx-r-2",
	})
	require.NoError(t, err)
	view, _ := repo.Get(ctx, 2002)
	assert.True(t, view.SubscriptionCancelPending)
	assert.Equal(t, "paid", view.Status)

	_, err = repo.ApplyBilling(ctx, billingrpc.ApplyRequest{
		UserID: 2002, EventID: "evt-ended", Action: billingrpc.ActionRevoke,
		OccurredAt: started.Add(2 * time.Minute), RecurringReference: "tbx-r-2",
	})
	require.NoError(t, err)
	view, _ = repo.Get(ctx, 2002)
	assert.Equal(t, "free", view.Status)
	assert.Empty(t, view.SubscriptionSource)
}

func TestApplyBillingBackstopClampsUnboundedPaidGrant(t *testing.T) {
	_, _, repo := setup(t)
	ctx := context.Background()
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 5005, Username: "Chargeback", DisplayName: "Chargeback", Email: "chargeback@example.com"}))

	started := time.Now().UTC().Truncate(time.Second)
	expires := started.AddDate(0, 1, 0)
	_, err := repo.ApplyBilling(ctx, billingrpc.ApplyRequest{
		UserID: 5005, EventID: "evt-start", Action: billingrpc.ActionActivate,
		OccurredAt: started, ExpiresAt: &expires,
	})
	require.NoError(t, err)

	_, err = repo.ApplyBilling(ctx, billingrpc.ApplyRequest{
		UserID: 5005, EventID: "evt-dispute-open", Action: billingrpc.ActionRevoke,
		OccurredAt: started.Add(time.Hour),
	})
	require.NoError(t, err)
	view, err := repo.Get(ctx, 5005)
	require.NoError(t, err)
	assert.Equal(t, "free", view.Status)
	assert.Nil(t, view.SubscriptionExpiresAt)

	won := started.Add(3 * 24 * time.Hour)
	applied, err := repo.ApplyBilling(ctx, billingrpc.ApplyRequest{
		UserID: 5005, EventID: "evt-dispute-won", Action: billingrpc.ActionCancelAborted,
		OccurredAt: won, Reinstates: true,
	})
	require.NoError(t, err)
	assert.True(t, applied)

	view, err = repo.Get(ctx, 5005)
	require.NoError(t, err)
	assert.Equal(t, "paid", view.Status)
	assert.Equal(t, ptrTime(won.AddDate(0, 1, 0)), view.SubscriptionExpiresAt,
		"a nil-expiry paid update against a NULL stored expiry must keep the grant bounded")
}

type planCase struct {
	name        string
	history     []billingrpc.ApplyRequest
	event       billingrpc.ApplyRequest
	wantApplied bool
	wantStatus  string
	wantPending bool
}

func planCases(base time.Time) []planCase {
	soon, later := base.AddDate(0, 1, 0), base.AddDate(0, 6, 0)
	activate := func(reference string, expires time.Time) billingrpc.ApplyRequest {
		return billingrpc.ApplyRequest{Action: billingrpc.ActionActivate, RecurringReference: reference, ExpiresAt: &expires}
	}
	revoke := func(reference string, expires time.Time) billingrpc.ApplyRequest {
		return billingrpc.ApplyRequest{Action: billingrpc.ActionRevoke, RecurringReference: reference, ExpiresAt: &expires}
	}
	cancel := func(action billingrpc.Action, reference string) billingrpc.ApplyRequest {
		return billingrpc.ApplyRequest{Action: action, RecurringReference: reference, ExpiresAt: &soon}
	}
	disputeWon := billingrpc.ApplyRequest{Action: billingrpc.ActionCancelAborted, ExpiresAt: &soon, Reinstates: true}
	giftRefund := revoke("", soon)
	giftRefund.GifterID = 4001

	return []planCase{
		{"gift refund keeps a subscription",
			[]billingrpc.ApplyRequest{activate("sub", soon)}, giftRefund, false, "paid", false},
		{"old one-off refund keeps a newer subscription",
			[]billingrpc.ApplyRequest{activate("sub", later)}, revoke("", soon), false, "paid", false},
		{"refund without a reference revokes the matching subscription period",
			[]billingrpc.ApplyRequest{activate("sub", soon)}, revoke("", soon), true, "free", false},
		{"cancel request without a stored reference is pending",
			[]billingrpc.ApplyRequest{activate("", soon)},
			cancel(billingrpc.ActionCancelRequested, "sub"), true, "paid", true},
		{"old one-off refund keeps a longer one-off",
			[]billingrpc.ApplyRequest{activate("", later)}, revoke("", soon), false, "paid", false},
		{"end of an earlier subscription keeps a newer one-off",
			[]billingrpc.ApplyRequest{activate("sub", soon), revoke("sub", soon), activate("", later)},
			revoke("sub", soon), false, "paid", false},
		{"current one-off refund revokes",
			[]billingrpc.ApplyRequest{activate("", soon)}, revoke("", soon), true, "free", false},
		{"cancel request after a revoke stays free",
			[]billingrpc.ApplyRequest{activate("sub", soon), revoke("sub", soon)},
			cancel(billingrpc.ActionCancelRequested, "sub"), false, "free", false},
		{"withdrawn cancel after a revoke stays free",
			[]billingrpc.ApplyRequest{activate("sub", soon), revoke("sub", soon)},
			cancel(billingrpc.ActionCancelAborted, "sub"), false, "free", false},
		{"cancel request for the current subscription is pending",
			[]billingrpc.ApplyRequest{activate("sub", soon)},
			cancel(billingrpc.ActionCancelRequested, "sub"), true, "paid", true},
		{"dispute win restores a one-off",
			[]billingrpc.ApplyRequest{activate("", soon), revoke("", soon)}, disputeWon, true, "paid", false},
		{"dispute win leaves another paid plan alone",
			[]billingrpc.ApplyRequest{activate("sub", later), cancel(billingrpc.ActionCancelRequested, "sub")},
			disputeWon, false, "paid", true},
	}
}

func TestApplyBillingOnlyChangesThePlanAnEventBelongsTo(t *testing.T) {
	base := time.Now().UTC().Truncate(time.Second).Add(-time.Hour)
	for _, tc := range planCases(base) {
		t.Run(tc.name, func(t *testing.T) {
			_, _, repo := setup(t)
			ctx := context.Background()
			require.NoError(t, repo.Register(ctx, repository.Registration{ID: 6006, Username: "Bagel", DisplayName: "Bagel", Email: "bagel@example.com"}))
			apply := func(step int, req billingrpc.ApplyRequest) bool {
				req.UserID, req.EventID = 6006, fmt.Sprintf("evt-%d", step)
				req.OccurredAt = base.Add(time.Duration(step) * time.Minute)
				applied, err := repo.ApplyBilling(ctx, req)
				require.NoError(t, err)
				return applied
			}
			for i, req := range tc.history {
				require.True(t, apply(i, req))
			}

			applied := apply(len(tc.history), tc.event)

			view, err := repo.Get(ctx, 6006)
			require.NoError(t, err)
			assert.Equal(t, []any{tc.wantApplied, tc.wantStatus, tc.wantPending},
				[]any{applied, view.Status, view.SubscriptionCancelPending})
		})
	}
}

type paidPlan struct {
	Status    user.Status
	Until     *time.Time
	Reference *string
	Pending   bool
	Failed    bool
	Gifts     uint32
}

type purchaseCase struct {
	name   string
	events []billingrpc.ApplyRequest
	want   paidPlan
}

func billingEvent(action billingrpc.Action, reference string, at time.Time, until *time.Time) billingrpc.ApplyRequest {
	return billingrpc.ApplyRequest{Action: action, RecurringReference: reference, OccurredAt: at, ExpiresAt: until}
}

func secondAgreementCases(bought time.Time) []purchaseCase {
	nextDay, trialEnd, monthEnd := bought.AddDate(0, 0, 1), bought.AddDate(0, 0, 15), bought.AddDate(0, 1, 0)
	convertedEnd, dayAfterMonth := trialEnd.AddDate(0, 1, 0), monthEnd.AddDate(0, 0, 1)
	reference := "sub"
	month := billingEvent(billingrpc.ActionActivate, "", bought, &monthEnd)
	trial := billingEvent(billingrpc.ActionActivate, reference, nextDay, &trialEnd)
	cancelled := billingEvent(billingrpc.ActionCancelRequested, reference, nextDay, &trialEnd)
	cancelledLater := billingEvent(billingrpc.ActionCancelRequested, reference, nextDay, &dayAfterMonth)
	ended := billingEvent(billingrpc.ActionRevoke, reference, trialEnd, &trialEnd)
	converted := billingEvent(billingrpc.ActionActivate, reference, trialEnd, &convertedEnd)
	started := billingEvent(billingrpc.ActionActivate, reference, nextDay, &convertedEnd)
	estimated := func(at time.Time) billingrpc.ApplyRequest {
		payment := billingEvent(billingrpc.ActionActivate, reference, at, &dayAfterMonth)
		payment.ExpiryEstimated = true
		return payment
	}
	sameDay := bought.Add(12 * time.Hour)
	sameDayTrial := billingEvent(billingrpc.ActionActivate, reference, sameDay, &trialEnd)
	paidMonth := paidPlan{Status: user.StatusPaid, Until: &monthEnd}
	subscribed := paidPlan{Status: user.StatusPaid, Until: &convertedEnd, Reference: &reference}

	cases := []purchaseCase{
		{"an ended trial after a payment with an estimated end", []billingrpc.ApplyRequest{
			month, estimated(nextDay), trial, ended,
		}, paidMonth},
		{"an ended trial before a payment with an estimated end", []billingrpc.ApplyRequest{
			month, trial, estimated(nextDay), ended,
		}, paidMonth},
		{"an ended trial with an estimated end on the day a month was bought", []billingrpc.ApplyRequest{
			month, estimated(sameDay), sameDayTrial, ended,
		}, paidMonth},
		{"a longer subscription after a payment with an estimated end", []billingrpc.ApplyRequest{
			month, estimated(nextDay), started,
		}, subscribed},
		{"a longer subscription dated seconds before a payment with an estimated end", []billingrpc.ApplyRequest{
			month, estimated(nextDay.Add(5 * time.Second)), started,
		}, subscribed},
		{"a trial inside a paid month", []billingrpc.ApplyRequest{month, trial}, paidMonth},
		{"a cancelled trial inside a paid month", []billingrpc.ApplyRequest{month, trial, cancelled}, paidMonth},
		{"an ended trial inside a paid month", []billingrpc.ApplyRequest{month, trial, cancelled, ended}, paidMonth},
		{"an ended trial whose cancellation had a later date", []billingrpc.ApplyRequest{month, trial, cancelledLater, ended},
			paidPlan{Status: user.StatusPaid, Until: &monthEnd, Pending: true}},
		{"a trial that becomes a longer subscription", []billingrpc.ApplyRequest{month, trial, converted}, subscribed},
	}
	for _, action := range []billingrpc.Action{billingrpc.ActionPaymentFailed, billingrpc.ActionCancelRequested,
		billingrpc.ActionCancelAborted, billingrpc.ActionRevoke} {
		undated := billingEvent(action, reference, trialEnd, nil)
		cases = append(cases, purchaseCase{"an undated " + string(action) + " of a trial inside a paid month",
			[]billingrpc.ApplyRequest{month, trial, undated}, paidMonth})
	}
	return cases
}

func lateAgreementCases(bought time.Time) []purchaseCase {
	monthEnd, yearEnd := bought.AddDate(0, 1, 0), bought.AddDate(1, 0, 0)
	trialEnd, agreementEnd := monthEnd.Add(-12*time.Hour), yearEnd.Add(-12*time.Hour)
	trialStart, agreementStart := trialEnd.AddDate(0, 0, -14), agreementEnd.AddDate(0, -1, 0)
	reference := "sub"
	month := billingEvent(billingrpc.ActionActivate, "", bought, &monthEnd)
	trialPayment := billingEvent(billingrpc.ActionActivate, reference, trialStart, &trialEnd)
	trialStarted := billingEvent(billingrpc.ActionActivate, reference, trialStart.Add(5*time.Second), &trialEnd)
	cancelled := billingEvent(billingrpc.ActionCancelRequested, reference, trialStart.Add(time.Hour), &trialEnd)
	endedDayAfter := func(start time.Time) billingrpc.ApplyRequest {
		end := start.AddDate(0, 0, 1)
		return billingEvent(billingrpc.ActionRevoke, reference, end, &end)
	}
	paidMonth := paidPlan{Status: user.StatusPaid, Until: &monthEnd}

	return []purchaseCase{
		{"a later trial that ends hours before a paid month", []billingrpc.ApplyRequest{
			month, trialPayment, endedDayAfter(trialStart),
		}, paidMonth},
		{"a later trial with a payment and a start event", []billingrpc.ApplyRequest{
			month, trialPayment, trialStarted, endedDayAfter(trialStart),
		}, paidMonth},
		{"a cancelled later trial that ends hours before a paid month", []billingrpc.ApplyRequest{
			month, trialPayment, trialStarted, cancelled,
		}, paidPlan{Status: user.StatusPaid, Until: &monthEnd, Pending: true}},
		{"a later agreement that ends hours before a paid year", []billingrpc.ApplyRequest{
			billingEvent(billingrpc.ActionActivate, "", bought, &yearEnd),
			billingEvent(billingrpc.ActionActivate, reference, agreementStart, &agreementEnd),
			endedDayAfter(agreementStart),
		}, paidPlan{Status: user.StatusPaid, Until: &yearEnd}},
	}
}

func storedAgreementCases(bought time.Time) []purchaseCase {
	nextDay, monthEnd, yearEnd := bought.AddDate(0, 0, 1), bought.AddDate(0, 1, 0), bought.AddDate(1, 0, 0)
	reference := "sub"
	month := billingEvent(billingrpc.ActionActivate, "", bought, &monthEnd)
	year := billingEvent(billingrpc.ActionActivate, reference, bought, &yearEnd)
	gift := billingEvent(billingrpc.ActionActivate, "", nextDay, &monthEnd)
	gift.GifterID = 7101
	beforeMonthEnd := monthEnd.Add(-5 * time.Second)
	started := billingEvent(billingrpc.ActionActivate, reference, bought.Add(5*time.Second), &beforeMonthEnd)

	return []purchaseCase{
		{"a payment and the start of its subscription seconds apart", []billingrpc.ApplyRequest{month, started},
			paidPlan{Status: user.StatusPaid, Until: &monthEnd, Reference: &reference}},
		{"a subscription that ends after a payment without a reference", []billingrpc.ApplyRequest{
			month, started, billingEvent(billingrpc.ActionRevoke, reference, nextDay, &nextDay),
		}, paidPlan{Status: user.StatusFree}},
		{"a plan switch that starts before the old agreement ends", []billingrpc.ApplyRequest{
			billingEvent(billingrpc.ActionActivate, "old", bought, &monthEnd),
			billingEvent(billingrpc.ActionActivate, reference, nextDay, &yearEnd),
			billingEvent(billingrpc.ActionRevoke, "old", nextDay, &nextDay),
		}, paidPlan{Status: user.StatusPaid, Until: &yearEnd, Reference: &reference}},
		{"a renewal sets the end of its own agreement", []billingrpc.ApplyRequest{
			year, billingEvent(billingrpc.ActionActivate, reference, nextDay, &monthEnd),
		}, paidPlan{Status: user.StatusPaid, Until: &monthEnd, Reference: &reference}},
		{"a shorter gift on a longer plan", []billingrpc.ApplyRequest{year, gift},
			paidPlan{Status: user.StatusPaid, Until: &yearEnd, Reference: &reference, Gifts: 1}},
		{"an agreement without a stored reference ends on its last day", []billingrpc.ApplyRequest{
			month, billingEvent(billingrpc.ActionRevoke, reference, monthEnd, &monthEnd),
		}, paidPlan{Status: user.StatusFree}},
		{"a refund for the period of an agreement without a stored reference", []billingrpc.ApplyRequest{
			month, billingEvent(billingrpc.ActionRevoke, reference, nextDay, &monthEnd),
		}, paidPlan{Status: user.StatusFree}},
		{"a declined renewal of an agreement without a stored reference", []billingrpc.ApplyRequest{
			month, billingEvent(billingrpc.ActionPaymentFailed, reference, monthEnd, &monthEnd),
		}, paidPlan{Status: user.StatusPaid, Until: &monthEnd, Failed: true}},
	}
}

func returnedPaymentCases(bought time.Time) []purchaseCase {
	nextDay, monthEnd, renewedEnd := bought.AddDate(0, 0, 1), bought.AddDate(0, 1, 0), bought.AddDate(0, 2, 0)
	reference := "sub"
	subscribed := billingEvent(billingrpc.ActionActivate, reference, bought, &monthEnd)
	refund := billingEvent(billingrpc.ActionRevoke, reference, nextDay, &monthEnd)
	refund.AgreementContinues = true
	unnamedRefund := refund
	unnamedRefund.RecurringReference = ""
	ended := billingEvent(billingrpc.ActionRevoke, reference, monthEnd, &monthEnd)
	renewed := billingEvent(billingrpc.ActionActivate, reference, monthEnd, &renewedEnd)
	agreementEnd, disputeEnd := bought.AddDate(0, 0, 2), bought.AddDate(0, 0, 3)
	endedDuringDispute := billingEvent(billingrpc.ActionRevoke, reference, agreementEnd, &agreementEnd)
	disputeOpened, disputeLost := refund, refund
	disputeLost.OccurredAt = disputeEnd
	disputeWon := billingEvent(billingrpc.ActionCancelAborted, reference, disputeEnd, &monthEnd)
	disputeWon.Reinstates = true
	unnamedWin := disputeWon
	unnamedWin.RecurringReference = ""
	free := paidPlan{Status: user.StatusFree}
	freeWithAgreement := paidPlan{Status: user.StatusFree, Reference: &reference}
	paidMonth := paidPlan{Status: user.StatusPaid, Until: &monthEnd}
	paidWithAgreement := paidPlan{Status: user.StatusPaid, Until: &monthEnd, Reference: &reference}
	renewedPlan := paidPlan{Status: user.StatusPaid, Until: &renewedEnd, Reference: &reference}
	cancelled := billingEvent(billingrpc.ActionCancelRequested, reference, agreementEnd, &monthEnd)

	return []purchaseCase{
		{"a won dispute", []billingrpc.ApplyRequest{subscribed, disputeOpened, disputeWon}, paidWithAgreement},
		{"a won dispute that does not name the agreement", []billingrpc.ApplyRequest{subscribed, disputeOpened, unnamedWin}, paidWithAgreement},
		{"a dispute won after the agreement ended", []billingrpc.ApplyRequest{subscribed, disputeOpened, endedDuringDispute, disputeWon}, paidMonth},
		{"an end older than the won dispute", []billingrpc.ApplyRequest{subscribed, disputeOpened, disputeWon, endedDuringDispute}, paidMonth},
		{"an end before the older dispute and its win", []billingrpc.ApplyRequest{subscribed, endedDuringDispute, disputeOpened, disputeWon}, paidMonth},
		{"the end of an agreement after a won dispute", []billingrpc.ApplyRequest{subscribed, disputeOpened, disputeWon, ended}, free},
		{"the end of an agreement after a lost dispute", []billingrpc.ApplyRequest{subscribed, disputeOpened, disputeLost, ended}, free},
		{"an end older than the lost dispute", []billingrpc.ApplyRequest{subscribed, disputeLost, endedDuringDispute}, free},
		{"a refund of an agreement payment", []billingrpc.ApplyRequest{subscribed, refund}, freeWithAgreement},
		{"a refund that does not name the agreement", []billingrpc.ApplyRequest{subscribed, unnamedRefund}, freeWithAgreement},
		{"the end of an agreement after a refund", []billingrpc.ApplyRequest{subscribed, refund, ended}, free},
		{"a renewal after a refund", []billingrpc.ApplyRequest{subscribed, refund, renewed}, renewedPlan},
		{"a refund older than the cancellation of its agreement", []billingrpc.ApplyRequest{subscribed, cancelled, refund}, freeWithAgreement},
		{"a dispute older than a cancellation and won later", []billingrpc.ApplyRequest{subscribed, cancelled, disputeOpened, disputeWon}, paidWithAgreement},
		{"a refund of the first month older than the renewal", []billingrpc.ApplyRequest{subscribed, renewed, refund}, renewedPlan},
	}
}

func TestApplyBillingKeepsTheLongestPaidPlan(t *testing.T) {
	bought := time.Now().UTC().Truncate(time.Second).AddDate(0, 0, -16)
	for _, tc := range slices.Concat(secondAgreementCases(bought), lateAgreementCases(bought), storedAgreementCases(bought), returnedPaymentCases(bought)) {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			h := newCorrectnessHarness(t, "sqlite")
			recipient := h.registerGiftPair(t).UserID

			for i, event := range tc.events {
				event.UserID, event.EventID = recipient, fmt.Sprintf("evt-%d", i)
				_, err := h.repo.ApplyBilling(ctx, event)
				require.NoError(t, err)
			}

			row := h.client.User.GetX(ctx, recipient)
			assert.Equal(t, tc.want, paidPlan{row.Status, row.SubscriptionExpiresAt, row.SubscriptionRef,
				row.SubscriptionCancelPending, row.SubscriptionPaymentFailed, h.billingState(t).Gifts})
		})
	}
}

func TestApplyBillingKeepsALongerStaffPlan(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	month, year, reference := now.AddDate(0, 1, 0), now.AddDate(1, 0, 0), "sub"
	afterStaff, beforeStaff := now.Add(time.Minute), now.Add(-time.Hour)
	cases := []struct {
		name           string
		purchasedAt    time.Time
		staffUntil     time.Time
		purchasedUntil *time.Time
		wantSource     string
		wantUntil      time.Time
		wantReference  *string
		wantAfterEnd   user.Status
	}{
		{"purchase within the staff plan", afterStaff, year, &month, "admin", year, &reference, user.StatusPaid},
		{"purchase without an expiry", afterStaff, year, nil, "admin", year, &reference, user.StatusPaid},
		{"purchase ending seconds before the staff plan", afterStaff, month.Add(5 * time.Second), &month, "admin", month.Add(5 * time.Second), &reference, user.StatusPaid},
		{"purchase ending with the staff plan", afterStaff, month, &month, "tebex", month, &reference, user.StatusFree},
		{"purchase outlasting the staff plan", afterStaff, month, &year, "tebex", year, &reference, user.StatusFree},
		{"purchase after the staff plan lapsed", afterStaff, now.Add(-time.Minute), &month, "tebex", month, &reference, user.StatusFree},
		{"earlier purchase reported within the staff plan", beforeStaff, year, &month, "admin", year, &reference, user.StatusPaid},
		{"earlier purchase outlasting the staff plan", beforeStaff, month, &year, "tebex", year, &reference, user.StatusFree},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			forUsersStorage(t, func(t *testing.T, h correctnessHarness) {
				ctx := t.Context()
				purchase := h.registerGiftPair(t)
				purchase.OccurredAt = tc.purchasedAt
				purchase.ExpiresAt, purchase.RecurringReference = tc.purchasedUntil, reference
				require.NoError(t, h.repo.SetAdminStatus(ctx, purchase.UserID, user.StatusPaid, &year))
				h.client.User.UpdateOneID(purchase.UserID).SetSubscriptionExpiresAt(tc.staffUntil).ExecX(ctx)

				applied, err := h.repo.ApplyBilling(ctx, purchase)

				require.NoError(t, err)
				row := h.client.User.GetX(ctx, purchase.UserID)
				assert.Equal(t, []any{true, tc.wantSource, &tc.wantUntil, tc.wantReference, &purchase.EventID},
					[]any{applied, row.SubscriptionSource, row.SubscriptionExpiresAt, row.SubscriptionRef, row.BillingEventID})
				assert.Equal(t, billingState{user.StatusPaid, 1, 1}, h.billingState(t))

				end := purchase
				end.EventID, end.Action = "b-end", billingrpc.ActionRevoke
				end.OccurredAt = purchase.OccurredAt.Add(time.Minute)
				_, err = h.repo.ApplyBilling(ctx, end)
				require.NoError(t, err)
				assert.Equal(t, tc.wantAfterEnd, h.client.User.GetX(ctx, purchase.UserID).Status)
			})
		})
	}
}

func TestApplyBillingKeepsAStaffPlanUntilTheAgreementIsDated(t *testing.T) {
	ctx, h := t.Context(), newCorrectnessHarness(t, "sqlite")
	payment := h.registerGiftPair(t)
	payment.OccurredAt = payment.OccurredAt.Add(time.Minute)
	staffUntil, agreementEnd, reference := payment.OccurredAt.AddDate(0, 0, 10), payment.OccurredAt.AddDate(0, 1, 0), "sub"
	payment.GifterID, payment.RecurringReference = 0, reference
	payment.ExpiresAt, payment.ExpiryEstimated = &agreementEnd, true
	started := payment
	started.EventID, started.ExpiryEstimated = "b-started", false
	require.NoError(t, h.repo.SetAdminStatus(ctx, payment.UserID, user.StatusPaid, &staffUntil))

	for _, step := range []struct {
		event         billingrpc.ApplyRequest
		wantSource    string
		wantReference *string
	}{
		{payment, "admin", nil},
		{started, "tebex", &reference},
	} {
		_, err := h.repo.ApplyBilling(ctx, step.event)
		require.NoError(t, err)
		row := h.client.User.GetX(ctx, payment.UserID)
		assert.Equal(t, []any{step.wantSource, step.wantReference}, []any{row.SubscriptionSource, row.SubscriptionRef}, step.event.EventID)
	}
}

func TestApplyBillingDuringVIPStoresOnlyADatedAgreement(t *testing.T) {
	bought, reference := time.Now().UTC().Truncate(time.Second).Add(time.Minute), "sub"
	monthEnd := bought.AddDate(0, 1, 0)
	started := billingEvent(billingrpc.ActionActivate, reference, bought, &monthEnd)
	estimated, oneOff := started, billingEvent(billingrpc.ActionActivate, "", bought, &monthEnd)
	estimated.ExpiryEstimated = true
	startedBeforeVIP := started
	startedBeforeVIP.OccurredAt = bought.Add(-time.Hour)
	gift := oneOff
	gift.GifterID = 7101
	for _, tc := range []struct {
		name          string
		event         billingrpc.ApplyRequest
		wantApplied   bool
		wantReference *string
	}{
		{"start of an agreement", started, true, &reference},
		{"start of an agreement bought before VIP", startedBeforeVIP, true, &reference},
		{"agreement payment with an estimated end", estimated, false, nil},
		{"one-off purchase", oneOff, false, nil},
		{"gift", gift, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, h := t.Context(), newCorrectnessHarness(t, "sqlite")
			tc.event.UserID, tc.event.EventID = h.registerGiftPair(t).UserID, "during-vip"
			require.NoError(t, h.repo.SetAdminStatus(ctx, tc.event.UserID, user.StatusVip, nil))

			applied, err := h.repo.ApplyBilling(ctx, tc.event)

			require.NoError(t, err)
			row := h.client.User.GetX(ctx, tc.event.UserID)
			assert.Equal(t, []any{tc.wantApplied, user.StatusVip, "", tc.wantReference},
				[]any{applied, row.Status, row.SubscriptionSource, row.SubscriptionRef})
		})
	}
}

func TestExpireSubscriptionsHonorsTebexGrace(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()
	now := time.Date(2026, 7, 2, 12, 0, 0, 0, time.UTC)

	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 3003, Username: "AdminGrant", DisplayName: "AdminGrant", Email: "admin@example.com"}))
	adminExpiry := now.Add(-time.Minute)
	require.NoError(t, repo.SetAdminStatus(ctx, 3003, user.StatusPaid, ptrTime(time.Now().Add(time.Hour))))
	require.NoError(t, client.User.UpdateOneID(3003).SetSubscriptionExpiresAt(adminExpiry).Exec(ctx))

	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 4004, Username: "TebexGrace", DisplayName: "TebexGrace", Email: "tebex@example.com"}))
	tebexExpiry, reference := now.Add(-time.Hour), "tbx-r-4004"
	_, err := repo.ApplyBilling(ctx, billingrpc.ApplyRequest{
		UserID: 4004, EventID: "evt-tebex", Action: billingrpc.ActionActivate,
		OccurredAt: now.Add(-48 * time.Hour), ExpiresAt: &tebexExpiry, RecurringReference: reference,
	})
	require.NoError(t, err)

	count, err := repo.ExpireSubscriptions(ctx, now, 24*time.Hour)
	require.NoError(t, err)
	assert.Equal(t, 1, count)

	admin, _ := repo.Get(ctx, 3003)
	tebex, _ := repo.Get(ctx, 4004)
	assert.Equal(t, "free", admin.Status)
	assert.Equal(t, "paid", tebex.Status)

	count, err = repo.ExpireSubscriptions(ctx, now.Add(24*time.Hour), 24*time.Hour)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
	tebex, _ = repo.Get(ctx, 4004)
	assert.Equal(t, []any{"free", &reference}, []any{tebex.Status, tebex.SubscriptionRef})

	_, err = repo.ApplyBilling(ctx, billingrpc.ApplyRequest{
		UserID: 4004, EventID: "evt-ended", Action: billingrpc.ActionRevoke,
		OccurredAt: now.Add(48 * time.Hour), RecurringReference: reference,
	})
	require.NoError(t, err)
	tebex, _ = repo.Get(ctx, 4004)
	assert.Equal(t, []any{"free", (*string)(nil)}, []any{tebex.Status, tebex.SubscriptionRef})
}

func TestApplyBillingPaymentFailedLifecycle(t *testing.T) {
	steps := []struct {
		name       string
		action     billingrpc.Action
		reference  string
		wantFailed bool
		wantStatus string
	}{
		{"failure flags paid user", billingrpc.ActionPaymentFailed, "tbx-r-7", true, "paid"},
		{"other agreement failure ignored", billingrpc.ActionPaymentFailed, "tbx-r-other", true, "paid"},
		{"cancel request keeps flag", billingrpc.ActionCancelRequested, "tbx-r-7", true, "paid"},
		{"renewal clears flag", billingrpc.ActionActivate, "tbx-r-7", false, "paid"},
		{"failure again", billingrpc.ActionPaymentFailed, "tbx-r-7", true, "paid"},
		{"end clears flag", billingrpc.ActionRevoke, "tbx-r-7", false, "free"},
		{"failure on free user ignored", billingrpc.ActionPaymentFailed, "tbx-r-7", false, "free"},
	}
	_, _, repo := setup(t)
	ctx := context.Background()
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 7007, Username: "Bagel", DisplayName: "Bagel", Email: "bagel@example.com"}))

	at := time.Now().Add(-time.Hour)
	_, err := repo.ApplyBilling(ctx, billingrpc.ApplyRequest{
		UserID: 7007, EventID: "evt-start", Action: billingrpc.ActionActivate, OccurredAt: at, RecurringReference: "tbx-r-7",
	})
	require.NoError(t, err)

	for i, step := range steps {
		at = at.Add(time.Minute)
		_, err := repo.ApplyBilling(ctx, billingrpc.ApplyRequest{
			UserID: 7007, EventID: fmt.Sprintf("evt-%d", i), Action: step.action, OccurredAt: at, RecurringReference: step.reference,
		})
		require.NoError(t, err, step.name)
		view, err := repo.Get(ctx, 7007)
		require.NoError(t, err, step.name)
		assert.Equal(t, step.wantFailed, view.SubscriptionPaymentFailed, step.name)
		assert.Equal(t, step.wantStatus, view.Status, step.name)
	}
}
