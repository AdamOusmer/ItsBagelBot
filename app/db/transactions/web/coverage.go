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
	if !startsPaidPeriod(audit.event.Type) || audit.payment.undatedAgreement {
		return nil
	}
	return audit.payment.ExpiresAt
}

func startsPaidPeriod(eventType string) bool {
	if strings.HasPrefix(eventType, trialEventPrefix) {
		action, ok := trialAction(eventType)
		return ok && action == billingrpc.ActionActivate
	}
	return billingEventActions[eventType].action == billingrpc.ActionActivate
}

type returnedPurchase struct {
	coversUntil    *time.Time
	otherPaidUntil *time.Time
	otherPaidKnown bool
	countedEvents  []string
}

func (s *Server) returnedPurchase(ctx context.Context, returned recordablePayment, action billingrpc.Action) (returnedPurchase, error) {
	if action != billingrpc.ActionRevoke {
		return returnedPurchase{}, nil
	}
	history, err := s.paymentHistory(ctx, returned.UserID)
	if err != nil {
		return returnedPurchase{}, err
	}
	own := history.payment(returned.TransactionID)
	own.agreement = cmp.Or(returned.RecurringReference, own.agreement)
	result := history.paidBeside(own)
	if own.agreement == "" {
		result.coversUntil = own.coversUntil
	}
	return result, nil
}

func (s *Server) agreementEnded(ctx context.Context, payment recordablePayment) (bool, error) {
	if payment.RecurringReference == "" {
		return false, nil
	}
	history, err := s.paymentHistory(ctx, payment.UserID)
	_, ended := history.endedAgreements[payment.RecurringReference]
	return ended, err
}

type paymentHistory struct {
	payments        map[string]*loggedPayment
	endedAgreements map[string]time.Time
	events          []string
}

func (s *Server) paymentHistory(ctx context.Context, userID uint64) (paymentHistory, error) {
	history := paymentHistory{payments: map[string]*loggedPayment{}, endedAgreements: map[string]time.Time{}}
	events, err := s.store.UserPaymentEvents(ctx, userID)
	for _, event := range events {
		if event.Type == eventRecurringEnded {
			history.endedAgreements[event.RecurringReference] = event.CreatedAt
		}
		history.events = append(history.events, event.ID)
		history.payment(event.TransactionID).record(event)
	}
	return history, err
}

func (h paymentHistory) payment(transactionID string) *loggedPayment {
	if h.payments[transactionID] == nil {
		h.payments[transactionID] = &loggedPayment{}
	}
	return h.payments[transactionID]
}

func (h paymentHistory) paidBeside(returned *loggedPayment) returnedPurchase {
	beside := returnedPurchase{otherPaidKnown: true, countedEvents: h.events}
	for _, p := range h.payments {
		if p == returned || !h.stillPaid(p) {
			continue
		}
		beside.otherPaidUntil = laterOf(beside.otherPaidUntil, p.coversUntil)
		if p.undatedPeriod && p.coversUntil == nil {
			beside.otherPaidKnown = false
		}
	}
	return beside
}

func (h paymentHistory) stillPaid(p *loggedPayment) bool {
	return !paymentReturned(p.eventTypes) && !h.agreementEndedOn(p)
}

func (h paymentHistory) agreementEndedOn(p *loggedPayment) bool {
	endedAt, ended := h.endedAgreements[p.agreement]
	if !ended || p.agreement == "" {
		return false
	}
	return p.wonAt == nil || p.wonAt.Before(endedAt)
}

type loggedPayment struct {
	eventTypes    []string
	coversUntil   *time.Time
	undatedPeriod bool
	agreement     string
	wonAt         *time.Time
}

func (p *loggedPayment) record(event repository.WebhookEvent) {
	p.eventTypes = append(p.eventTypes, event.Type)
	p.agreement = cmp.Or(event.RecurringReference, p.agreement)
	p.coversUntil = laterOf(p.coversUntil, event.CoversUntil)
	if event.Type == eventDisputeWon {
		p.wonAt = &event.CreatedAt
	}
	p.undatedPeriod = p.undatedPeriod || undatedPeriodRunning(event)
}

func undatedPeriodRunning(event repository.WebhookEvent) bool {
	if event.CoversUntil != nil || !startsPaidPeriod(event.Type) {
		return false
	}
	return event.CreatedAt.AddDate(0, 1, 0).After(time.Now())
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
