// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"ItsBagelBot/app/db/transactions/ent"
	"ItsBagelBot/app/db/transactions/ent/predicate"
	"ItsBagelBot/app/db/transactions/ent/tebexwebhookevents"
	"ItsBagelBot/internal/utils"
	"ItsBagelBot/pkg/db"
)

type Transactions struct {
	client *ent.Client
}

type WebhookStatus string

const (
	WebhookProcessed  WebhookStatus = "processed"
	WebhookFailed     WebhookStatus = "failed"
	WebhookIgnored    WebhookStatus = "ignored"
	WebhookValidation WebhookStatus = "validation"
)

const EventRecurringEnded = "recurring-payment.ended"

type WebhookEvent struct {
	ID            string
	Type          string
	Status        WebhookStatus
	TransactionID string
	UserID        uint64
	CoversUntil   *time.Time
	Error         string
	CreatedAt     time.Time

	RecurringReference string
	OccurredAt         *time.Time
}

func NewTransactions(client *ent.Client) *Transactions {
	return &Transactions{
		client: client,
	}
}

func (r *Transactions) LogWebhookEvent(ctx context.Context, event WebhookEvent) error {
	err := r.createWebhookEvent(ctx, event)
	if ent.IsConstraintError(err) {
		return nil
	}
	return err
}

func (r *Transactions) SaveWebhookEvent(ctx context.Context, event WebhookEvent) error {
	err := r.createWebhookEvent(ctx, event)
	if !ent.IsConstraintError(err) {
		return err
	}
	return r.updateWebhookEvent(ctx, event)
}

func (r *Transactions) createWebhookEvent(ctx context.Context, event WebhookEvent) error {
	if event.ID == "" {
		return errors.New("webhook id required")
	}
	if event.Type == "" {
		return errors.New("webhook type required")
	}
	status, err := webhookStatus(event.Status)
	if err != nil {
		return err
	}

	return db.WithExec(ctx, func(ctx context.Context) error {
		create := r.client.TebexWebhookEvents.Create().
			SetID(event.ID).
			SetEventType(event.Type).
			SetStatus(status).
			SetNillableCoversUntil(event.CoversUntil).
			SetNillableRecurringReference(named(event.RecurringReference)).
			SetNillableOccurredAt(event.OccurredAt)

		if event.TransactionID != "" {
			create.SetTransactionID(event.TransactionID)
		}
		if event.UserID != 0 {
			create.SetUserID(event.UserID)
		}
		if event.Error != "" {
			create.SetError(truncateWebhookError(event.Error))
		}

		return create.Exec(ctx)
	})
}

func named(reference string) *string {
	if reference == "" {
		return nil
	}
	return &reference
}

func replaceableRow(event WebhookEvent) predicate.TebexWebhookEvents {
	row := tebexwebhookevents.IDEQ(event.ID)
	if event.Status == WebhookProcessed {
		return row
	}
	return tebexwebhookevents.And(row, tebexwebhookevents.StatusNEQ(tebexwebhookevents.StatusProcessed))
}

func (r *Transactions) updateWebhookEvent(ctx context.Context, event WebhookEvent) error {
	status, err := webhookStatus(event.Status)
	if err != nil {
		return err
	}

	return db.WithExec(ctx, func(ctx context.Context) error {
		update := r.client.TebexWebhookEvents.Update().
			Where(replaceableRow(event)).
			SetStatus(status).
			SetNillableCoversUntil(event.CoversUntil).
			SetNillableRecurringReference(named(event.RecurringReference)).
			SetNillableOccurredAt(event.OccurredAt)

		if event.TransactionID != "" {
			update.SetTransactionID(event.TransactionID)
		} else {
			update.ClearTransactionID()
		}
		if event.UserID != 0 {
			update.SetUserID(event.UserID)
		} else {
			update.ClearUserID()
		}
		if event.Error != "" {
			update.SetError(truncateWebhookError(event.Error))
		} else {
			update.ClearError()
		}

		return update.Exec(ctx)
	})
}

func (r *Transactions) HasBillingHistory(ctx context.Context, userID uint64) (bool, error) {
	return db.WithQuery(ctx, func(ctx context.Context) (bool, error) {
		return r.client.TebexWebhookEvents.Query().Where(
			tebexwebhookevents.UserIDEQ(userID),
			tebexwebhookevents.StatusEQ(tebexwebhookevents.StatusProcessed),
		).Exist(ctx)
	})
}

func (r *Transactions) EarlierEventTypes(ctx context.Context, event WebhookEvent) ([]string, error) {
	return db.WithQuery(ctx, func(ctx context.Context) ([]string, error) {
		return r.client.TebexWebhookEvents.Query().
			Where(tebexwebhookevents.TransactionIDEQ(event.TransactionID), tebexwebhookevents.IDNEQ(event.ID)).
			Select(tebexwebhookevents.FieldEventType).
			Strings(ctx)
	})
}

func (r *Transactions) UserPaymentEvents(ctx context.Context, userID uint64) ([]WebhookEvent, error) {
	rows, err := db.WithQuery(ctx, func(ctx context.Context) ([]*ent.TebexWebhookEvents, error) {
		return r.client.TebexWebhookEvents.Query().
			Where(tebexwebhookevents.UserIDEQ(userID), tebexwebhookevents.TransactionIDNEQ("")).
			All(ctx)
	})
	if err != nil {
		return nil, err
	}
	events := make([]WebhookEvent, 0, len(rows))
	for _, row := range rows {
		events = append(events, WebhookEvent{
			ID: row.ID, Type: row.EventType, Status: WebhookStatus(row.Status),
			TransactionID: row.TransactionID, UserID: row.UserID, CoversUntil: row.CoversUntil, Error: row.Error,
			CreatedAt: row.CreatedAt, RecurringReference: row.RecurringReference, OccurredAt: row.OccurredAt,
		})
	}
	return events, nil
}

type Agreement struct {
	UserID    uint64
	Reference string
	Since     time.Time
}

func (r *Transactions) RunningAgreements(ctx context.Context, since time.Time) ([]Agreement, error) {
	rows, err := db.WithQuery(ctx, func(ctx context.Context) ([]*ent.TebexWebhookEvents, error) {
		return r.client.TebexWebhookEvents.Query().
			Where(tebexwebhookevents.CreatedAtGTE(since), tebexwebhookevents.RecurringReferenceNEQ(""), tebexwebhookevents.UserIDNEQ(0)).
			Order(ent.Asc(tebexwebhookevents.FieldCreatedAt, tebexwebhookevents.FieldID)).
			All(ctx)
	})
	if err != nil {
		return nil, err
	}
	skipped := endedReferences(rows)
	var running []Agreement
	for _, row := range rows {
		if !skipped[row.RecurringReference] {
			skipped[row.RecurringReference] = true
			running = append(running, Agreement{UserID: row.UserID, Reference: row.RecurringReference, Since: happenedAt(row)})
		}
	}
	return running, nil
}

func happenedAt(row *ent.TebexWebhookEvents) time.Time {
	if row.OccurredAt == nil {
		return row.CreatedAt
	}
	return *row.OccurredAt
}

func endedReferences(rows []*ent.TebexWebhookEvents) map[string]bool {
	ended := map[string]bool{}
	for _, row := range rows {
		if row.EventType == EventRecurringEnded {
			ended[row.RecurringReference] = true
		}
	}
	return ended
}

func webhookStatus(status WebhookStatus) (tebexwebhookevents.Status, error) {

	switch status {
	case WebhookProcessed:
		return tebexwebhookevents.StatusProcessed, nil
	case WebhookFailed:
		return tebexwebhookevents.StatusFailed, nil
	case WebhookIgnored:
		return tebexwebhookevents.StatusIgnored, nil
	case WebhookValidation:
		return tebexwebhookevents.StatusValidation, nil
	default:
		return "", errors.New("invalid webhook status")
	}
}

func truncateWebhookError(msg string) string {
	return utils.TruncateRunes(strings.TrimSpace(msg), 500)
}
