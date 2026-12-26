// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"fmt"
	"testing"
	"time"

	"ItsBagelBot/app/db/users/ent/user"
	billingrpc "ItsBagelBot/internal/domain/rpc/billing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
		{"purchase ending with the staff plan", afterStaff, month, &month, "tebex", month, &reference, user.StatusPaid},
		{"purchase outlasting the staff plan", afterStaff, month, &year, "tebex", year, &reference, user.StatusPaid},
		{"purchase after the staff plan lapsed", afterStaff, now.Add(-time.Minute), &month, "tebex", month, &reference, user.StatusFree},
		{"earlier purchase reported within the staff plan", beforeStaff, year, &month, "admin", year, &reference, user.StatusPaid},
		{"earlier purchase outlasting the staff plan", beforeStaff, month, &year, "tebex", year, &reference, user.StatusPaid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			forUsersStorage(t, func(t *testing.T, h correctnessHarness) {
				ctx := t.Context()
				purchase := h.registerGiftPair(t)
				purchase.OccurredAt = tc.purchasedAt
				purchase.ExpiresAt, purchase.RecurringReference = tc.purchasedUntil, reference
				require.NoError(t, h.repo.SetAdminStatus(ctx, purchase.UserID, user.StatusPaid, &year))
				h.client.User.UpdateOneID(purchase.UserID).SetSubscriptionExpiresAt(tc.staffUntil).SetStaffPaidUntil(tc.staffUntil).ExecX(ctx)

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

func TestSettlingAfterAStaffChange(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	staffUntil := now.AddDate(0, 0, 20)
	paidUntil := staffUntil.Add(time.Hour)
	before, after := now.Add(-time.Hour), now.Add(time.Minute)
	for _, tc := range []struct {
		name       string
		staffSet   user.Status
		lastPaid   time.Time
		wantStatus user.Status
		wantUntil  *time.Time
	}{
		{"free, nothing bought since", user.StatusFree, before, user.StatusFree, nil},
		{"free, bought since", user.StatusFree, after, user.StatusPaid, &paidUntil},
		{"paid, nothing bought since", user.StatusPaid, before, user.StatusPaid, &staffUntil},
		{"paid, bought longer since", user.StatusPaid, after, user.StatusPaid, &paidUntil},
		{"vip, bought since", user.StatusVip, after, user.StatusVip, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, h := t.Context(), newCorrectnessHarness(t, "sqlite")
			settle := billingEvent(billingrpc.ActionSettle, "", tc.lastPaid, nil)
			settle.UserID, settle.EventID = h.registerGiftPair(t).UserID, "evt"
			settle.OtherPaidUntil, settle.OtherPaidKnown = &paidUntil, true
			require.NoError(t, h.repo.SetAdminStatus(ctx, settle.UserID, tc.staffSet, &staffUntil))

			_, err := h.repo.ApplyBilling(ctx, settle)

			require.NoError(t, err)
			row := h.client.User.GetX(ctx, settle.UserID)
			assert.Equal(t, tc.wantStatus, row.Status)
			assert.Equal(t, tc.wantUntil, row.SubscriptionExpiresAt)
		})
	}
}

func TestStaffPlanReturnsAfterALongerPurchase(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	staffUntil, bought := now.AddDate(0, 0, 20), now.Add(time.Minute)
	purchaseEnd := bought.AddDate(0, 1, 0)
	purchase := billingEvent(billingrpc.ActionActivate, "", bought, &purchaseEnd)
	refund := billingEvent(billingrpc.ActionRevoke, "", bought.Add(time.Hour), &purchaseEnd)
	for _, tc := range []struct {
		name       string
		staffSet   user.Status
		wantStatus user.Status
		wantUntil  *time.Time
	}{
		{"granted by staff", user.StatusPaid, user.StatusPaid, &staffUntil},
		{"withdrawn by staff before the purchase", user.StatusFree, user.StatusFree, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, h := t.Context(), newCorrectnessHarness(t, "sqlite")
			id := h.registerGiftPair(t).UserID
			for _, status := range []user.Status{user.StatusPaid, tc.staffSet} {
				require.NoError(t, h.repo.SetAdminStatus(ctx, id, status, &staffUntil))
			}
			for i, event := range []billingrpc.ApplyRequest{purchase, refund} {
				event.UserID, event.EventID = id, fmt.Sprintf("evt-%d", i)
				_, err := h.repo.ApplyBilling(ctx, event)
				require.NoError(t, err)
			}
			row := h.client.User.GetX(ctx, id)
			assert.Equal(t, tc.wantStatus, row.Status)
			assert.Equal(t, tc.wantUntil, row.SubscriptionExpiresAt)
		})
	}
}
