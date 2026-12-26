// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package web

import (
	"cmp"
	"context"
	"slices"
	"time"
)

type purchaseSlot struct {
	payment *loggedPayment
	end     time.Time
}

func (h paymentHistory) stack(counted func(*loggedPayment) bool) []purchaseSlot {
	var purchases []*loggedPayment
	for _, p := range h.payments {
		if p.oneTime() && counted(p) {
			purchases = append(purchases, p)
		}
	}
	slices.SortFunc(purchases, func(a, b *loggedPayment) int {
		return cmp.Or(a.boughtAt.Compare(b.boughtAt), cmp.Compare(a.transactionID, b.transactionID))
	})
	slots := make([]purchaseSlot, 0, len(purchases))
	var previousEnd time.Time
	for _, p := range purchases {
		previousEnd = p.endAfter(previousEnd)
		slots = append(slots, purchaseSlot{payment: p, end: previousEnd})
	}
	return slots
}

func (p *loggedPayment) endAfter(previousEnd time.Time) time.Time {
	if previousEnd.After(p.boughtAt) {
		return previousEnd.Add(p.coversUntil.Sub(p.boughtAt))
	}
	return *p.coversUntil
}

func (p *loggedPayment) oneTime() bool {
	return p.agreement == "" && p.coversUntil != nil
}

func stackEnd(slots []purchaseSlot) *time.Time {
	if len(slots) == 0 {
		return nil
	}
	return &slots[len(slots)-1].end
}

type stackedPurchase struct {
	ownEnd *time.Time
	allEnd *time.Time
}

func (s *Server) stackedPurchase(ctx context.Context, payment recordablePayment) (stackedPurchase, error) {
	unstacked := stackedPurchase{ownEnd: payment.ExpiresAt, allEnd: payment.ExpiresAt}
	if payment.RecurringReference != "" {
		return unstacked, nil
	}
	history, err := s.paymentHistory(ctx, payment.UserID)
	if err != nil {
		return unstacked, err
	}
	own := history.payment(payment.TransactionID)
	if !own.oneTime() {
		return unstacked, nil
	}
	slots := history.stack(func(p *loggedPayment) bool { return p == own || history.stillPaid(p) })
	at := slices.IndexFunc(slots, func(slot purchaseSlot) bool { return slot.payment == own })
	return stackedPurchase{ownEnd: &slots[at].end, allEnd: stackEnd(slots)}, nil
}
