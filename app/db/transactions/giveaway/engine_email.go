// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package giveaway

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"ItsBagelBot/app/db/transactions/ent"
	"ItsBagelBot/app/db/transactions/ent/awardemail"
	"ItsBagelBot/app/db/transactions/ent/giveawayalert"
	"ItsBagelBot/app/db/transactions/mail"
	giveawaysrpc "ItsBagelBot/internal/domain/rpc/giveaways"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/db"
)

type GiveawayMailer interface {
	PrepareGiveaway(mail.GiveawayMessage) (mail.PreparedContent, error)
	DeliverPrepared(context.Context, mail.Delivery) (mail.Receipt, error)
}

var ErrMissingContact = errors.New("winner has no usable contact email")

const emailProviderDedupWindow = 24 * time.Hour

func (e *Engine) awardEmail(ctx context.Context, awardID string, kind emailKind) error {
	if e.users == nil || e.mailer == nil {
		return e.emailDependencyFailure(ctx, awardID)
	}
	award, err := e.store.DB.GiveawayAward.Get(ctx, awardID)
	if err != nil {
		return err
	}
	row, err := e.emailRecord(ctx, award, kind)
	if err != nil {
		return err
	}
	if row.State == string(giveawaysrpc.EmailAccepted) {
		return e.afterEmailAccepted(ctx, row)
	}
	if row.State == string(giveawaysrpc.EmailNeedsReview) {
		return e.updateAwardEmailState(ctx, row, giveawaysrpc.EmailNeedsReview)
	}
	return e.sendAwardEmail(ctx, row, award.UserID)
}

func (e *Engine) emailDependencyFailure(ctx context.Context, awardID string) error {
	if err := e.alert(ctx, awardID, alertEmail, "giveaway mail dependencies unavailable"); err != nil {
		return err
	}
	return errors.New("giveaway mail dependencies unavailable")
}

func (e *Engine) emailRecord(ctx context.Context, award *ent.GiveawayAward, kind emailKind) (*ent.AwardEmail, error) {
	row, err := e.store.DB.AwardEmail.Query().Where(awardemail.AwardIDEQ(award.ID), awardemail.KindEQ(string(kind))).Only(ctx)
	if !ent.IsNotFound(err) {
		return row, err
	}
	coverage, err := e.users.Coverage(ctx, award.UserID)
	if err != nil {
		return nil, errors.New("winner subscription lookup unavailable")
	}
	message := awardMessage(award, recurringReference(coverage) != "")
	message.Locale = coverage.Locale
	message.Confirmation = kind == emailConfirmation
	if kind == emailConfirmation && message.BillingPending {
		return nil, errors.New("prize confirmation is not ready")
	}
	content, err := e.mailer.PrepareGiveaway(message)
	if err != nil {
		return nil, mail.ErrInvalidMessage
	}
	encoded, err := codec.Marshal(content)
	if err != nil {
		return nil, mail.ErrInvalidMessage
	}
	builder := e.store.DB.AwardEmail.Create().
		SetID(award.ID + ":" + string(kind)).SetAwardID(award.ID).SetKind(string(kind)).
		SetTemplateVersion(mail.GiveawayTemplateVersion).
		SetDeliveryKey("giveaway:" + award.ID + ":" + string(kind) + ":v1").
		SetMonths(message.Months).SetSubscriber(message.Subscriber).
		SetBillingPending(message.BillingPending).
		SetContentJSON(string(encoded)).SetCreatedAt(e.now()).SetUpdatedAt(e.now())
	if !message.Start.IsZero() {
		builder.SetPeriodStart(message.Start).SetPeriodEnd(message.End)
	}
	return builder.Save(ctx)
}

func awardMessage(award *ent.GiveawayAward, subscriber bool) mail.GiveawayMessage {
	confirmed := confirmedAward(award)
	message := mail.GiveawayMessage{Months: award.PrizeMonths, Subscriber: subscriber, BillingPending: !confirmed}
	if confirmed {
		message.Start, message.End = award.ConfirmedStart, award.ConfirmedEnd
	}
	return message
}

func confirmedAward(award *ent.GiveawayAward) bool {
	if award.ConfirmedStart.IsZero() || !award.ConfirmedEnd.After(award.ConfirmedStart) {
		return false
	}
	return award.BillingState == string(giveawaysrpc.BillingProtected) || award.BillingState == string(giveawaysrpc.BillingNotRequired)
}

func (e *Engine) sendAwardEmail(ctx context.Context, row *ent.AwardEmail, userID uint64) error {
	if row.FirstAttemptAt != nil && !e.now().Before(row.FirstAttemptAt.Add(emailProviderDedupWindow)) {
		return e.reviewEmail(ctx, row, "provider deduplication window expired with acceptance unconfirmed")
	}
	address, err := e.users.Email(ctx, userID)
	if err != nil {
		return errors.New("winner email lookup unavailable")
	}
	if validate.Email(address) != nil {
		return e.missingEmail(ctx, row)
	}
	if row.RecipientHash != "" && row.RecipientHash != recipientHash(address) {
		return e.reviewEmail(ctx, row, "winner contact changed after the first delivery attempt")
	}
	return e.deliverEmail(ctx, row, address)
}

func recipientHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func (e *Engine) missingEmail(ctx context.Context, row *ent.AwardEmail) error {
	if err := e.emailState(ctx, row, giveawaysrpc.EmailMissingContact, errorMissingContact); err != nil {
		return err
	}
	if err := e.alert(ctx, row.AwardID, alertMissingContact, ErrMissingContact.Error()); err != nil {
		return err
	}
	return ErrMissingContact
}

func (e *Engine) reviewEmail(ctx context.Context, row *ent.AwardEmail, reason string) error {
	if err := e.emailState(ctx, row, giveawaysrpc.EmailNeedsReview, errorAmbiguousDelivery); err != nil {
		return err
	}
	return e.alert(ctx, row.AwardID, alertEmailAmbiguous, reason)
}

func (e *Engine) emailState(ctx context.Context, row *ent.AwardEmail, state giveawaysrpc.EmailState, category errorCategory) error {
	_, err := row.Update().SetState(string(state)).SetErrorCategory(string(category)).SetUpdatedAt(e.now()).Save(ctx)
	if err != nil {
		return err
	}
	return e.updateAwardEmailState(ctx, row, state)
}

func (e *Engine) updateAwardEmailState(ctx context.Context, row *ent.AwardEmail, state giveawaysrpc.EmailState) error {
	_, err := e.store.DB.GiveawayAward.UpdateOneID(row.AwardID).SetEmailState(string(state)).SetUpdatedAt(e.now()).Save(ctx)
	return err
}

func (e *Engine) deliverEmail(ctx context.Context, row *ent.AwardEmail, address string) error {
	var content mail.PreparedContent
	if codec.Unmarshal([]byte(row.ContentJSON), &content) != nil {
		return e.reviewEmail(ctx, row, "saved email content cannot be recovered")
	}
	update := row.Update().SetState(string(giveawaysrpc.EmailUncertain)).SetRecipientHash(recipientHash(address)).AddAttempts(1).SetUpdatedAt(e.now())
	if row.FirstAttemptAt == nil {
		update.SetFirstAttemptAt(e.now())
	}
	if _, err := update.Save(ctx); err != nil {
		return err
	}
	receipt, err := e.mailer.DeliverPrepared(ctx, mail.Delivery{To: address, Key: row.DeliveryKey, Content: content})
	if err != nil {
		return e.failedEmailDelivery(ctx, row, err)
	}
	if receipt.ProviderID == "" {
		return e.failedEmailDelivery(ctx, row, mail.ErrUnconfirmed)
	}
	if _, err := row.Update().SetState(string(giveawaysrpc.EmailAccepted)).SetProviderMessageID(receipt.ProviderID).SetAcceptedAt(e.now()).SetErrorCategory("").SetLastError("").SetUpdatedAt(e.now()).Save(ctx); err != nil {
		return err
	}
	return e.afterEmailAccepted(ctx, row)
}

func (e *Engine) failedEmailDelivery(ctx context.Context, row *ent.AwardEmail, cause error) error {
	category := errorAmbiguousDelivery
	if errors.Is(cause, mail.ErrRateLimited) {
		category = errorRateLimited
	}
	if errors.Is(cause, mail.ErrInvalidMessage) {
		return e.reviewEmail(ctx, row, "saved giveaway message was rejected before delivery")
	}
	if err := e.emailState(ctx, row, giveawaysrpc.EmailUncertain, category); err != nil {
		return err
	}
	return mail.ErrUnconfirmed
}

func (e *Engine) afterEmailAccepted(ctx context.Context, row *ent.AwardEmail) error {
	if err := e.updateAwardEmailState(ctx, row, giveawaysrpc.EmailAccepted); err != nil {
		return err
	}
	if _, err := e.store.DB.GiveawayAlert.Update().Where(giveawayalert.AwardIDEQ(row.AwardID), giveawayalert.CategoryIn(string(alertEmail), string(alertMissingContact), string(alertEmailAmbiguous))).SetState(string(AlertResolved)).Save(ctx); err != nil {
		return err
	}
	if row.Kind == string(emailSelection) {
		return e.queueConfirmation(ctx, row.AwardID)
	}
	return nil
}

func (e *Engine) queueConfirmation(ctx context.Context, awardID string) error {
	award, err := e.store.DB.GiveawayAward.Get(ctx, awardID)
	if err != nil || !confirmedAward(award) {
		return err
	}
	selection, err := e.store.DB.AwardEmail.Query().Where(awardemail.AwardIDEQ(awardID), awardemail.KindEQ(string(emailSelection))).Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !confirmationNeeded(selection) {
		return nil
	}
	payload, err := codec.Marshal(map[string]string{"award_id": awardID})
	if err != nil {
		return err
	}
	return e.saveConfirmationQueue(ctx, selection, string(payload))
}

func confirmationNeeded(selection *ent.AwardEmail) bool {
	return selection.State == string(giveawaysrpc.EmailAccepted) && selection.BillingPending && !selection.ConfirmationQueued
}

func (e *Engine) saveConfirmationQueue(ctx context.Context, selection *ent.AwardEmail, payload string) error {
	awardID := selection.AwardID
	return db.WithTx(ctx, e.store.DB, func(tx *ent.Tx) error {
		if err := tx.GiveawayOutbox.Create().SetID(awardID + ":email:confirmation").SetAggregateID(awardID).
			SetEventType(string(eventEmailConfirmation)).SetPayloadJSON(payload).
			OnConflict().DoNothing().Exec(ctx); err != nil {
			return err
		}
		_, err := tx.AwardEmail.UpdateOneID(selection.ID).SetConfirmationQueued(true).Save(ctx)
		return err
	})
}

func (e *Engine) reconcileEmails(ctx context.Context) error {
	rows, err := e.store.DB.AwardEmail.Query().Where(awardemail.KindEQ(string(emailSelection)), awardemail.StateEQ(string(giveawaysrpc.EmailAccepted)), awardemail.BillingPendingEQ(true), awardemail.ConfirmationQueuedEQ(false)).All(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if err := e.queueConfirmation(ctx, row.AwardID); err != nil {
			return err
		}
	}
	return nil
}
