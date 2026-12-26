// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package web

import (
	"cmp"
	"context"
	"strings"
	"time"

	"ItsBagelBot/app/db/transactions/repository"
	billingrpc "ItsBagelBot/internal/domain/rpc/billing"
)

func paidPeriodEnd(audit eventAudit) *time.Time {
	if billingEventActions[audit.event.Type].action != billingrpc.ActionActivate {
		return nil
	}
	if audit.payment.undatedAgreement || audit.payment.unnamedRenewal {
		return nil
	}
	return audit.payment.ExpiresAt
}

type returnedPurchase struct {
	coversUntil    *time.Time
	otherPaidUntil *time.Time
}

func (s *Server) returnedPurchase(ctx context.Context, returned recordablePayment, action billingrpc.Action) (returnedPurchase, error) {
	if action != billingrpc.ActionRevoke {
		return returnedPurchase{}, nil
	}
	events, err := s.store.UserPaymentEvents(ctx, returned.UserID)
	if err != nil {
		return returnedPurchase{}, err
	}
	history := paymentHistoryOf(events)
	own := history.payment(returned.TransactionID)
	if returned.RecurringReference != "" {
		own.agreement = returned.RecurringReference
	}
	result := returnedPurchase{otherPaidUntil: history.latestEndBeside(own)}
	if own.agreement == "" && !own.estimated {
		result.coversUntil = own.coversUntil
	}
	return result, nil
}

type paymentHistory struct {
	payments        map[string]*loggedPayment
	endedAgreements map[string]bool
}

func paymentHistoryOf(events []repository.WebhookEvent) paymentHistory {
	history := paymentHistory{payments: map[string]*loggedPayment{}, endedAgreements: map[string]bool{}}
	for _, event := range events {
		if event.Type == eventRecurringEnded {
			history.endedAgreements[agreementOf(event)], history.endedAgreements[unnamedAgreement] = true, true
		}
		history.payment(event.TransactionID).record(event)
	}
	return history
}

func (h paymentHistory) payment(transactionID string) *loggedPayment {
	if h.payments[transactionID] == nil {
		h.payments[transactionID] = &loggedPayment{}
	}
	return h.payments[transactionID]
}

func (h paymentHistory) latestEndBeside(returned *loggedPayment) *time.Time {
	var latest *time.Time
	for _, p := range h.payments {
		if p != returned && h.stillPaid(p, returned) {
			latest = laterOf(latest, p.coversUntil)
		}
	}
	return latest
}

func (h paymentHistory) stillPaid(p, returned *loggedPayment) bool {
	if paymentReturned(p.eventTypes) {
		return false
	}
	if p.agreement == unnamedAgreement && returned.agreement != "" {
		return false
	}
	return p.agreement == "" || h.anotherAgreement(p, returned)
}

func (h paymentHistory) anotherAgreement(p, returned *loggedPayment) bool {
	return p.agreement != returned.agreement && !h.endedAgreements[p.agreement]
}

type loggedPayment struct {
	eventTypes  []string
	coversUntil *time.Time
	estimated   bool
	agreement   string
}

func (p *loggedPayment) record(event repository.WebhookEvent) {
	p.eventTypes = append(p.eventTypes, event.Type)
	if agreement := agreementOf(event); agreement != "" {
		p.agreement = agreement
	}
	end := cmp.Or(event.CoversUntil, unrecordedPeriodEnd(event))
	if end == nil {
		return
	}
	if laterOf(p.coversUntil, end) == end {
		p.coversUntil, p.estimated = end, event.CoversUntil == nil
	}
}

func laterOf(a, b *time.Time) *time.Time {
	if a == nil || b == nil {
		return cmp.Or(a, b)
	}
	if b.After(*a) {
		return b
	}
	return a
}

const unnamedAgreement = "unnamed"

func agreementOf(event repository.WebhookEvent) string {
	if event.RecurringReference == "" && strings.HasPrefix(event.Type, "recurring-payment.") {
		return unnamedAgreement
	}
	return event.RecurringReference
}

func unrecordedPeriodEnd(event repository.WebhookEvent) *time.Time {
	if event.RecurringReference != "" || event.Status != repository.WebhookProcessed {
		return nil
	}
	if billingEventActions[event.Type].action != billingrpc.ActionActivate {
		return nil
	}
	end := event.CreatedAt.AddDate(0, 1, 0)
	return &end
}
