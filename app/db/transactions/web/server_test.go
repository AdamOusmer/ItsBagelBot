// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package web

import (
	"cmp"
	"context"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"ItsBagelBot/app/db/transactions/repository"
	billingrpc "ItsBagelBot/internal/domain/rpc/billing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testSecret = "webhook-secret"

type fakeStore struct {
	events      []repository.WebhookEvent
	changes     []billingrpc.ApplyRequest
	settlements []billingrpc.ApplyRequest
	incidents   []BillingIncident
	readErr     error
}

func (f *fakeStore) SaveWebhookEvent(_ context.Context, event repository.WebhookEvent) error {
	for i, known := range f.events {
		if known.ID == event.ID {
			event.CoversUntil = cmp.Or(event.CoversUntil, known.CoversUntil)
			event.RecurringReference = cmp.Or(event.RecurringReference, known.RecurringReference)
			f.events[i] = event
			return nil
		}
	}
	f.events = append(f.events, event)
	return nil
}

func (f *fakeStore) LogWebhookEvent(ctx context.Context, event repository.WebhookEvent) error {
	if slices.ContainsFunc(f.events, func(known repository.WebhookEvent) bool { return known.ID == event.ID }) {
		return nil
	}
	return f.SaveWebhookEvent(ctx, event)
}

func (f *fakeStore) EarlierEventTypes(_ context.Context, current repository.WebhookEvent) ([]string, error) {
	var types []string
	for _, event := range f.events {
		if event.TransactionID == current.TransactionID && event.ID != current.ID {
			types = append(types, event.Type)
		}
	}
	return types, f.readErr
}

func (f *fakeStore) UserPaymentEvents(_ context.Context, userID uint64) ([]repository.WebhookEvent, error) {
	var events []repository.WebhookEvent
	for _, event := range f.events {
		if event.UserID == userID {
			events = append(events, event)
		}
	}
	return events, f.readErr
}

func newTestApp(store *fakeStore) http.Handler {
	return New(store, Config{WebhookSecret: testSecret, ApplyBilling: applyFor(store)}, nil)
}

func applyFor(store *fakeStore) func(context.Context, billingrpc.ApplyRequest) error {
	return func(_ context.Context, req billingrpc.ApplyRequest) error {
		if req.Action == billingrpc.ActionSettle {
			store.settlements = append(store.settlements, req)
			return nil
		}
		store.changes = append(store.changes, req)
		return nil
	}
}

func doWebhook(t *testing.T, app http.Handler, body string, validSignature bool) *http.Response {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/webhooks/tebex", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if validSignature {
		req.Header.Set("X-Signature", hex.EncodeToString(tebexSignature([]byte(body), testSecret)))
	} else {
		req.Header.Set("X-Signature", strings.Repeat("0", 64))
	}

	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	return rec.Result()
}

func postWebhook(t *testing.T, app http.Handler, body string) int {
	t.Helper()
	resp := doWebhook(t, app, body, true)
	defer resp.Body.Close()
	return resp.StatusCode
}

type appliedChange struct {
	Action     billingrpc.Action
	UserID     uint64
	Expires    string
	Reference  string
	Estimated  bool
	Reinstates bool
	Continues  bool
}

type recordedEvent struct {
	Status        repository.WebhookStatus
	TransactionID string
	UserID        uint64
}

func appliedChanges(changes []billingrpc.ApplyRequest) []appliedChange {
	var out []appliedChange
	for _, change := range changes {
		applied := appliedChange{Action: change.Action, UserID: change.UserID, Reference: change.RecurringReference, Estimated: change.ExpiryEstimated, Reinstates: change.Reinstates, Continues: change.AgreementContinues}
		if change.ExpiresAt != nil {
			applied.Expires = change.ExpiresAt.UTC().Format("2006-01-02")
		}
		out = append(out, applied)
	}
	return out
}

func recordedEvents(events []repository.WebhookEvent) []recordedEvent {
	var out []recordedEvent
	for _, event := range events {
		out = append(out, recordedEvent{event.Status, event.TransactionID, event.UserID})
	}
	return out
}

func TestWebhookAliasesExposeReachability(t *testing.T) {
	store := &fakeStore{}
	app := newTestApp(store)
	for _, path := range []string{"/tebex", "/tebex/", "/webhooks/tebex", "/webhooks/tebex/"} {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		assert.Equal(t, http.StatusOK, rec.Code, path)
	}
	assert.Empty(t, store.changes)
	assert.Empty(t, store.events)
}

type webhookCase struct {
	name         string
	earlier      []repository.WebhookEvent
	body         string
	badSignature bool
	wantStatus   int
	wantBody     string
	wantChanges  []appliedChange
	wantEvents   []recordedEvent
	wantError    string
}

const subjectCustom = `"custom":{"user_id":"1001"}`

func webhookEvent(kind, subject string) string {
	return `{"id":"evt-1","type":"` + kind + `","date":"2026-07-02T00:00:00+00:00","subject":` + subject + `}`
}

func processedEvent(txn string) []recordedEvent {
	return []recordedEvent{{repository.WebhookProcessed, txn, 1001}}
}

func ignoredFor(txn string) []recordedEvent {
	return []recordedEvent{{repository.WebhookIgnored, txn, 1001}}
}

var ignoredEvent = []recordedEvent{{Status: repository.WebhookIgnored}}

func paymentWebhookCases() []webhookCase {
	return []webhookCase{
		{
			name:       "echoes a validation webhook and stores it",
			body:       webhookEvent("validation.webhook", `{}`),
			wantStatus: http.StatusOK, wantBody: `{"id":"evt-1"}`,
			wantEvents: []recordedEvent{{Status: repository.WebhookValidation}},
		},
		{
			name:       "rejects a bad signature before storing anything",
			body:       webhookEvent("validation.webhook", `{}`),
			wantStatus: http.StatusUnauthorized, badSignature: true,
		},
		{
			name:        "activates premium for a completed payment with a bounded expiry",
			body:        webhookEvent("payment.completed", `{"transaction_id":"tbx-1234",`+subjectCustom+`,"products":[]}`),
			wantStatus:  http.StatusNoContent,
			wantChanges: []appliedChange{{Action: billingrpc.ActionActivate, UserID: 1001, Expires: "2026-08-02"}},
			wantEvents:  processedEvent("tbx-1234"),
		},
		{
			name:        "TestPaymentCompletedWithExplicitExpiryIsNotOverridden",
			body:        webhookEvent("payment.completed", `{"transaction_id":"tbx-1234",`+subjectCustom+`,"products":[{"expires_at":"2027-01-01T00:00:00+00:00"}]}`),
			wantStatus:  http.StatusNoContent,
			wantChanges: []appliedChange{{Action: billingrpc.ActionActivate, UserID: 1001, Expires: "2027-01-01"}},
			wantEvents:  processedEvent("tbx-1234"),
		},
		{
			name:       "stores a failed event when the payment has no user id",
			body:       webhookEvent("payment.completed", `{"transaction_id":"tbx-1234","products":[]}`),
			wantStatus: http.StatusUnprocessableEntity,
			wantEvents: []recordedEvent{{Status: repository.WebhookFailed, TransactionID: "tbx-1234"}},
			wantError:  "user id",
		},
		{
			name:        "TestRefundRevokesEntitlementAndStoresProcessedState",
			body:        webhookEvent("payment.refunded", `{"transaction_id":"tbx-1234",`+subjectCustom+`}`),
			wantStatus:  http.StatusNoContent,
			wantChanges: []appliedChange{{Action: billingrpc.ActionRevoke, UserID: 1001, Continues: true}},
			wantEvents:  processedEvent("tbx-1234"),
		},
	}
}

func agreementPaymentCases() []webhookCase {
	const payment = `"transaction_id":"tbx-1234","recurring_payment_reference":"sub",` + subjectCustom
	var cases []webhookCase
	for _, tc := range []struct {
		name string
		body string
		want appliedChange
	}{
		{"a payment for an agreement without any date has an estimated end",
			webhookEvent("payment.completed", `{`+payment+`,"products":[{"expires_at":null}]}`),
			appliedChange{Action: billingrpc.ActionActivate, Expires: "2026-08-02", Estimated: true}},
		{"a payment for an agreement with only a creation date has an estimated end",
			webhookEvent("payment.completed", `{`+payment+`,"created_at":"2026-07-01T00:00:00Z"}`),
			appliedChange{Action: billingrpc.ActionActivate, Expires: "2026-08-01", Estimated: true}},
		{"a payment for an agreement with a product expiry has a known end",
			webhookEvent("payment.completed", `{`+payment+`,"products":[{"expires_at":"2026-07-20T00:00:00Z"}]}`),
			appliedChange{Action: billingrpc.ActionActivate, Expires: "2026-07-20"}},
		{"the start of an agreement is never estimated",
			webhookEvent("recurring-payment.started", `{"reference":"sub","initial_payment":{`+payment+`}}`),
			appliedChange{Action: billingrpc.ActionActivate, Expires: "2026-08-02"}},
		{"a refund of an agreement payment is never estimated",
			webhookEvent("payment.refunded", `{`+payment+`}`),
			appliedChange{Action: billingrpc.ActionRevoke, Continues: true}},
		{"an opened dispute of an agreement payment does not end the agreement",
			webhookEvent("payment.dispute.opened", `{`+payment+`}`),
			appliedChange{Action: billingrpc.ActionRevoke, Continues: true}},
		{"a lost dispute of an agreement payment does not end the agreement",
			webhookEvent("payment.dispute.lost", `{`+payment+`}`),
			appliedChange{Action: billingrpc.ActionRevoke, Continues: true}},
		{"an opened dispute of an earlier month ends the plan",
			webhookEvent("payment.dispute.opened", `{`+payment+`,"created_at":"2026-05-01T00:00:00Z"}`),
			appliedChange{Action: billingrpc.ActionRevoke, Expires: "2026-06-01", Continues: true}},
		{"a refund of the running month ends the plan when the product expires on the refund date",
			webhookEvent("payment.refunded", `{`+payment+`,"created_at":"2026-06-20T00:00:00Z","products":[{"expires_at":"2026-07-02T00:00:00Z"}]}`),
			appliedChange{Action: billingrpc.ActionRevoke, Expires: "2026-07-20", Continues: true}},
		{"a refund keeps a product expiry later than one month",
			webhookEvent("payment.refunded", `{`+payment+`,"created_at":"2026-05-01T00:00:00Z","products":[{"expires_at":"2026-08-01T00:00:00Z"}]}`),
			appliedChange{Action: billingrpc.ActionRevoke, Expires: "2026-08-01", Continues: true}},
	} {
		tc.want.UserID, tc.want.Reference = 1001, "sub"
		cases = append(cases, webhookCase{
			name: tc.name, body: tc.body, wantStatus: http.StatusNoContent,
			wantChanges: []appliedChange{tc.want}, wantEvents: processedEvent("tbx-1234"),
		})
	}
	return cases
}

func recurringWebhookCases() []webhookCase {
	return []webhookCase{
		{
			name:       "undated cancellation cannot extend coverage",
			body:       webhookEvent("recurring-payment.cancellation.requested", `{"reference":"tbx-r-1234","initial_payment":{"transaction_id":"tbx-init",`+subjectCustom+`}}`),
			wantStatus: http.StatusInternalServerError,
			wantEvents: []recordedEvent{{repository.WebhookFailed, "tbx-init", 1001}},
			wantError:  "missing purchase expiry",
		},
		{
			name:       "undated last payment preserves initial purchase expiry",
			body:       webhookEvent("recurring-payment.cancellation.requested", `{"reference":"sub","initial_payment":{"transaction_id":"first","custom":{"user_id":1001},"created_at":"2026-05-01T00:00:00Z"},"last_payment":{"transaction_id":"last","products":[{"expires_at":null}]},"next_payment_at":null}`),
			wantStatus: http.StatusNoContent, wantEvents: processedEvent("first"),
			wantChanges: []appliedChange{{Action: billingrpc.ActionCancelRequested, UserID: 1001, Expires: "2026-06-01", Reference: "sub"}},
		},
		{
			name:        "a withdrawn cancellation does not reinstate a removed plan",
			body:        webhookEvent("recurring-payment.cancellation.aborted", `{"reference":"sub","next_payment_at":"2026-07-20T00:00:00Z","initial_payment":{"transaction_id":"first",`+subjectCustom+`}}`),
			wantStatus:  http.StatusNoContent,
			wantChanges: []appliedChange{{Action: billingrpc.ActionCancelAborted, UserID: 1001, Reference: "sub", Expires: "2026-07-20"}},
			wantEvents:  processedEvent("first"),
		},
		{
			name:       "an undated dispute win cannot restore premium",
			body:       webhookEvent("payment.dispute.won", `{"transaction_id":"old","custom":{"user_id":"1001"},"products":[{"expires_at":null}]}`),
			wantStatus: http.StatusInternalServerError,
			wantEvents: []recordedEvent{{repository.WebhookFailed, "old", 1001}},
			wantError:  "missing purchase expiry",
		},
		{
			name:        "reads a renewal from its last payment",
			body:        webhookEvent("recurring-payment.renewed", `{"reference":"tbx-r-1234","last_payment":{"transaction_id":"tbx-renewal","custom":{"broadcaster_user_id":1001}}}`),
			wantStatus:  http.StatusNoContent,
			wantChanges: []appliedChange{{Action: billingrpc.ActionActivate, UserID: 1001, Expires: "2026-08-02", Reference: "tbx-r-1234"}},
			wantEvents:  processedEvent("tbx-renewal"),
		},
		{
			name:        "activates a trial until the trial ends",
			body:        webhookEvent("recurring-payment.trial.started", `{"reference":"tbx-r-trial","next_payment_at":"2026-07-16T00:00:00+00:00","initial_payment":{"transaction_id":"tbx-trial",`+subjectCustom+`}}`),
			wantStatus:  http.StatusNoContent,
			wantChanges: []appliedChange{{Action: billingrpc.ActionActivate, UserID: 1001, Expires: "2026-07-16", Reference: "tbx-r-trial"}},
			wantEvents:  processedEvent("tbx-trial"),
		},
		{
			name:        "an undated trial cancellation keeps access for 14 days from the start",
			body:        webhookEvent("recurring-payment.trial.cancelled", `{"reference":"tbx-r-trial","next_payment_at":null,"initial_payment":{"transaction_id":"tbx-trial","created_at":"2026-07-01T00:00:00Z",`+subjectCustom+`}}`),
			wantStatus:  http.StatusNoContent,
			wantChanges: []appliedChange{{Action: billingrpc.ActionCancelRequested, UserID: 1001, Expires: "2026-07-15", Reference: "tbx-r-trial"}},
			wantEvents:  processedEvent("tbx-trial"),
		},
		{
			name:        "marks a cancelled trial as cancel pending",
			body:        webhookEvent("recurring-payment.trial.cancelled", `{"reference":"tbx-r-trial","next_payment_at":"2026-07-16T00:00:00+00:00","initial_payment":{"transaction_id":"tbx-trial",`+subjectCustom+`}}`),
			wantStatus:  http.StatusNoContent,
			wantChanges: []appliedChange{{Action: billingrpc.ActionCancelRequested, UserID: 1001, Expires: "2026-07-16", Reference: "tbx-r-trial"}},
			wantEvents:  processedEvent("tbx-trial"),
		},
	}
}

func auditedWebhookCases() []webhookCase {
	return []webhookCase{
		{
			name:       "audits a trial end without changing the entitlement",
			body:       webhookEvent("recurring-payment.trial.ended", `{"reference":"tbx-r-trial"}`),
			wantStatus: http.StatusNoContent, wantEvents: ignoredEvent,
		},
		{
			name:       "acknowledges a trial start that has no payment",
			body:       webhookEvent("recurring-payment.trial.started", `{"reference":"tbx-r-trial","next_payment_at":"2026-07-16T00:00:00+00:00"}`),
			wantStatus: http.StatusNoContent, wantEvents: ignoredEvent, wantError: "no recordable",
		},
		{
			name:       "audits a declined payment as informational",
			body:       webhookEvent("payment.declined", `{"transaction_id":"tbx-1234",`+subjectCustom+`}`),
			wantStatus: http.StatusNoContent, wantEvents: []recordedEvent{{Status: repository.WebhookIgnored}},
		},
		{
			name:       "audits a closed dispute as informational",
			body:       webhookEvent("payment.dispute.closed", `{"transaction_id":"tbx-1234",`+subjectCustom+`}`),
			wantStatus: http.StatusNoContent, wantEvents: ignoredEvent,
		},
		{
			name:       "audits a provider status change as informational",
			body:       webhookEvent("recurring-payment.status.changed", `{"transaction_id":"tbx-1234",`+subjectCustom+`}`),
			wantStatus: http.StatusNoContent, wantEvents: ignoredEvent,
		},
		{
			name:        "maps a declined renewal to a payment failure",
			body:        webhookEvent("payment.declined", `{"transaction_id":"tbx-1","recurring_payment_reference":"tbx-r-9",`+subjectCustom+`}`),
			wantStatus:  http.StatusNoContent,
			wantChanges: []appliedChange{{Action: billingrpc.ActionPaymentFailed, UserID: 1001, Reference: "tbx-r-9", Expires: "2026-07-02"}},
			wantEvents:  processedEvent("tbx-1"),
		},
		{
			name:       "ignores a declined one-off payment",
			body:       webhookEvent("payment.declined", `{"transaction_id":"tbx-2",`+subjectCustom+`}`),
			wantStatus: http.StatusNoContent, wantEvents: []recordedEvent{{repository.WebhookIgnored, "", 0}},
		},
		{
			name:       "ignores a declined renewal without a user",
			body:       webhookEvent("payment.declined", `{"transaction_id":"tbx-3","recurring_payment_reference":"tbx-r-9"}`),
			wantStatus: http.StatusNoContent, wantEvents: []recordedEvent{{repository.WebhookIgnored, "", 0}},
		},
	}
}

func attributionCases() []webhookCase {
	return []webhookCase{
		{
			name:       "does not reinstate an expired purchase after a dispute",
			body:       webhookEvent("payment.dispute.won", `{"transaction_id":"old","created_at":"2026-01-01T00:00:00Z","custom":{"user_id":"1001"}}`),
			wantStatus: http.StatusNoContent, wantEvents: ignoredFor("old"),
		},
		{
			name:       "keeps the plan when an earlier month of the agreement is refunded",
			body:       webhookEvent("payment.refunded", `{"transaction_id":"old","recurring_payment_reference":"sub","created_at":"2026-05-01T00:00:00Z",`+subjectCustom+`}`),
			wantStatus: http.StatusNoContent, wantEvents: ignoredFor("old"),
		},
		{
			name:       "cancellation uses latest payment expiry without a next payment",
			body:       webhookEvent("recurring-payment.cancellation.requested", `{"reference":"sub","initial_payment":{"transaction_id":"first","custom":{"user_id":1001},"products":[{"expires_at":"2026-01-01T00:00:00Z"}]},"last_payment":{"transaction_id":"last","custom":null,"products":[{"expires_at":"2026-07-20T00:00:00Z"}]}}`),
			wantStatus: http.StatusNoContent, wantEvents: processedEvent("first"),
			wantChanges: []appliedChange{{Action: billingrpc.ActionCancelRequested, UserID: 1001, Reference: "sub", Expires: "2026-07-20"}},
		},
		{
			name:       "an ended agreement covers up to its end event",
			body:       webhookEvent("recurring-payment.ended", `{"reference":"sub","initial_payment":{"transaction_id":"first","created_at":"2026-06-18T00:00:00Z",`+subjectCustom+`}}`),
			wantStatus: http.StatusNoContent, wantEvents: processedEvent("first"),
			wantChanges: []appliedChange{{Action: billingrpc.ActionRevoke, UserID: 1001, Reference: "sub", Expires: "2026-07-02"}},
		},
		{
			name:       "ignores provider customer and product identities in favor of Twitch custom data",
			body:       webhookEvent("payment.completed", `{"transaction_id":"tbx-a","customer":{"username":{"id":55}},"products":[{"username":{"id":77},"custom":{"twitch_user_id":"1001"}}]}`),
			wantStatus: http.StatusNoContent, wantEvents: processedEvent("tbx-a"),
			wantChanges: []appliedChange{{Action: billingrpc.ActionActivate, UserID: 1001, Expires: "2026-08-02"}},
		},
		{
			name:       "renews using original Twitch attribution and the latest transaction and expiry",
			body:       webhookEvent("recurring-payment.renewed", `{"reference":"tbx-r","initial_payment":{"transaction_id":"first","custom":{"user_id":"1001","username":"old_login"}},"last_payment":{"transaction_id":"latest","custom":[ ],"customer":{"username":{"id":44}},"products":[{"custom":[],"expires_at":"2026-10-06T00:00:00Z"}]}}`),
			wantStatus: http.StatusNoContent, wantEvents: processedEvent("latest"),
			wantChanges: []appliedChange{{Action: billingrpc.ActionActivate, UserID: 1001, Reference: "tbx-r", Expires: "2026-10-06"}},
		},
		{
			name:       "rejects a change of Twitch account on renewal",
			body:       webhookEvent("recurring-payment.renewed", `{"reference":"tbx-r","initial_payment":{"transaction_id":"first","custom":{"user_id":"1001"}},"last_payment":{"transaction_id":"latest","custom":{"user_id":"44"}}}`),
			wantStatus: http.StatusUnprocessableEntity, wantEvents: []recordedEvent{{Status: repository.WebhookFailed, TransactionID: "latest"}}, wantError: "conflicting",
		},
		{
			name:       "audits a trial without a custom Twitch ID",
			body:       webhookEvent("recurring-payment.trial.started", `{"reference":"tbx-r","initial_payment":{"transaction_id":"first","customer":{"username":{"id":"1001"}}}}`),
			wantStatus: http.StatusNoContent, wantEvents: []recordedEvent{{Status: repository.WebhookIgnored, TransactionID: "first"}}, wantError: "user id missing",
		},
	}
}

func TestUntrustedPaymentIdentity(t *testing.T) {
	for _, tc := range []struct{ name, fields string }{
		{"provider IDs only", `"customer":{"username":{"id":1001}},"products":[{"username":{"id":"1001"}}]`},
		{"login only", `"custom":{"username":"1001"}`},
		{"zero beneficiary", `"custom":{"user_id":"0","twitch_user_id":"1001"}`},
		{"conflicting aliases", `"custom":{"user_id":"1001","broadcaster_user_id":1002}`},
		{"conflicting products", `"products":[{"custom":{"user_id":"1001"}},{"custom":{"user_id":"1002"}}]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{}
			body := webhookEvent("payment.completed", `{"transaction_id":"bad",`+tc.fields+`}`)
			require.Equal(t, http.StatusUnprocessableEntity, postWebhook(t, newTestApp(store), body))
			assert.Empty(t, store.changes)
			assert.Equal(t, []recordedEvent{{Status: repository.WebhookFailed, TransactionID: "bad"}}, recordedEvents(store.events))
		})
	}
}

func webhookCases() []webhookCase {
	return slices.Concat(paymentWebhookCases(), agreementPaymentCases(), recurringWebhookCases(), auditedWebhookCases(), attributionCases(), returnedPaymentCases(), refundedRenewalCases())
}

func TestWebhookProcessing(t *testing.T) {
	for _, tc := range webhookCases() {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{events: tc.earlier}
			resp := doWebhook(t, newTestApp(store), tc.body, !tc.badSignature)
			defer resp.Body.Close()
			recorded := store.events[len(tc.earlier):]

			assert.Equal(t, tc.wantStatus, resp.StatusCode)
			if tc.wantBody != "" {
				payload, err := io.ReadAll(resp.Body)
				require.NoError(t, err)
				assert.JSONEq(t, tc.wantBody, string(payload))
			}
			assert.Equal(t, tc.wantChanges, appliedChanges(store.changes))
			assert.Equal(t, tc.wantEvents, recordedEvents(recorded))
			if tc.wantError != "" {
				assert.Contains(t, recorded[0].Error, tc.wantError)
			}
		})
	}
}

func TestDisputeWonOnOneTimePurchaseCarriesBoundedExpiry(t *testing.T) {
	store := &fakeStore{}
	app := newTestApp(store)

	assert.Equal(t, http.StatusNoContent, postWebhook(t, app, `{"id":"evt-dispute-open","type":"payment.dispute.opened","date":"2026-07-02T00:00:00+00:00","subject":{"transaction_id":"tbx-1234","custom":{"user_id":"1001"}}}`))
	assert.Equal(t, http.StatusNoContent, postWebhook(t, app, `{"id":"evt-dispute-won","type":"payment.dispute.won","date":"2026-07-05T00:00:00+00:00","subject":{"transaction_id":"tbx-1234","created_at":"2026-07-01T00:00:00Z","custom":{"user_id":"1001"},"products":[]}}`))

	assert.Equal(t, []appliedChange{
		{Action: billingrpc.ActionRevoke, UserID: 1001, Continues: true},
		{Action: billingrpc.ActionCancelAborted, UserID: 1001, Expires: "2026-08-01", Reinstates: true},
	}, appliedChanges(store.changes), "a settled one-time payment must not reinstate premium with no expiry")
}

func TestBillingIncidentReceivesAllowlistedSummary(t *testing.T) {
	store := &fakeStore{}
	app := New(store, Config{
		WebhookSecret: testSecret,
		ApplyBilling:  applyFor(store),
		RecordBillingIncident: func(_ context.Context, incident BillingIncident) error {
			store.incidents = append(store.incidents, incident)
			return nil
		},
	}, nil)
	body := `{"id":"evt-incident","type":"payment.completed","date":"2026-07-02T00:00:00Z","subject":{"transaction_id":"tbx-incident","custom":{"user_id":"1001"}}}`

	resp := doWebhook(t, app, body, true)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	require.Len(t, store.incidents, 1)
	assert.Equal(t, BillingIncident{EventID: "evt-incident", EventType: "payment.completed", Action: string(billingrpc.ActionActivate), TransactionID: "tbx-incident", UserID: 1001, OccurredAt: time.Date(2026, 7, 2, 0, 0, 0, 0, time.UTC)}, store.incidents[0])
}

func TestBillingIncidentFailureRetriesWebhook(t *testing.T) {
	store := &fakeStore{}
	app := New(store, Config{
		WebhookSecret: testSecret,
		ApplyBilling:  applyFor(store),
		RecordBillingIncident: func(context.Context, BillingIncident) error {
			return errors.New("incident store unavailable")
		},
	}, nil)
	body := `{"id":"evt-incident-fail","type":"payment.completed","date":"2026-07-02T00:00:00Z","subject":{"transaction_id":"tbx-incident-fail","custom":{"user_id":"1001"}}}`

	resp := doWebhook(t, app, body, true)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	require.Len(t, store.events, 1)
	assert.Equal(t, repository.WebhookFailed, store.events[0].Status)
	assert.Len(t, store.changes, 1, "the paid entitlement is applied before incident reconciliation")
}

func TestWebhookWorkEndsBeforeWriteTimeout(t *testing.T) {
	store := &fakeStore{}
	var applyDeadline, notifyDeadline time.Time
	app := New(store, Config{
		WebhookSecret: testSecret,
		ApplyBilling: func(ctx context.Context, req billingrpc.ApplyRequest) error {
			applyDeadline, _ = ctx.Deadline()
			return applyFor(store)(ctx, req)
		},
		NotifyGift: func(ctx context.Context, _ GiftNotice) error {
			notifyDeadline, _ = ctx.Deadline()
			return nil
		},
	}, nil)
	started := time.Now()

	assert.Equal(t, http.StatusNoContent, postWebhook(t, app, giftCase("evt-deadline", "payment.completed", `{"transaction_id":"tbx-deadline","custom":`+signedGift(t, 111, "")+`}`)))

	for name, deadline := range map[string]time.Time{"billing": applyDeadline, "gift": notifyDeadline} {
		require.False(t, deadline.IsZero(), name+" must run under a deadline")
		assert.True(t, deadline.Before(started.Add(WriteTimeout)), name+" deadline must leave room to write the reply")
	}
}
