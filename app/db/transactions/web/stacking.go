// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package web

import (
	"cmp"
	"slices"
	"time"
)

func (h paymentHistory) oneTimePurchases() []*loggedPayment {
	var purchases []*loggedPayment
	for _, p := range h.payments {
		if p.oneTime() {
			purchases = append(purchases, p)
		}
	}
	slices.SortFunc(purchases, func(a, b *loggedPayment) int {
		return cmp.Or(a.boughtAt.Compare(b.boughtAt), cmp.Compare(a.transactionID, b.transactionID))
	})
	return purchases
}

func (h paymentHistory) stackEnd(counted func(*loggedPayment) bool) *time.Time {
	var end *time.Time
	for _, p := range h.oneTimePurchases() {
		if counted(p) {
			end = p.endAfter(end)
		}
	}
	return end
}

// A refund dated after the stacked period of its purchase returns nothing: that time was already used.
func (h paymentHistory) dropLateRefunds() {
	for _, p := range h.payments {
		p.dropRefundIf(p.refundIgnored && !p.oneTime())
	}
	var previousEnd *time.Time
	for _, p := range h.oneTimePurchases() {
		end := p.endAfter(previousEnd)
		p.dropRefundIf(p.refundedAt != nil && !p.refundedAt.Before(*end))
		if h.stillPaid(p) {
			previousEnd = end
		}
	}
}

func (p *loggedPayment) dropRefundIf(late bool) {
	if !late {
		return
	}
	p.eventTypes = slices.DeleteFunc(p.eventTypes, func(kind string) bool { return kind == eventPaymentRefunded })
}

func (p *loggedPayment) endAfter(previousEnd *time.Time) *time.Time {
	if previousEnd == nil || !previousEnd.After(p.boughtAt) {
		return p.coversUntil
	}
	end := previousEnd.Add(p.coversUntil.Sub(p.boughtAt))
	return &end
}

func (p *loggedPayment) oneTime() bool {
	return p.agreement == "" && p.coversUntil != nil
}
