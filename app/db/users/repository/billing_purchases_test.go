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

	stackedEnd := secondEnd.AddDate(0, 1, 0)
	stacked := func(purchase billingrpc.ApplyRequest) billingrpc.ApplyRequest {
		purchase.ExpiresAt = &stackedEnd
		return purchase
	}
	stackedReturn := returned(&stackedEnd, &secondEnd)
	stackedReturn.OtherPaidKnown, stackedReturn.CountedEvents = true, []string{"evt-0", "evt-1", "evt-2"}
	overAlready := second
	overAlready.ExpiresAt = &past
	recounted := second
	recounted.OtherPaidKnown, recounted.CountedEvents = true, []string{"evt-0", "evt-1"}

	return []purchaseCase{
		{"a purchase that counted every payment sets the end", []billingrpc.ApplyRequest{stacked(first), recounted}, paidUntil(&secondEnd)},
		{"the older purchase arrives when the plan is just over", []billingrpc.ApplyRequest{overAlready, stacked(first)}, paidUntil(&stackedEnd)},
		{"the second purchase adds its month", []billingrpc.ApplyRequest{first, stacked(second)}, paidUntil(&stackedEnd)},
		{"the older of two stacked purchases arrives last", []billingrpc.ApplyRequest{second, stacked(first)}, paidUntil(&stackedEnd)},
		{"one of two stacked purchases is returned", []billingrpc.ApplyRequest{first, stacked(second), stackedReturn}, paidUntil(&secondEnd)},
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
	settled := func(named string, hours int, otherEnd *time.Time) billingrpc.ApplyRequest {
		refund := returned(named, &purchaseEnd, otherEnd)
		refund.OccurredAt, refund.OtherPaidKnown = later.Add(time.Duration(hours)*time.Hour), true
		refund.CountedEvents = []string{"evt-0", "evt-1", "evt-2", "evt-3", "evt-4"}
		return refund
	}
	endedOther := settled("sub-2", 1, &agreementEnd)
	endedOther.AgreementContinues = false
	longerEnd := purchaseEnd.AddDate(0, 0, 5)
	longer := billingEvent(billingrpc.ActionActivate, "sub", later.Add(time.Minute), &longerEnd)
	endedAfterDispute := settled("sub", 2, &purchaseEnd)
	endedAfterDispute.AgreementContinues = false
	uncounted := settled("", 0, nil)
	uncounted.OccurredAt, uncounted.CountedEvents = later.Add(time.Second), []string{"evt-0"}
	wonAgreement := billingEvent(billingrpc.ActionCancelAborted, "sub", later.Add(3*time.Hour), &longerEnd)
	wonAgreement.Reinstates = true

	return []purchaseCase{
		{"the purchase is returned while the agreement runs", []billingrpc.ApplyRequest{agreement, purchase, returned("", &purchaseEnd, &agreementEnd)},
			paidPlan{Status: user.StatusPaid, Until: &agreementEnd, Reference: &reference}},
		{"the agreement payment is returned while the purchase runs", []billingrpc.ApplyRequest{agreement, purchase, returned("sub", &agreementEnd, &purchaseEnd)},
			paidPlan{Status: user.StatusPaid, Until: &purchaseEnd, Reference: &reference}},
		{"the agreement ends while the purchase runs", []billingrpc.ApplyRequest{agreement, purchase, ended},
			paidPlan{Status: user.StatusPaid, Until: &purchaseEnd}},
		{"a returned purchase keeps the cancellation of the agreement", []billingrpc.ApplyRequest{agreement, purchase, cancelled, returned("", &purchaseEnd, &agreementEnd)},
			paidPlan{Status: user.StatusPaid, Until: &agreementEnd, Reference: &reference, Pending: true}},
		{"both are returned and the agreement payment goes first", []billingrpc.ApplyRequest{agreement, purchase, settled("sub", 1, &purchaseEnd), settled("", 2, nil)},
			paidPlan{Status: user.StatusFree, Reference: &reference}},
		{"both are returned and the older return arrives last", []billingrpc.ApplyRequest{agreement, purchase, settled("sub", 2, &purchaseEnd), settled("", 1, nil)},
			paidPlan{Status: user.StatusFree, Reference: &reference}},
		{"a won dispute arrives after a later return", []billingrpc.ApplyRequest{purchase, longer, settled("sub", 2, &purchaseEnd), settled("", 4, nil), wonAgreement},
			paidPlan{Status: user.StatusPaid, Until: &longerEnd, Reference: &reference}},
		{"a purchase the return did not count keeps running", []billingrpc.ApplyRequest{purchase, longer, uncounted},
			paidPlan{Status: user.StatusPaid, Until: &longerEnd, Reference: &reference}},
		{"another agreement ends while the stored one runs", []billingrpc.ApplyRequest{agreement, endedOther},
			paidPlan{Status: user.StatusPaid, Until: &agreementEnd, Reference: &reference}},
		{"a won dispute gives back the longer period of an agreement that ended", []billingrpc.ApplyRequest{purchase, longer, settled("sub", 1, &purchaseEnd), endedAfterDispute, wonAgreement},
			paidPlan{Status: user.StatusPaid, Until: &longerEnd}},
		{"a won dispute gives back the longer purchase beside an agreement", []billingrpc.ApplyRequest{agreement, purchase, returned("", &purchaseEnd, &agreementEnd), won},
			paidPlan{Status: user.StatusPaid, Until: &purchaseEnd, Reference: &reference}},
	}
}

func agreementStateCases(bought time.Time) []purchaseCase {
	later, reference := bought.Add(9*time.Hour), "sub"
	agreementEnd, purchaseEnd := bought.AddDate(0, 1, 0), later.AddDate(0, 1, 0)
	longerEnd := purchaseEnd.AddDate(0, 0, 5)
	agreement := billingEvent(billingrpc.ActionActivate, reference, bought, &agreementEnd)
	purchase := billingEvent(billingrpc.ActionActivate, "", later, &purchaseEnd)
	won := billingEvent(billingrpc.ActionCancelAborted, "", later.Add(2*time.Hour), &purchaseEnd)
	won.Reinstates = true
	returned := func(reference string, end *time.Time) billingrpc.ApplyRequest {
		refund := billingEvent(billingrpc.ActionRevoke, reference, later.Add(time.Hour), end)
		refund.AgreementContinues = true
		return refund
	}
	bothReturned := returned("", &purchaseEnd)
	bothReturned.OtherPaidKnown = true
	knowing := func(req billingrpc.ApplyRequest, state billingrpc.AgreementState) billingrpc.ApplyRequest {
		req.Agreement, req.CountedEvents = &state, []string{"evt-0", "evt-1", "evt-2"}
		return req
	}
	troubled := billingrpc.AgreementState{Reference: "sub", CancelPending: true, PaymentFailed: true}
	troubledUntil := func(end *time.Time) paidPlan {
		return paidPlan{Status: user.StatusPaid, Until: end, Reference: &reference, Pending: true, Failed: true}
	}
	settlement := func(until *time.Time) billingrpc.ApplyRequest {
		req := knowing(billingEvent(billingrpc.ActionSettle, "", later, nil), troubled)
		req.OtherPaidUntil, req.OtherPaidKnown = until, true
		return req
	}
	refunded := returned("sub", &agreementEnd)
	staleRequest := billingEvent(billingrpc.ActionCancelRequested, "sub", bought.Add(time.Hour), &agreementEnd)
	lateAgreement := billingEvent(billingrpc.ActionActivate, "sub", bought, &longerEnd)

	return []purchaseCase{
		{"a purchase keeps the state of the agreement", []billingrpc.ApplyRequest{agreement, knowing(purchase, troubled)}, troubledUntil(&purchaseEnd)},
		{"a won dispute after a refund restores the state", []billingrpc.ApplyRequest{agreement, refunded, knowing(won, troubled)}, troubledUntil(&purchaseEnd)},
		{"an agreement arrives after a newer purchase", []billingrpc.ApplyRequest{purchase, knowing(lateAgreement, troubled)}, troubledUntil(&longerEnd)},
		{"a skipped event still brings the state", []billingrpc.ApplyRequest{agreement, purchase, knowing(staleRequest, troubled)}, troubledUntil(&purchaseEnd)},
		{"the log says the plan ends earlier", []billingrpc.ApplyRequest{agreement, purchase, settlement(&agreementEnd)}, troubledUntil(&agreementEnd)},
		{"the log has nothing paid", []billingrpc.ApplyRequest{agreement, purchase, settlement(nil)},
			paidPlan{Status: user.StatusFree, Reference: &reference}},
		{"the log has a purchase the refund missed", []billingrpc.ApplyRequest{agreement, refunded, settlement(&purchaseEnd)}, troubledUntil(&purchaseEnd)},
		{"every agreement has ended", []billingrpc.ApplyRequest{agreement, purchase, knowing(staleRequest, billingrpc.AgreementState{})},
			paidPlan{Status: user.StatusPaid, Until: &purchaseEnd}},
		{"a free account keeps the reference only", []billingrpc.ApplyRequest{agreement, purchase, knowing(bothReturned, troubled)},
			paidPlan{Status: user.StatusFree, Reference: &reference}},
	}
}
