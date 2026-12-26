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
	if audit.status != repository.WebhookProcessed || audit.event.Type != eventPaymentCompleted {
		return nil
	}
	if audit.payment.RecurringReference != "" {
		return nil
	}
	return audit.payment.ExpiresAt
}

func (s *Server) otherPurchaseEnd(ctx context.Context, returned recordablePayment, action billingrpc.Action) (*time.Time, error) {
	if action != billingrpc.ActionRevoke || returned.RecurringReference != "" {
		return nil, nil
	}
	events, err := s.store.UserPaymentEvents(ctx, returned.UserID)
	if err != nil {
		return nil, err
	}
	purchases := map[string]*purchase{}
	for _, event := range events {
		if event.TransactionID == returned.TransactionID {
			continue
		}
		if purchases[event.TransactionID] == nil {
			purchases[event.TransactionID] = &purchase{}
		}
		purchases[event.TransactionID].record(event)
	}
	return latestPurchaseEnd(purchases), nil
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
