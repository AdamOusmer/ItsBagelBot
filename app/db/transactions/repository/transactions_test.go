// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/app/db/transactions/ent/enttest"
	"ItsBagelBot/app/db/transactions/ent/tebexwebhookevents"
	"ItsBagelBot/app/db/transactions/repository"

	"ItsBagelBot/internal/testdb"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSaveWebhookEventUpsertsState(t *testing.T) {

	client := enttest.Open(t, testdb.Driver, testdb.MemDSN("webhook-events"))
	t.Cleanup(func() { _ = client.Close() })

	repo := repository.NewTransactions(client)
	ctx := context.Background()

	require.NoError(t, repo.SaveWebhookEvent(ctx, repository.WebhookEvent{
		ID:            "evt-1234",
		Type:          "payment.completed",
		Status:        repository.WebhookFailed,
		TransactionID: "tbx-1234",
		Error:         "payment user id missing",
	}))

	row := client.TebexWebhookEvents.GetX(ctx, "evt-1234")
	assert.Equal(t, []any{tebexwebhookevents.StatusFailed, "payment user id missing", "tbx-1234", uint64(0)}, []any{row.Status, row.Error, row.TransactionID, row.UserID})

	require.NoError(t, repo.SaveWebhookEvent(ctx, repository.WebhookEvent{
		ID:            "evt-1234",
		Type:          "payment.completed",
		Status:        repository.WebhookProcessed,
		TransactionID: "tbx-1234",
		UserID:        1001,
	}))

	row = client.TebexWebhookEvents.GetX(ctx, "evt-1234")
	assert.Equal(t, []any{tebexwebhookevents.StatusProcessed, "", "tbx-1234", uint64(1001)}, []any{row.Status, row.Error, row.TransactionID, row.UserID})
}

func TestEarlierEventTypesListOneTransaction(t *testing.T) {
	client := enttest.Open(t, testdb.Driver, testdb.MemDSN("payment-event-types"))
	t.Cleanup(func() { _ = client.Close() })
	repo := repository.NewTransactions(client)

	for _, event := range []repository.WebhookEvent{
		{ID: "evt-1", Type: "payment.completed", Status: repository.WebhookFailed, TransactionID: "tbx-1234"},
		{ID: "evt-2", Type: "payment.refunded", Status: repository.WebhookProcessed, TransactionID: "tbx-1234"},
		{ID: "evt-3", Type: "payment.dispute.opened", Status: repository.WebhookProcessed, TransactionID: "tbx-5678"},
		{ID: "evt-4", Type: "payment.dispute.closed", Status: repository.WebhookIgnored},
	} {
		require.NoError(t, repo.SaveWebhookEvent(t.Context(), event))
	}

	for transactionID, want := range map[string][]string{
		"tbx-1234": {"payment.completed", "payment.refunded"},
		"tbx-5678": {"payment.dispute.opened"},
		"tbx-9999": {},
	} {
		types, err := repo.EarlierEventTypes(t.Context(), repository.WebhookEvent{ID: "wbh-current", TransactionID: transactionID})
		require.NoError(t, err)
		assert.ElementsMatch(t, want, types, transactionID)
	}
}

func TestUserPaymentEventsKeepWhatAPurchaseCovers(t *testing.T) {
	client := enttest.Open(t, testdb.Driver, testdb.MemDSN("user-payment-events"))
	t.Cleanup(func() { _ = client.Close() })
	repo := repository.NewTransactions(client)
	until := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	failed := repository.WebhookEvent{ID: "evt-1", Type: "payment.completed", Status: repository.WebhookFailed, TransactionID: "tbx-1", UserID: 1001}
	processed := failed
	processed.Status, processed.CoversUntil, processed.RecurringReference = repository.WebhookProcessed, &until, "sub"

	for _, event := range []repository.WebhookEvent{
		failed, processed,
		{ID: "evt-2", Type: "payment.completed", Status: repository.WebhookProcessed, TransactionID: "tbx-2", UserID: 1002},
		{ID: "evt-3", Type: "validation.webhook", Status: repository.WebhookValidation},
	} {
		require.NoError(t, repo.SaveWebhookEvent(t.Context(), event))
	}

	require.NoError(t, repo.LogWebhookEvent(t.Context(), failed))
	require.NoError(t, repo.SaveWebhookEvent(t.Context(), failed))
	require.NoError(t, repo.SaveWebhookEvent(t.Context(), repository.WebhookEvent{ID: "evt-1", Type: "payment.completed", Status: repository.WebhookIgnored}))
	events, err := repo.UserPaymentEvents(t.Context(), 1001)
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.WithinDuration(t, time.Now(), events[0].CreatedAt, time.Minute)
	events[0].CreatedAt = time.Time{}
	assert.Equal(t, []repository.WebhookEvent{processed}, events)
}

func TestRunningAgreementsLeaveOutEndedOnes(t *testing.T) {
	client := enttest.Open(t, testdb.Driver, testdb.MemDSN("running-agreements"))
	t.Cleanup(func() { _ = client.Close() })
	repo := repository.NewTransactions(client)
	started := time.Now().Add(-48 * time.Hour).UTC().Truncate(time.Second)
	for _, event := range []repository.WebhookEvent{
		{ID: "evt-1", Type: "recurring-payment.started", UserID: 1001, RecurringReference: "running", OccurredAt: &started},
		{ID: "evt-2", Type: "recurring-payment.renewed", UserID: 1001, RecurringReference: "running"},
		{ID: "evt-3", Type: "recurring-payment.started", UserID: 1002, RecurringReference: "over"},
		{ID: "evt-4", Type: repository.EventRecurringEnded, UserID: 1002, RecurringReference: "over"},
		{ID: "evt-5", Type: "payment.completed", UserID: 1003},
	} {
		event.Status = repository.WebhookFailed
		require.NoError(t, repo.SaveWebhookEvent(t.Context(), event))
	}

	running, err := repo.RunningAgreements(t.Context(), time.Now().Add(-time.Hour))
	require.NoError(t, err)
	require.Len(t, running, 1)
	assert.WithinDuration(t, started, running[0].Since, 0)
	running[0].Since = time.Time{}
	assert.Equal(t, repository.Agreement{UserID: 1001, Reference: "running"}, running[0])

	later, err := repo.RunningAgreements(t.Context(), time.Now().Add(time.Hour))
	require.NoError(t, err)
	assert.Empty(t, later)
}
