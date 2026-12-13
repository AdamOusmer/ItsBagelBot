// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"ItsBagelBot/app/db/users/ent"
	"ItsBagelBot/app/db/users/ent/marketingconsent"
	"ItsBagelBot/app/db/users/ent/termsacceptance"
	"ItsBagelBot/app/db/users/ent/user"
	"ItsBagelBot/internal/domain/consent"
	"ItsBagelBot/internal/domain/i18n"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/db"
	"ItsBagelBot/pkg/entutil"
)

var (
	ErrConsentInvalid        = errors.New("invalid consent request")
	ErrConsentRequestUsed    = errors.New("consent request ID already used")
	ErrConsentMACUnavailable = errors.New("marketing address HMAC unavailable")
)

type TermsConsent struct {
	TermsVersion string
	Source       consent.Source
	Locale       string
	RequestID    string
}

type MarketingChoice struct {
	Status consent.MarketingStatus
	Source consent.Source
	Locale string
}

type consentWrite struct {
	tx    *ent.Tx
	owner *ent.User
	at    time.Time
}

type consentChange struct {
	changed    bool
	marketing  *MarketingChoice
	suppressed consent.SuppressionReason
}

func (c TermsConsent) valid() bool {
	if c.Source != consent.Welcome && c.Source != consent.Consent {
		return false
	}
	if !consent.IsPublishedTermsVersion(c.TermsVersion) || strings.TrimSpace(c.RequestID) == "" {
		return false
	}
	return i18n.Supported(c.Locale)
}

func (c MarketingChoice) valid() bool {
	if c.Status != consent.Granted && c.Status != consent.Withdrawn {
		return false
	}
	switch c.Source {
	case consent.Welcome, consent.Consent, consent.Settings, consent.Prompt, consent.PreferencePage:
		return c.Locale == "" || i18n.Supported(c.Locale)
	default:
		return false
	}
}

func (r *Users) SetConsent(ctx context.Context, id uint64, req TermsConsent) error {
	if !req.valid() {
		return ErrConsentInvalid
	}
	_, err := r.withConsentOwner(ctx, id, func(w consentWrite) (consentChange, error) {
		prior, err := w.tx.TermsAcceptance.Query().Where(termsacceptance.RequestIDEQ(req.RequestID)).Only(ctx)
		switch {
		case err == nil:
			return w.replayTerms(prior)
		case ent.IsNotFound(err):
			return w.recordConsent(ctx, req)
		default:
			return consentChange{}, err
		}
	})
	return err
}

func (w consentWrite) recordConsent(ctx context.Context, req TermsConsent) (consentChange, error) {
	if err := w.acceptTerms(ctx, req); err != nil {
		return consentChange{}, err
	}
	update := w.userUpdate().SetTermsVersion(max(w.owner.TermsVersion, req.TermsVersion))
	return consentChange{changed: true}, update.Exec(ctx)
}

func (w consentWrite) replayTerms(prior *ent.TermsAcceptance) (consentChange, error) {
	if prior.UserID != w.owner.ID || prior.AccountCreatedAt != w.owner.CreatedAt.UnixMicro() {
		return consentChange{}, ErrConsentRequestUsed
	}
	return consentChange{}, nil
}

func (w consentWrite) acceptTerms(ctx context.Context, req TermsConsent) error {
	err := w.tx.TermsAcceptance.Create().
		SetUserID(w.owner.ID).SetAccountCreatedAt(w.owner.CreatedAt.UnixMicro()).
		SetTermsVersion(req.TermsVersion).SetAcceptedAt(w.at).
		SetSource(termsacceptance.Source(req.Source)).SetLocale(req.Locale).SetRequestID(req.RequestID).
		Exec(ctx)
	if ent.IsConstraintError(err) {
		return ErrConsentRequestUsed
	}
	return err
}

func (r *Users) SetMarketing(ctx context.Context, id uint64, choice MarketingChoice) error {
	if !choice.valid() {
		return ErrConsentInvalid
	}
	_, err := r.withConsentOwner(ctx, id, func(w consentWrite) (consentChange, error) {
		return r.recordMarketing(ctx, w, choice)
	})
	return err
}

func (r *Users) SetSessionReplay(ctx context.Context, id uint64, on bool) error {
	_, err := r.withConsentOwner(ctx, id, func(w consentWrite) (consentChange, error) {
		return consentChange{changed: true}, w.userUpdate().SetSessionReplay(on).Exec(ctx)
	})
	return err
}

func (r *Users) recordMarketing(ctx context.Context, w consentWrite, choice MarketingChoice) (consentChange, error) {
	suppressed, err := r.applyMarketingChoice(ctx, w, choice)
	if err != nil {
		return consentChange{}, err
	}
	change := consentChange{changed: true, marketing: &choice, suppressed: suppressed}
	return change, w.projectMarketing(w.userUpdate(), choice.Status).Exec(ctx)
}

func (r *Users) applyMarketingChoice(ctx context.Context, w consentWrite, choice MarketingChoice) (consent.SuppressionReason, error) {
	if choice.Locale == "" {
		choice.Locale = w.owner.Locale
	}
	addressHMAC, err := r.marketingAddress(ctx, w, choice.Status)
	if err != nil {
		return "", err
	}
	record := marketingRecord{
		MarketingChoice: choice,
		policyVersion:   consent.MarketingPolicyVersion,
		textKey:         consent.MarketingTextKey,
		addressHMAC:     addressHMAC,
	}
	if err := w.appendMarketing(ctx, record); err != nil {
		return "", err
	}
	return w.reconcileSuppression(ctx, record)
}

func (r *Users) marketingAddress(ctx context.Context, w consentWrite, status consent.MarketingStatus) ([]byte, error) {
	if status == consent.Withdrawn && w.owner.MarketingStatus == user.MarketingStatusGranted {
		return w.grantedAddressHMAC(ctx)
	}
	if status == consent.Withdrawn && !r.canHashContactEmail(w.owner) {
		return nil, nil
	}
	email, err := r.openContactEmail(w.owner.ID, w.owner.EmailEnc)
	if err != nil {
		return nil, err
	}
	if r.marketingMAC == nil {
		return nil, ErrConsentMACUnavailable
	}
	return r.addressMAC(mailAddress(email))
}

func (r *Users) canHashContactEmail(owner *ent.User) bool {
	return len(owner.EmailEnc) > 0 && r.marketingMAC != nil
}

func (w consentWrite) grantedAddressHMAC(ctx context.Context) ([]byte, error) {
	grant, err := w.latestMarketingGrant(ctx)
	if err != nil {
		return nil, err
	}
	return grant.AddressHmac, nil
}

func (w consentWrite) latestMarketingGrant(ctx context.Context) (*ent.MarketingConsent, error) {
	return w.tx.MarketingConsent.Query().
		Where(marketingconsent.UserIDEQ(w.owner.ID), marketingconsent.AccountCreatedAtEQ(w.owner.CreatedAt.UnixMicro()),
			marketingconsent.StatusEQ(marketingconsent.StatusGranted)).
		Order(ent.Desc(marketingconsent.FieldID)).
		First(ctx)
}

type marketingRecord struct {
	MarketingChoice
	policyVersion string
	textKey       string
	addressHMAC   []byte
}

func (w consentWrite) appendMarketing(ctx context.Context, record marketingRecord) error {
	return w.tx.MarketingConsent.Create().
		SetUserID(w.owner.ID).SetAccountCreatedAt(w.owner.CreatedAt.UnixMicro()).
		SetStatus(marketingconsent.Status(record.Status)).SetSource(marketingconsent.Source(record.Source)).
		SetPolicyVersion(record.policyVersion).SetConsentTextKey(record.textKey).
		SetLocale(record.Locale).SetAddressHmac(record.addressHMAC).SetCreatedAt(w.at).
		Exec(ctx)
}

func (w consentWrite) userUpdate() *ent.UserUpdateOne {
	return w.tx.User.UpdateOneID(w.owner.ID)
}

func (w consentWrite) projectMarketing(update *ent.UserUpdateOne, status consent.MarketingStatus) *ent.UserUpdateOne {
	return update.SetMarketingStatus(user.MarketingStatus(status)).SetMarketingStatusAt(w.at)
}

func (r *Users) withConsentOwner(ctx context.Context, id uint64, apply func(consentWrite) (consentChange, error)) (consentChange, error) {
	if err := validate.UserID(id); err != nil {
		return consentChange{}, err
	}
	change, err := db.WithQuery(ctx, func(ctx context.Context) (consentChange, error) {
		return db.RetryWithTxResult(ctx, r.client, func(tx *ent.Tx) (consentChange, error) {
			owner, err := tx.User.Query().Where(user.IDEQ(id), entutil.ForUpdate).Only(ctx)
			if err != nil {
				return consentChange{}, err
			}
			return apply(consentWrite{tx: tx, owner: owner, at: time.Now().UTC()})
		})
	})
	if err != nil {
		return change, err
	}
	r.recordConsentAnalytics(change)
	if !change.changed {
		return change, nil
	}
	r.Invalidate(id)
	return change, r.publishChanged(ctx, id)
}
