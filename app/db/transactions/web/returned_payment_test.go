// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"ItsBagelBot/app/db/transactions/repository"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	billingrpc "ItsBagelBot/internal/domain/rpc/billing"
	"ItsBagelBot/pkg/bus"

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
		events = append(events, repository.WebhookEvent{Type: kind, Status: repository.WebhookProcessed, TransactionID: "tbx-1234", UserID: 1001})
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
			wantStatus: http.StatusNoContent, wantEvents: ignoredFor("tbx-1234"),
		})
	}
	return append(cases, []webhookCase{
		{
			name:       "an agreement does not start on a refunded payment",
			earlier:    recordedForFirstPayment("payment.refunded"),
			body:       webhookEvent("recurring-payment.started", firstAgreement),
			wantStatus: http.StatusNoContent, wantEvents: ignoredFor("tbx-1234"),
		},
		{
			name:       "a trial does not start on a refunded payment",
			earlier:    recordedForFirstPayment("payment.refunded"),
			body:       webhookEvent("recurring-payment.trial.started", firstAgreement),
			wantStatus: http.StatusNoContent, wantEvents: ignoredFor("tbx-1234"),
		},
		{
			name:       "a won dispute does not restore a refunded purchase",
			earlier:    recordedForFirstPayment("payment.dispute.opened", "payment.refunded"),
			body:       webhookEvent("payment.dispute.won", firstPayment),
			wantStatus: http.StatusNoContent, wantEvents: ignoredFor("tbx-1234"),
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
			nil, ignoredFor("tbx-1234")},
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
	purchase, refund := webhookEvent("payment.completed", firstPayment), strings.Replace(webhookEvent("payment.refunded", firstPayment), "evt-1", "evt-2", 1)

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

func TestReturnedPurchaseNamesTheOtherOneStillPaid(t *testing.T) {
	event := func(id, kind, subject string) string {
		return `{"id":"` + id + `","type":"` + kind + `","date":"2026-07-02T00:00:00Z","subject":` + subject + `}`
	}
	agreementPayment := `{"transaction_id":"tbx-9","created_at":"2026-07-10T00:00:00Z",` + subjectCustom + `}`
	for _, tc := range []struct {
		name  string
		posts []string
		want  string
	}{
		{"another purchase", []string{event("1", "payment.completed", anotherPayment)}, "2026-08-01"},
		{"no other purchase", nil, ""},
		{"another purchase that was returned", []string{
			event("1", "payment.completed", anotherPayment), event("2", "payment.refunded", anotherPayment),
		}, ""},
		{"another purchase with a won dispute", []string{
			event("1", "payment.completed", anotherPayment), event("2", "payment.dispute.opened", anotherPayment),
			event("3", "payment.dispute.won", anotherPayment),
		}, "2026-08-01"},
		{"the first payment of an agreement", []string{
			event("1", "payment.completed", agreementPayment),
			event("2", "recurring-payment.started", `{"reference":"sub","initial_payment":`+agreementPayment+`}`),
		}, "2026-08-10"},
		{"an agreement that ended", []string{
			event("1", "recurring-payment.started", `{"reference":"sub","initial_payment":`+agreementPayment+`}`),
			event("2", "recurring-payment.ended", `{"reference":"sub","initial_payment":`+agreementPayment+`}`),
		}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{}
			app := newTestApp(store)
			for _, body := range append([]string{event("0", "payment.completed", firstPayment)}, tc.posts...) {
				require.Equal(t, http.StatusNoContent, postWebhook(t, app, body))
			}
			require.Equal(t, http.StatusNoContent, postWebhook(t, app, event("9", "payment.refunded", firstPayment)))

			var got string
			if until := store.changes[len(store.changes)-1].OtherPaidUntil; until != nil {
				got = until.UTC().Format("2006-01-02")
			}
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestReturnsAndPurchasesCountBeforeTheyAreApplied(t *testing.T) {
	event := func(id, kind, subject string) string {
		return `{"id":"` + id + `","type":"` + kind + `","date":"2026-07-02T00:00:00Z","subject":` + subject + `}`
	}
	for _, tc := range []struct {
		name    string
		applied []string
		unsent  string
		want    bool
	}{
		{"a return still being retried", []string{event("1", "payment.completed", anotherPayment)}, event("2", "payment.refunded", anotherPayment), false},
		{"a purchase still being retried", nil, event("1", "payment.completed", anotherPayment), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{}
			down := false
			app := New(store, Config{WebhookSecret: testSecret, ApplyBilling: func(ctx context.Context, req billingrpc.ApplyRequest) error {
				if down {
					panic("the service stopped here")
				}
				return applyFor(store)(ctx, req)
			}}, nil)
			for _, body := range append([]string{event("0", "payment.completed", firstPayment)}, tc.applied...) {
				require.Equal(t, http.StatusNoContent, postWebhook(t, app, body))
			}
			down = true
			require.Panics(t, func() { postWebhook(t, app, tc.unsent) })
			down = false
			require.Equal(t, http.StatusNoContent, postWebhook(t, app, event("9", "payment.refunded", firstPayment)))

			assert.Equal(t, tc.want, store.changes[len(store.changes)-1].OtherPaidUntil != nil)
		})
	}
}

func TestLateDisputeAfterAWinIsIgnored(t *testing.T) {
	refused := repository.WebhookEvent{ID: "late", Type: "payment.dispute.opened", Status: repository.WebhookFailed, TransactionID: "tbx-1234"}
	store := &fakeStore{events: append(recordedForFirstPayment("payment.completed", "payment.dispute.won"), refused)}
	app := newTestApp(store)

	require.Equal(t, http.StatusNoContent, postWebhook(t, app,
		`{"id":"late","type":"payment.dispute.opened","date":"2026-07-02T00:00:00Z","subject":`+firstPayment+`}`))

	assert.Empty(t, store.changes)
}

func TestReturnedPurchaseEndsWhenItsPurchaseDid(t *testing.T) {
	covers := time.Date(2026, 7, 31, 23, 59, 50, 0, time.UTC)
	recorded := recordedForFirstPayment("payment.completed")
	recorded[0].CoversUntil, recorded[0].UserID, recorded[0].CreatedAt = &covers, 1001, covers.AddDate(0, -1, 0)
	store := &fakeStore{events: recorded}

	require.Equal(t, http.StatusNoContent, postWebhook(t, newTestApp(store),
		`{"id":"back","type":"payment.refunded","date":"2026-07-02T00:00:00Z","subject":`+firstPayment+`}`))

	assert.Equal(t, &covers, store.changes[0].ExpiresAt)
}

func TestReturnedAgreementPaymentNamesOnlyOtherCover(t *testing.T) {
	const renewal = `{"transaction_id":"tbx-r","recurring_payment_reference":"sub","created_at":"2026-07-01T06:00:00Z",` + subjectCustom + `}`
	renewed := `{"id":"r","type":"recurring-payment.renewed","date":"2026-07-01T06:00:00Z","subject":{"reference":"sub","next_payment_at":"2026-08-01T06:00:00Z","initial_payment":` +
		firstPayment + `,"last_payment":` + renewal + `}}`
	purchase := `{"id":"p","type":"payment.completed","date":"2026-07-01T00:00:00Z","subject":` + anotherPayment + `}`
	returns := map[string]string{
		"refunded": `{"id":"x","type":"payment.refunded","date":"2026-07-02T00:00:00Z","subject":` + renewal + `}`,
		"ended":    `{"id":"x","type":"recurring-payment.ended","date":"2026-07-02T00:00:00Z","subject":{"reference":"sub","initial_payment":` + firstPayment + `}}`,
	}
	for name, returned := range returns {
		for _, beside := range [][]string{{renewed}, {renewed, purchase}} {
			t.Run(fmt.Sprintf("%s beside %d purchases", name, len(beside)-1), func(t *testing.T) {
				store := &fakeStore{}
				app := newTestApp(store)
				for _, body := range append(slices.Clone(beside), returned) {
					require.Equal(t, http.StatusNoContent, postWebhook(t, app, body))
				}
				assert.Equal(t, len(beside) == 2, store.changes[len(store.changes)-1].OtherPaidUntil != nil)
			})
		}
	}
}

func TestReturnSaysWhetherEveryOtherPaymentIsKnown(t *testing.T) {
	logged := func(kind string, at time.Time) repository.WebhookEvent {
		return repository.WebhookEvent{ID: "1", Type: kind, Status: repository.WebhookProcessed, TransactionID: "tbx-5678", UserID: 1001, CreatedAt: at}
	}
	recent := time.Now().AddDate(0, 0, -3)
	for _, tc := range []struct {
		name   string
		events []repository.WebhookEvent
		known  bool
	}{
		{"no other payment", nil, true},
		{"a recent purchase without a period", []repository.WebhookEvent{logged("payment.completed", recent)}, false},
		{"a recent renewal without a period", []repository.WebhookEvent{logged("recurring-payment.renewed", recent)}, false},
		{"an old purchase without a period", []repository.WebhookEvent{logged("payment.completed", recent.AddDate(0, -2, 0))}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{events: tc.events}
			require.Equal(t, http.StatusNoContent, postWebhook(t, newTestApp(store),
				`{"id":"back","type":"payment.refunded","date":"2026-07-02T00:00:00Z","subject":`+firstPayment+`}`))

			assert.Equal(t, tc.known, store.changes[0].OtherPaidKnown)
			assert.Nil(t, store.changes[0].OtherPaidUntil)
		})
	}
}

func TestReturnedMonthKeepsTheOtherMonthsOfItsAgreement(t *testing.T) {
	month := func(transaction, created string) string {
		return `{"transaction_id":"` + transaction + `","recurring_payment_reference":"sub","created_at":"` + created + `",` + subjectCustom + `}`
	}
	first, second := month("tbx-m1", "2026-07-01T00:00:00Z"), month("tbx-m2", "2026-07-31T00:00:00Z")
	renewed := `{"id":"r","type":"recurring-payment.renewed","date":"2026-07-31T00:00:00Z","subject":{"reference":"sub","next_payment_at":"2026-08-31T00:00:00Z","initial_payment":` + first + `,"last_payment":` + second + `}}`
	disputed := `{"id":"d","type":"payment.dispute.opened","date":"2026-07-31T01:00:00Z","subject":` + first + `}`
	store := &fakeStore{}
	app := newTestApp(store)
	for _, body := range []string{renewed, disputed} {
		require.Equal(t, http.StatusNoContent, postWebhook(t, app, body))
	}

	sent := store.changes[1]
	require.True(t, sent.OtherPaidKnown)
	require.NotNil(t, sent.OtherPaidUntil)
	assert.Equal(t, "2026-08-31T00:00:00Z", sent.OtherPaidUntil.Format(time.RFC3339))
}

func TestDisputeWonAroundTheEndOfItsAgreement(t *testing.T) {
	payment := `{"transaction_id":"tbx-s","recurring_payment_reference":"sub","created_at":"2026-07-01T00:00:00Z",` + subjectCustom + `}`
	event := func(id, kind, hour, subject string) string {
		return `{"id":"` + id + `","type":"` + kind + `","date":"2026-07-02T` + hour + `:00:00Z","subject":` + subject + `}`
	}
	agreement := `{"reference":"sub","initial_payment":` + payment + `}`
	started, opened := event("s", "recurring-payment.started", "00", agreement), event("o", "payment.dispute.opened", "01", payment)
	for _, tc := range []struct {
		name  string
		posts []string
		paid  bool
	}{
		{"won after the end", []string{event("e", "recurring-payment.ended", "02", agreement), event("w", "payment.dispute.won", "03", payment)}, true},
		{"won after the end, delivered swapped", []string{event("w", "payment.dispute.won", "03", payment), event("e", "recurring-payment.ended", "02", agreement)}, true},
		{"won before the end", []string{event("w", "payment.dispute.won", "02", payment), event("e", "recurring-payment.ended", "03", agreement)}, false},
		{"won before the end, delivered swapped", []string{event("e", "recurring-payment.ended", "03", agreement), event("w", "payment.dispute.won", "02", payment)}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{}
			app := newTestApp(store)
			for _, body := range append([]string{started, opened}, tc.posts...) {
				require.Equal(t, http.StatusNoContent, postWebhook(t, app, body))
			}
			last := store.changes[len(store.changes)-1]
			assert.Equal(t, tc.paid, last.Reinstates || last.OtherPaidUntil != nil)
		})
	}
}

func TestReturnedMonthIsNotHiddenByItsOwnRenewal(t *testing.T) {
	first := `{"transaction_id":"tbx-m1","recurring_payment_reference":"sub","created_at":"2026-07-01T00:00:00Z",` + subjectCustom + `}`
	second := `{"transaction_id":"tbx-m2","recurring_payment_reference":"sub","created_at":"2026-07-31T00:00:00Z",` + subjectCustom + `}`
	store := &fakeStore{}
	app := newTestApp(store)
	for _, body := range []string{
		`{"id":"s","type":"recurring-payment.started","date":"2026-07-01T00:00:00Z","subject":{"reference":"sub","initial_payment":` + first + `}}`,
		`{"id":"r","type":"recurring-payment.renewed","date":"2026-07-31T00:00:00Z","subject":{"reference":"sub","next_payment_at":"2026-08-31T00:00:00Z","initial_payment":` + first + `}}`,
		`{"id":"b","type":"payment.refunded","date":"2026-08-02T00:00:00Z","subject":` + second + `}`,
	} {
		require.Equal(t, http.StatusNoContent, postWebhook(t, app, body))
	}
	assert.Nil(t, store.changes[2].OtherPaidUntil)
	assert.False(t, store.settlements[len(store.settlements)-1].OtherPaidKnown)

	require.Equal(t, http.StatusNoContent, postWebhook(t, app,
		`{"id":"a","type":"payment.refunded","date":"2026-07-03T00:00:00Z","subject":`+anotherPayment+`}`))
	assert.Nil(t, store.changes[3].OtherPaidUntil)
}

func TestPurchaseArrivingAfterItsAgreementEndedIsIgnored(t *testing.T) {
	started := `{"id":"s","type":"recurring-payment.started","date":"2026-07-01T00:00:00Z","subject":{"reference":"sub","initial_payment":` + firstPayment + `}}`
	ended := `{"id":"e","type":"recurring-payment.ended","date":"2026-07-02T00:00:00Z","subject":{"reference":"sub","initial_payment":` + firstPayment + `}}`
	store := &fakeStore{}
	app := newTestApp(store)
	for _, body := range []string{ended, started} {
		require.Equal(t, http.StatusNoContent, postWebhook(t, app, body))
	}
	require.Len(t, store.changes, 1)
	assert.Equal(t, billingrpc.ActionRevoke, store.changes[0].Action)
}

func TestEventsOfAMissingAccount(t *testing.T) {
	for name, tc := range map[string]struct {
		eventType  string
		wantStatus int
		wantLogged repository.WebhookStatus
	}{
		"the end of its agreement is settled": {"recurring-payment.ended", http.StatusNoContent, repository.WebhookProcessed},
		"its cancellation is settled":         {"recurring-payment.cancellation.requested", http.StatusNoContent, repository.WebhookProcessed},
		"a charge stays a failure":            {"recurring-payment.renewed", http.StatusInternalServerError, repository.WebhookFailed},
	} {
		t.Run(name, func(t *testing.T) {
			store := &fakeStore{}
			app := New(store, Config{WebhookSecret: testSecret, ApplyBilling: func(context.Context, billingrpc.ApplyRequest) error {
				return bus.RPCReplyError{Message: "user not found", Code: domainrpc.CodeNotFound}
			}}, nil)
			body := `{"id":"e","type":"` + tc.eventType + `","date":"2026-07-02T00:00:00Z","subject":{"reference":"sub","initial_payment":` + firstPayment + `}}`
			assert.Equal(t, tc.wantStatus, postWebhook(t, app, body))
			require.Len(t, store.events, 1)
			assert.Equal(t, tc.wantLogged, store.events[0].Status)
		})
	}
}
