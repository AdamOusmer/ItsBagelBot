// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package web

import (
	"cmp"
	"context"
	"slices"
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
	otherPaidUntil *time.Time
	otherPaidKnown bool
	countedEvents  []string
}

func (s *Server) returnedPurchase(ctx context.Context, event tebexEvent, returned recordablePayment, action billingrpc.Action) (returnedPurchase, error) {
	if action != billingrpc.ActionRevoke {
		return returnedPurchase{}, nil
	}
	history, err := s.paymentHistory(ctx, returned.UserID)
	if err != nil {
		return returnedPurchase{}, err
	}
	own := history.payment(returned.TransactionID)
	own.agreement = cmp.Or(returned.RecurringReference, own.agreement)
	excluded := own
	if event.Type == eventRecurringEnded {
		excluded = &loggedPayment{}
	}
	return history.paidBeside(excluded), nil
}

func (s *Server) agreementEndedAfter(ctx context.Context, payment recordablePayment, since time.Time) (bool, error) {
	if payment.RecurringReference == "" {
		return false, nil
	}
	history, err := s.paymentHistory(ctx, payment.UserID)
	return history.endedAgreements[payment.RecurringReference].After(since), err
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
			history.endedAgreements[event.RecurringReference] = occurredAt(event)
		}
		history.events = append(history.events, event.ID)
		history.payment(event.TransactionID).record(event)
	}
	return history, err
}

func (h paymentHistory) payment(transactionID string) *loggedPayment {
	if h.payments[transactionID] == nil {
		h.payments[transactionID] = &loggedPayment{transactionID: transactionID}
	}
	return h.payments[transactionID]
}

func (h paymentHistory) paidBeside(returned *loggedPayment) returnedPurchase {
	beside := returnedPurchase{otherPaidKnown: true, countedEvents: h.events}
	for _, p := range h.payments {
		if !h.paidAside(p, returned) {
			continue
		}
		beside.otherPaidUntil = laterOf(beside.otherPaidUntil, p.coversUntil)
		if p.undatedPeriod && p.coversUntil == nil {
			beside.otherPaidKnown = false
		}
	}
	purchases := h.stack(func(p *loggedPayment) bool { return h.paidAside(p, returned) })
	beside.otherPaidUntil = laterOf(beside.otherPaidUntil, stackEnd(purchases))
	return beside
}

func (h paymentHistory) paidAside(p, returned *loggedPayment) bool {
	return p != returned && h.stillPaid(p) && !h.hidesReturnedMonth(p, returned)
}

// Tebex can name the first payment on a renewal, so that row may hold the period of a returned month.
func (h paymentHistory) hidesReturnedMonth(p, returned *loggedPayment) bool {
	if !slices.Contains(p.eventTypes, "recurring-payment.started") || !slices.Contains(p.eventTypes, "recurring-payment.renewed") {
		return false
	}
	return p.sharesAgreement(returned) || h.agreementHasReturn(p)
}

func (h paymentHistory) agreementHasReturn(p *loggedPayment) bool {
	for _, other := range h.payments {
		if p.sharesAgreement(other) && paymentReturned(other.eventTypes) {
			return true
		}
	}
	return false
}

func (p *loggedPayment) sharesAgreement(other *loggedPayment) bool {
	return p.agreement != "" && p.agreement == other.agreement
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
	transactionID string
	boughtAt      time.Time
	eventTypes    []string
	coversUntil   *time.Time
	undatedPeriod bool
	agreement     string
	wonAt         *time.Time
}

func (p *loggedPayment) record(event repository.WebhookEvent) {
	if refundedAfterItsPeriod(event) {
		return
	}
	if p.boughtAt.IsZero() && event.CoversUntil != nil {
		p.boughtAt = occurredAt(event)
	}
	p.eventTypes = append(p.eventTypes, event.Type)
	p.agreement = cmp.Or(event.RecurringReference, p.agreement)
	p.coversUntil = laterOf(p.coversUntil, event.CoversUntil)
	if event.Type == eventDisputeWon {
		won := occurredAt(event)
		p.wonAt = &won
	}
	p.undatedPeriod = p.undatedPeriod || undatedPeriodRunning(event)
}

func refundedAfterItsPeriod(event repository.WebhookEvent) bool {
	return event.Type == eventPaymentRefunded && event.Status == repository.WebhookIgnored
}

func occurredAt(event repository.WebhookEvent) time.Time {
	if event.OccurredAt == nil {
		return event.CreatedAt
	}
	return *event.OccurredAt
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
