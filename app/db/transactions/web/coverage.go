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

const periodSlack = 24 * time.Hour

func paidPeriodEnd(audit eventAudit) *time.Time {
	namesPeriod := startsPaidPeriod(audit.event.Type) || returnsPayment(audit.event.Type)
	if !namesPeriod || audit.payment.undatedAgreement {
		return nil
	}
	return audit.payment.ExpiresAt
}

func returnsPayment(eventType string) bool {
	return paymentReturned([]string{eventType})
}

func startsPaidPeriod(eventType string) bool {
	if strings.HasPrefix(eventType, trialEventPrefix) {
		action, ok := trialAction(eventType)
		return ok && action == billingrpc.ActionActivate
	}
	return billingEventActions[eventType].action == billingrpc.ActionActivate
}

type paidBeside struct {
	otherPaidUntil *time.Time
	otherPaidKnown bool
	countedEvents  []string
}

type settlement struct {
	billingWork
	payment recordablePayment
	history paymentHistory
	own     *loggedPayment
}

func (s *Server) settlement(ctx context.Context, work billingWork, payment recordablePayment) (settlement, error) {
	history, err := s.paymentHistory(ctx, payment.UserID)
	own := history.payment(payment.TransactionID)
	own.agreement = cmp.Or(payment.RecurringReference, own.agreement)
	history.dropLateRefunds()
	return settlement{billingWork: work, payment: payment, history: history, own: own}, err
}

func (st settlement) otherPayments() paidBeside {
	switch {
	case st.action == billingrpc.ActionRevoke && st.event.Type != eventRecurringEnded:
		return st.history.paidBeside(st.own)
	case st.action == billingrpc.ActionRevoke, st.setsWholeStack():
		return st.history.paidBeside(nil)
	}
	return paidBeside{}
}

func (st settlement) setsWholeStack() bool {
	return st.own.oneTime() && grantsPaid(st.action)
}

func (st settlement) paidEnd() *time.Time {
	if st.payment.ExpiresAt == nil {
		return nil
	}
	others := st.history.paidBeside(st.own).otherPaidUntil
	switch {
	case st.own.oneTime():
		purchases := st.history.stackEnd(func(p *loggedPayment) bool { return p == st.own || st.history.stillPaid(p) })
		return laterOf(purchases, others)
	case changesCancellation(st.event.Type) && st.periodReturned():
		return cmp.Or(st.history.paidBeside(nil).otherPaidUntil, st.payment.ExpiresAt)
	}
	return laterOf(st.payment.ExpiresAt, st.history.stackEnd(st.history.stillPaid))
}

func changesCancellation(eventType string) bool {
	return eventType == eventCancelRequested || eventType == eventCancelAborted
}

func (st settlement) periodReturned() bool {
	for _, p := range st.history.payments {
		if p.sharesAgreement(st.own) && p.returnedPeriod(*st.payment.ExpiresAt) {
			return true
		}
	}
	return false
}

func (p *loggedPayment) returnedPeriod(end time.Time) bool {
	period := cmp.Or(p.returnedUntil, p.coversUntil)
	return paymentReturned(p.eventTypes) && period != nil && period.Sub(end).Abs() <= periodSlack
}

func (st settlement) agreementEndedAfter(since time.Time) bool {
	return st.payment.RecurringReference != "" && st.history.endedAgreements[st.payment.RecurringReference].After(since)
}

type paymentHistory struct {
	payments        map[string]*loggedPayment
	endedAgreements map[string]time.Time
	cancelRequests  map[string]time.Time
	cancelAborts    map[string]time.Time
	events          []string
}

func (s *Server) paymentHistory(ctx context.Context, userID uint64) (paymentHistory, error) {
	history := paymentHistory{
		payments: map[string]*loggedPayment{}, endedAgreements: map[string]time.Time{},
		cancelRequests: map[string]time.Time{}, cancelAborts: map[string]time.Time{},
	}
	events, err := s.store.UserPaymentEvents(ctx, userID)
	for _, event := range events {
		history.recordCancellation(event)
		history.events = append(history.events, event.ID)
		history.payment(event.TransactionID).record(event)
	}
	return history, err
}

func (h paymentHistory) recordCancellation(event repository.WebhookEvent) {
	switch event.Type {
	case eventRecurringEnded:
		h.endedAgreements[event.RecurringReference] = occurredAt(event)
	case eventCancelRequested:
		h.cancelRequests[event.RecurringReference] = laterTime(h.cancelRequests[event.RecurringReference], occurredAt(event))
	case eventCancelAborted:
		h.cancelAborts[event.RecurringReference] = laterTime(h.cancelAborts[event.RecurringReference], occurredAt(event))
	}
}

func (h paymentHistory) cancelling(agreement string) bool {
	return h.cancelRequests[agreement].After(h.cancelAborts[agreement])
}

func (h paymentHistory) payment(transactionID string) *loggedPayment {
	if h.payments[transactionID] == nil {
		h.payments[transactionID] = &loggedPayment{transactionID: transactionID}
	}
	return h.payments[transactionID]
}

func (h paymentHistory) paidBeside(returned *loggedPayment) paidBeside {
	beside := paidBeside{otherPaidKnown: true, countedEvents: h.events}
	for _, p := range h.payments {
		if !h.paidAside(p, returned) {
			continue
		}
		beside.otherPaidUntil = laterOf(beside.otherPaidUntil, p.coversUntil)
		if p.undatedPeriod && p.coversUntil == nil {
			beside.otherPaidKnown = false
		}
	}
	purchases := h.stackEnd(func(p *loggedPayment) bool { return h.paidAside(p, returned) })
	beside.otherPaidUntil = laterOf(beside.otherPaidUntil, purchases)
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
	return p.agreement != "" && other != nil && p.agreement == other.agreement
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
	refundedAt    *time.Time
	refundIgnored bool
	returnedUntil *time.Time
}

func (p *loggedPayment) record(event repository.WebhookEvent) {
	at := occurredAt(event)
	p.eventTypes = append(p.eventTypes, event.Type)
	p.agreement = cmp.Or(event.RecurringReference, p.agreement)
	p.recordPeriod(event)
	switch event.Type {
	case eventDisputeWon:
		p.wonAt = &at
	case eventPaymentRefunded:
		p.refundedAt = &at
		p.refundIgnored = event.Status == repository.WebhookIgnored
	}
	p.undatedPeriod = p.undatedPeriod || undatedPeriodRunning(event)
}

func (p *loggedPayment) recordPeriod(event repository.WebhookEvent) {
	switch {
	case event.CoversUntil == nil:
	case returnsPayment(event.Type):
		p.returnedUntil = laterOf(p.returnedUntil, event.CoversUntil)
	default:
		if p.boughtAt.IsZero() {
			p.boughtAt = occurredAt(event)
		}
		p.coversUntil = laterOf(p.coversUntil, event.CoversUntil)
	}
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

func laterTime(a, b time.Time) time.Time {
	return *laterOf(&a, &b)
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
