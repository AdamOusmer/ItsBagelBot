// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package web

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	billingrpc "ItsBagelBot/internal/domain/rpc/billing"
)

func oneTimeEvent(kind, transaction, created, at string) string {
	return `{"id":"` + kind + transaction + `","type":"` + kind + `","date":"` + at + `T00:00:00Z","subject":{"transaction_id":"` + transaction +
		`","created_at":"` + created + `T00:00:00Z",` + subjectCustom + `}}`
}

func TestPurchasesAtTheSameTimeStack(t *testing.T) {
	first := oneTimeEvent("payment.completed", "tbx-a", "2026-07-01", "2026-07-01")
	second := oneTimeEvent("payment.completed", "tbx-b", "2026-07-02", "2026-07-02")
	opened := oneTimeEvent("payment.dispute.opened", "tbx-a", "2026-07-01", "2026-07-03")
	refundInItsMonth := oneTimeEvent("payment.refunded", "tbx-a", "2026-07-01", "2026-07-05")
	refundAfterItsMonth := oneTimeEvent("payment.refunded", "tbx-a", "2026-07-01", "2026-08-10")
	for _, tc := range []struct {
		name  string
		posts []string
		want  string
	}{
		{"one purchase", []string{first}, "2026-08-01"},
		{"the second adds its whole month", []string{first, second}, "2026-09-01"},
		{"delivered swapped", []string{second, first}, "2026-09-01"},
		{"a purchase after the first one ended starts on its own day", []string{first, oneTimeEvent("payment.completed", "tbx-c", "2026-09-10", "2026-09-10")}, "2026-10-10"},
		{"the first is refunded", []string{first, second, refundInItsMonth}, "2026-08-02"},
		{"the refund of the first arrives before both", []string{refundInItsMonth, first, second}, "2026-08-02"},
		{"the refund of the first arrives before it", []string{second, refundInItsMonth, first}, "2026-08-02"},
		{"a refund after the month arrives before both", []string{refundAfterItsMonth, first, second}, "2026-09-01"},
		{"a refund after the month arrives between both", []string{second, refundAfterItsMonth, first}, "2026-09-01"},
		{"the second is refunded in its own month", []string{first, second, oneTimeEvent("payment.refunded", "tbx-b", "2026-07-02", "2026-08-10")}, "2026-08-01"},
		{"the first is refunded after its month", []string{first, second, refundAfterItsMonth}, "2026-09-01"},
		{"a dispute of the first is won after its month", []string{first, second, opened, oneTimeEvent("payment.dispute.won", "tbx-a", "2026-07-01", "2026-08-10")}, "2026-09-01"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{}
			app := newTestApp(store)
			for _, body := range tc.posts {
				require.Equal(t, http.StatusNoContent, postWebhook(t, app, body))
			}
			sent := store.changes[len(store.changes)-1]
			end := sent.ExpiresAt
			if sent.Action == billingrpc.ActionRevoke {
				end = sent.OtherPaidUntil
			}
			assert.Equal(t, tc.want, end.Format(time.DateOnly))
		})
	}
}

func TestEventsTellTheStateOfTheAgreement(t *testing.T) {
	payment := `{"transaction_id":"tbx-s","recurring_payment_reference":"sub","created_at":"2026-07-01T00:00:00Z","products":[{"expires_at":"2026-08-01T00:00:00Z"}],` + subjectCustom + `}`
	event := func(kind, day, subject string) string {
		return `{"id":"` + kind + `","type":"` + kind + `","date":"` + day + `T00:00:00Z","subject":` + subject + `}`
	}
	agreement := `{"reference":"sub","next_payment_at":"2026-08-01T00:00:00Z","initial_payment":` + payment + `}`
	started := event("recurring-payment.started", "2026-07-01", agreement)
	requested := event("recurring-payment.cancellation.requested", "2026-07-21", agreement)
	aborted := event("recurring-payment.cancellation.aborted", "2026-07-22", agreement)
	refunded := event("payment.refunded", "2026-07-20", payment)
	secondMonth := `{"transaction_id":"tbx-s2","recurring_payment_reference":"sub","created_at":"2026-08-01T00:00:00Z",` + subjectCustom + `}`
	renewed := event("recurring-payment.renewed", "2026-08-01", `{"reference":"sub","next_payment_at":"2026-09-01T00:00:00Z","initial_payment":`+payment+`,"last_payment":`+secondMonth+`}`)
	declined := event("payment.declined", "2026-07-31", secondMonth)
	ended := event("recurring-payment.ended", "2026-07-20", agreement)
	shorter := oneTimeEvent("payment.completed", "tbx-a", "2026-06-25", "2026-06-25")
	longer := oneTimeEvent("payment.completed", "tbx-b", "2026-07-10", "2026-07-10")
	sent := func(action billingrpc.Action, expires string) appliedChange {
		return appliedChange{Action: action, UserID: 1001, Reference: "sub", Expires: expires}
	}
	gift := appliedChange{Action: billingrpc.ActionActivate, UserID: 1001, Expires: "2026-08-10"}
	running := billingrpc.AgreementState{Reference: "sub"}
	cancelling := billingrpc.AgreementState{Reference: "sub", CancelPending: true}
	failing := billingrpc.AgreementState{Reference: "sub", PaymentFailed: true}
	for _, tc := range []struct {
		name  string
		posts []string
		last  appliedChange
		state billingrpc.AgreementState
	}{
		{"the cancelled agreement ends first", []string{started, longer, requested}, sent(billingrpc.ActionCancelRequested, "2026-08-10"), cancelling},
		{"the purchase ends first", []string{shorter, started, requested}, sent(billingrpc.ActionCancelRequested, "2026-08-01"), cancelling},
		{"the agreement payment was returned", []string{shorter, started, refunded, requested}, sent(billingrpc.ActionCancelRequested, "2026-07-25"), cancelling},
		{"the request arrives before the start", []string{requested, started}, sent(billingrpc.ActionActivate, "2026-08-01"), cancelling},
		{"the request arrives after its withdrawal", []string{started, aborted, requested}, sent(billingrpc.ActionCancelAborted, "2026-08-01"), running},
		{"the request arrives after the renewal", []string{started, renewed, requested}, sent(billingrpc.ActionCancelRequested, "2026-09-01"), cancelling},
		{"the purchase arrives after the request", []string{started, requested, longer}, gift, cancelling},
		{"the purchase arrives after a declined renewal", []string{started, declined, longer}, gift, failing},
		{"the declined renewal arrives after the paid one", []string{started, renewed, declined},
			appliedChange{Action: billingrpc.ActionPaymentFailed, UserID: 1001, Reference: "sub", Expires: "2026-07-31"}, running},
		{"the agreement has ended", []string{started, ended, longer, requested}, gift, billingrpc.AgreementState{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{}
			app := newTestApp(store)
			for _, body := range tc.posts {
				require.Equal(t, http.StatusNoContent, postWebhook(t, app, body))
			}
			last := len(store.changes) - 1
			assert.Equal(t, tc.last, appliedChanges(store.changes)[last])
			assert.Equal(t, &tc.state, store.changes[last].Agreement)
		})
	}
}

func TestTheLogIsSettledAgain(t *testing.T) {
	purchase := oneTimeEvent("payment.completed", "tbx-a", "2026-07-01", "2026-07-01")
	refund := oneTimeEvent("payment.refunded", "tbx-a", "2026-07-01", "2026-07-05")
	other := oneTimeEvent("payment.completed", "tbx-b", "2026-07-02", "2026-07-02")
	settledUntil := func(store *fakeStore) string {
		return store.settlements[len(store.settlements)-1].OtherPaidUntil.Format(time.DateOnly)
	}
	t.Run("after an ignored event", func(t *testing.T) {
		store := &fakeStore{}
		app := newTestApp(store)
		for _, body := range []string{refund, other, purchase} {
			require.Equal(t, http.StatusNoContent, postWebhook(t, app, body))
		}
		assert.Equal(t, "2026-08-02", settledUntil(store))
	})
	t.Run("when the first attempt failed", func(t *testing.T) {
		store := &fakeStore{}
		apply, failed := applyFor(store), false
		app := New(store, Config{WebhookSecret: testSecret, ApplyBilling: func(ctx context.Context, req billingrpc.ApplyRequest) error {
			if req.Action == billingrpc.ActionSettle && !failed {
				failed = true
				return errors.New("users unavailable")
			}
			return apply(ctx, req)
		}}, nil)
		for _, status := range []int{http.StatusInternalServerError, http.StatusNoContent} {
			require.Equal(t, status, postWebhook(t, app, purchase))
		}
		assert.Equal(t, "2026-08-01", settledUntil(store))
	})
	t.Run("when another event arrives meanwhile", func(t *testing.T) {
		store := &fakeStore{}
		apply, meanwhile := applyFor(store), []string{other}
		var app http.Handler
		app = New(store, Config{WebhookSecret: testSecret, ApplyBilling: func(ctx context.Context, req billingrpc.ApplyRequest) error {
			if len(meanwhile) > 0 {
				body := meanwhile[0]
				meanwhile = nil
				require.Equal(t, http.StatusNoContent, postWebhook(t, app, body))
			}
			return apply(ctx, req)
		}}, nil)
		require.Equal(t, http.StatusNoContent, postWebhook(t, app, purchase))
		assert.Equal(t, "2026-09-01", settledUntil(store))
	})
}
