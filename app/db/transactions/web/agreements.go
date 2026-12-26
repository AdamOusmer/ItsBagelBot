// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package web

import (
	"cmp"
	"strings"
	"time"

	"ItsBagelBot/app/db/transactions/repository"
	billingrpc "ItsBagelBot/internal/domain/rpc/billing"
)

type loggedAgreement struct {
	reference       string
	since           time.Time
	paidAt          time.Time
	declinedAt      time.Time
	cancelRequested time.Time
	cancelAborted   time.Time
	endedAt         time.Time
}

func (h paymentHistory) agreement(reference string) *loggedAgreement {
	if h.agreements[reference] == nil {
		h.agreements[reference] = &loggedAgreement{reference: reference}
	}
	return h.agreements[reference]
}

func (a *loggedAgreement) record(event repository.WebhookEvent) {
	at := occurredAt(event)
	if a.since.IsZero() || at.Before(a.since) {
		a.since = at
	}
	if latest := a.latest(event.Type); latest != nil && at.After(*latest) {
		*latest = at
	}
}

func (a *loggedAgreement) latest(eventType string) *time.Time {
	switch {
	case eventType == eventRecurringEnded:
		return &a.endedAt
	case eventType == eventPaymentDeclined:
		return &a.declinedAt
	case eventType == eventCancelAborted:
		return &a.cancelAborted
	case requestsCancellation(eventType):
		return &a.cancelRequested
	case startsPaidPeriod(eventType):
		return &a.paidAt
	}
	return nil
}

func requestsCancellation(eventType string) bool {
	if strings.HasPrefix(eventType, trialEventPrefix) {
		action, _ := trialAction(eventType)
		return action == billingrpc.ActionCancelRequested
	}
	return eventType == eventCancelRequested
}

func (a *loggedAgreement) ended() bool { return !a.endedAt.IsZero() }

func (a *loggedAgreement) cancelling() bool { return a.cancelRequested.After(a.cancelAborted) }

func (a *loggedAgreement) startedAfter(other *loggedAgreement) bool {
	return cmp.Or(a.since.Compare(other.since), cmp.Compare(a.reference, other.reference)) > 0
}

func (h paymentHistory) agreementState() *billingrpc.AgreementState {
	if len(h.agreements) == 0 {
		return nil
	}
	var running *loggedAgreement
	for _, a := range h.agreements {
		if !a.ended() && (running == nil || a.startedAfter(running)) {
			running = a
		}
	}
	if running == nil {
		return &billingrpc.AgreementState{}
	}
	return &billingrpc.AgreementState{
		Reference:     running.reference,
		CancelPending: running.cancelling(),
		PaymentFailed: running.declinedAt.After(running.paidAt),
	}
}
