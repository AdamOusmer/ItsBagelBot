// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package web

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"ItsBagelBot/app/db/transactions/repository"
	billingrpc "ItsBagelBot/internal/domain/rpc/billing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	firstPayment   = `{"transaction_id":"tbx-1234","created_at":"2026-07-01T00:00:00Z",` + subjectCustom + `}`
	anotherPayment = `{"transaction_id":"tbx-5678","created_at":"2026-07-01T00:00:00Z",` + subjectCustom + `}`
	firstAgreement = `{"reference":"sub","initial_payment":` + firstPayment + `}`
)

func recordedForFirstPayment(kinds ...string) []repository.WebhookEvent {
	var events []repository.WebhookEvent
	for _, kind := range kinds {
		events = append(events, repository.WebhookEvent{Type: kind, Status: repository.WebhookProcessed, TransactionID: "tbx-1234"})
	}
	return events
}

func returnedPaymentCases() []webhookCase {
	activated := appliedChange{Action: billingrpc.ActionActivate, UserID: 1001, Expires: "2026-08-01"}
	var cases []webhookCase
	for _, kind := range []string{"payment.refunded", "payment.dispute.opened", "payment.dispute.lost"} {
		cases = append(cases, webhookCase{
			name:       "a purchase does not activate after " + kind,
			earlier:    recordedForFirstPayment(kind),
			body:       webhookEvent("payment.completed", firstPayment),
			wantStatus: http.StatusNoContent, wantEvents: ignoredEvent,
		})
	}
	return append(cases, []webhookCase{
		{
			name:       "an agreement does not start on a refunded payment",
			earlier:    recordedForFirstPayment("payment.refunded"),
			body:       webhookEvent("recurring-payment.started", firstAgreement),
			wantStatus: http.StatusNoContent, wantEvents: ignoredEvent,
		},
		{
			name:       "a trial does not start on a refunded payment",
			earlier:    recordedForFirstPayment("payment.refunded"),
			body:       webhookEvent("recurring-payment.trial.started", firstAgreement),
			wantStatus: http.StatusNoContent, wantEvents: ignoredEvent,
		},
		{
			name:       "a won dispute does not restore a refunded purchase",
			earlier:    recordedForFirstPayment("payment.dispute.opened", "payment.refunded"),
			body:       webhookEvent("payment.dispute.won", firstPayment),
			wantStatus: http.StatusNoContent, wantEvents: ignoredEvent,
		},
		{
			name:       "a purchase with a won dispute activates",
			earlier:    recordedForFirstPayment("payment.dispute.opened", "payment.dispute.won"),
			body:       webhookEvent("payment.completed", firstPayment),
			wantStatus: http.StatusNoContent, wantEvents: processedEvent("tbx-1234"),
			wantChanges: []appliedChange{activated},
		},
		{
			name:       "a new purchase activates after an earlier one was refunded",
			earlier:    recordedForFirstPayment("payment.refunded"),
			body:       webhookEvent("payment.completed", anotherPayment),
			wantStatus: http.StatusNoContent, wantEvents: processedEvent("tbx-5678"),
			wantChanges: []appliedChange{activated},
		},
	}...)
}

func refundedRenewalCases() []webhookCase {
	renewed := []appliedChange{{Action: billingrpc.ActionActivate, UserID: 1001, Expires: "2026-08-01", Reference: "sub"}}
	var cases []webhookCase
	for _, tc := range []struct {
		name        string
		subject     string
		wantChanges []appliedChange
		wantEvents  []recordedEvent
	}{
		{"a renewal activates after the first payment was refunded",
			`{"reference":"sub","initial_payment":` + firstPayment + `,"last_payment":` + anotherPayment + `}`,
			renewed, processedEvent("tbx-5678")},
		{"a renewal without a last payment activates after the first payment was refunded",
			firstAgreement,
			renewed, processedEvent("tbx-1234")},
		{"a renewal that still shows the first payment activates after that payment was refunded",
			`{"reference":"sub","initial_payment":` + firstPayment + `,"last_payment":` + firstPayment + `}`,
			renewed, processedEvent("tbx-1234")},
		{"a renewal does not activate after its own payment was refunded",
			`{"reference":"sub","initial_payment":` + anotherPayment + `,"last_payment":` + firstPayment + `}`,
			nil, ignoredEvent},
	} {
		cases = append(cases, webhookCase{
			name: tc.name, earlier: recordedForFirstPayment("payment.refunded"),
			body: webhookEvent("recurring-payment.renewed", tc.subject), wantStatus: http.StatusNoContent,
			wantChanges: tc.wantChanges, wantEvents: tc.wantEvents,
		})
	}
	return cases
}

func TestRetriedPurchaseAfterRefundIsIgnored(t *testing.T) {
	store := &fakeStore{}
	usersErr := errors.New("users unavailable")
	app := New(store, Config{WebhookSecret: testSecret, ApplyBilling: func(ctx context.Context, req billingrpc.ApplyRequest) error {
		if usersErr != nil {
			return usersErr
		}
		return applyFor(store)(ctx, req)
	}}, nil)
	purchase, refund := webhookEvent("payment.completed", firstPayment), webhookEvent("payment.refunded", firstPayment)

	for _, body := range []string{purchase, refund} {
		require.Equal(t, http.StatusInternalServerError, postWebhook(t, app, body))
	}
	usersErr = nil
	for _, body := range []string{purchase, refund} {
		require.Equal(t, http.StatusNoContent, postWebhook(t, app, body))
	}

	assert.Equal(t, []appliedChange{{Action: billingrpc.ActionRevoke, UserID: 1001, Expires: "2026-08-01", Continues: true}}, appliedChanges(store.changes))
}

func TestPurchaseWaitsForReadablePaymentHistory(t *testing.T) {
	store := &fakeStore{readErr: errors.New("webhook log unavailable")}
	app := newTestApp(store)
	purchase := webhookEvent("payment.completed", firstPayment)

	require.Equal(t, http.StatusInternalServerError, postWebhook(t, app, purchase))
	require.Empty(t, store.changes)

	store.readErr = nil
	assert.Equal(t, http.StatusNoContent, postWebhook(t, app, purchase))
	assert.Len(t, store.changes, 1)
}
