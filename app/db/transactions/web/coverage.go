// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package web

import (
	"context"
	"strings"
	"time"

	"ItsBagelBot/app/db/transactions/repository"
	billingrpc "ItsBagelBot/internal/domain/rpc/billing"
)

func purchaseCoverage(audit eventAudit) *time.Time {
	if audit.event.Type != eventPaymentCompleted || audit.payment.RecurringReference != "" {
		return nil
	}
	return audit.payment.ExpiresAt
}

type returnedPurchase struct {
	coversUntil    *time.Time
	otherPaidUntil *time.Time
}

func (s *Server) returnedPurchase(ctx context.Context, returned recordablePayment, action billingrpc.Action) (returnedPurchase, error) {
	if action != billingrpc.ActionRevoke || returned.RecurringReference != "" {
		return returnedPurchase{}, nil
	}
	events, err := s.store.UserPaymentEvents(ctx, returned.UserID)
	if err != nil {
		return returnedPurchase{}, err
	}
	purchases := map[string]*purchase{returned.TransactionID: {}}
	for _, event := range events {
		if purchases[event.TransactionID] == nil {
			purchases[event.TransactionID] = &purchase{}
		}
		purchases[event.TransactionID].record(event)
	}
	coversUntil := purchases[returned.TransactionID].coversUntil
	delete(purchases, returned.TransactionID)
	return returnedPurchase{coversUntil: coversUntil, otherPaidUntil: latestPurchaseEnd(purchases)}, nil
}

type purchase struct {
	eventTypes  []string
	coversUntil *time.Time
}

func (p *purchase) record(event repository.WebhookEvent) {
	p.eventTypes = append(p.eventTypes, event.Type)
	if event.CoversUntil != nil {
		p.coversUntil = event.CoversUntil
	}
}

func (p *purchase) countsAsPaid() bool {
	return p.coversUntil != nil && !p.belongsToAgreement() && !paymentReturned(p.eventTypes)
}

func (p *purchase) belongsToAgreement() bool {
	for _, eventType := range p.eventTypes {
		if strings.HasPrefix(eventType, "recurring-payment.") {
			return true
		}
	}
	return false
}

func latestPurchaseEnd(purchases map[string]*purchase) *time.Time {
	var latest *time.Time
	for _, p := range purchases {
		if !p.countsAsPaid() {
			continue
		}
		if latest == nil || p.coversUntil.After(*latest) {
			latest = p.coversUntil
		}
	}
	return latest
}
