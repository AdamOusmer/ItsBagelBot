// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"time"

	"ItsBagelBot/app/db/users/ent/user"
	billingrpc "ItsBagelBot/internal/domain/rpc/billing"
)

func secondPurchaseCases(bought time.Time) []purchaseCase {
	sameDay := bought.Add(9 * time.Hour)
	firstEnd, secondEnd := bought.AddDate(0, 1, 0), sameDay.AddDate(0, 1, 0)
	first := billingEvent(billingrpc.ActionActivate, "", bought, &firstEnd)
	second := billingEvent(billingrpc.ActionActivate, "", sameDay, &secondEnd)
	returned := func(end, otherEnd *time.Time) billingrpc.ApplyRequest {
		refund := billingEvent(billingrpc.ActionRevoke, "", sameDay.Add(time.Hour), end)
		refund.AgreementContinues, refund.OtherPaidUntil = true, otherEnd
		return refund
	}
	won := billingEvent(billingrpc.ActionCancelAborted, "", sameDay.Add(2*time.Hour), &secondEnd)
	won.Reinstates = true
	past := bought.Add(-time.Hour)
	paidUntil := func(end *time.Time) paidPlan { return paidPlan{Status: user.StatusPaid, Until: end} }

	late := returned(&firstEnd, nil)
	late.OccurredAt = sameDay.Add(30 * time.Minute)
	lateBesideAnother := returned(&firstEnd, &secondEnd)
	lateBesideAnother.OccurredAt = bought.Add(time.Hour)

	return []purchaseCase{
		{"both are returned and the older return arrives last", []billingrpc.ApplyRequest{first, second, returned(&secondEnd, &firstEnd), late},
			paidPlan{Status: user.StatusFree}},
		{"a purchase arrives after the other one was returned", []billingrpc.ApplyRequest{first, returned(&firstEnd, nil), second}, paidUntil(&secondEnd)},
		{"an older return arrives after another purchase", []billingrpc.ApplyRequest{first, second, lateBesideAnother}, paidUntil(&secondEnd)},
		{"the first of two purchases is returned", []billingrpc.ApplyRequest{first, second, returned(&firstEnd, &secondEnd)}, paidUntil(&secondEnd)},
		{"the second of two purchases is returned", []billingrpc.ApplyRequest{first, second, returned(&secondEnd, &firstEnd)}, paidUntil(&firstEnd)},
		{"both purchases are returned", []billingrpc.ApplyRequest{first, second, returned(&secondEnd, &firstEnd), returned(&firstEnd, nil)},
			paidPlan{Status: user.StatusFree}},
		{"the other purchase is over", []billingrpc.ApplyRequest{first, returned(&firstEnd, &past)}, paidPlan{Status: user.StatusFree}},
		{"a won dispute gives back the longer purchase", []billingrpc.ApplyRequest{first, second, returned(&secondEnd, &firstEnd), won}, paidUntil(&secondEnd)},
	}
}

func purchaseBesideAgreementCases(bought time.Time) []purchaseCase {
	later := bought.Add(9 * time.Hour)
	agreementEnd, purchaseEnd := bought.AddDate(0, 1, 0), later.AddDate(0, 1, 0)
	agreement := billingEvent(billingrpc.ActionActivate, "sub", bought, &agreementEnd)
	purchase := billingEvent(billingrpc.ActionActivate, "", later, &purchaseEnd)
	cancelled := billingEvent(billingrpc.ActionCancelRequested, "sub", later.Add(time.Minute), &purchaseEnd)
	returned := func(reference string, end, otherEnd *time.Time) billingrpc.ApplyRequest {
		refund := billingEvent(billingrpc.ActionRevoke, reference, later.Add(time.Hour), end)
		refund.AgreementContinues, refund.OtherPaidUntil = true, otherEnd
		return refund
	}
	occurred := later.Add(time.Hour)
	ended := billingEvent(billingrpc.ActionRevoke, "sub", occurred, &occurred)
	ended.OtherPaidUntil = &purchaseEnd
	won := billingEvent(billingrpc.ActionCancelAborted, "", later.Add(2*time.Hour), &purchaseEnd)
	won.Reinstates = true
	reference := "sub"

	return []purchaseCase{
		{"the purchase is returned while the agreement runs", []billingrpc.ApplyRequest{agreement, purchase, returned("", &purchaseEnd, &agreementEnd)},
			paidPlan{Status: user.StatusPaid, Until: &agreementEnd, Reference: &reference}},
		{"the agreement payment is returned while the purchase runs", []billingrpc.ApplyRequest{agreement, purchase, returned("sub", &agreementEnd, &purchaseEnd)},
			paidPlan{Status: user.StatusPaid, Until: &purchaseEnd, Reference: &reference}},
		{"the agreement ends while the purchase runs", []billingrpc.ApplyRequest{agreement, purchase, ended},
			paidPlan{Status: user.StatusPaid, Until: &purchaseEnd}},
		{"a returned purchase keeps the cancellation of the agreement", []billingrpc.ApplyRequest{agreement, purchase, cancelled, returned("", &purchaseEnd, &agreementEnd)},
			paidPlan{Status: user.StatusPaid, Until: &agreementEnd, Reference: &reference, Pending: true}},
		{"a won dispute gives back the longer purchase beside an agreement", []billingrpc.ApplyRequest{agreement, purchase, returned("", &purchaseEnd, &agreementEnd), won},
			paidPlan{Status: user.StatusPaid, Until: &purchaseEnd, Reference: &reference}},
	}
}
