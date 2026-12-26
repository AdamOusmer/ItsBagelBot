// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package web

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"ItsBagelBot/app/db/transactions/kofi"
	"ItsBagelBot/app/db/transactions/repository"
	billingrpc "ItsBagelBot/internal/domain/rpc/billing"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/health"
	"ItsBagelBot/pkg/monitor"

	"github.com/go-chi/chi/v5"
	"github.com/newrelic/go-agent/v3/newrelic"
	"go.uber.org/zap"
)

const maxBodyBytes = 256 * 1024

const (
	// Must outlast /drain's 10s sleep: the deadline arms at request read.
	WriteTimeout  = 15 * time.Second
	webhookBudget = WriteTimeout - 3*time.Second
)

type Store interface {
	SaveWebhookEvent(ctx context.Context, event repository.WebhookEvent) error
	LogWebhookEvent(ctx context.Context, event repository.WebhookEvent) error
	EarlierEventTypes(ctx context.Context, event repository.WebhookEvent) ([]string, error)
	UserPaymentEvents(ctx context.Context, userID uint64) ([]repository.WebhookEvent, error)
}

type GiftNotice struct {
	WebhookID     string
	RecipientID   uint64
	GiftedByID    uint64
	GiftedByLogin string
	GiftMessage   string
}

type BillingIncident struct {
	EventID       string
	EventType     string
	Action        string
	TransactionID string
	UserID        uint64
	OccurredAt    time.Time
}

type billingWork struct {
	event  tebexEvent
	action billingrpc.Action
	notify bool
}

type eventAudit struct {
	event   tebexEvent
	status  repository.WebhookStatus
	payment recordablePayment
	message string
}

type eventFailure struct {
	event   tebexEvent
	payment recordablePayment
	status  int
	cause   error
}

type appliedEvent struct {
	event   tebexEvent
	payment recordablePayment
	action  billingrpc.Action
}

type Config struct {
	WebhookSecret         string
	Health                *health.Set
	NotifyGift            func(ctx context.Context, notice GiftNotice) error
	ApplyBilling          func(ctx context.Context, req billingrpc.ApplyRequest) error
	RecordBillingIncident func(ctx context.Context, incident BillingIncident) error
	KofiToken             kofi.Token
	Donations             DonationRecorder
	App                   *newrelic.Application
}

type Server struct {
	store Store
	cfg   Config
	log   *zap.Logger
}

func New(store Store, cfg Config, log *zap.Logger) http.Handler {

	if log == nil {
		log = zap.NewNop()
	}

	s := &Server{
		store: store,
		cfg:   cfg,
		log:   log,
	}

	r := chi.NewRouter()

	hs := cfg.Health
	if hs == nil {
		hs = health.NewSet("transactions")
	}
	r.Get("/healthz", hs.Liveness())
	r.Get("/readyz", hs.Readiness())
	r.Get("/status", hs.Status())
	r.Get("/drain", health.Drain())

	r.Group(func(r chi.Router) {
		r.Use(transactionMiddleware(cfg.App))
		r.Get("/tebex", s.tebexReachable)
		r.Get("/tebex/", s.tebexReachable)
		r.Get("/webhooks/tebex", s.tebexReachable)
		r.Get("/webhooks/tebex/", s.tebexReachable)
		r.Post("/tebex", s.tebexWebhook)
		r.Post("/tebex/", s.tebexWebhook)
		r.Post("/webhooks/tebex", s.tebexWebhook)
		r.Post("/webhooks/tebex/", s.tebexWebhook)
		r.Post("/kofi", s.kofiWebhook)
		r.Post("/kofi/", s.kofiWebhook)
		r.Post("/webhooks/kofi", s.kofiWebhook)
		r.Post("/webhooks/kofi/", s.kofiWebhook)
	})

	return r
}

func transactionMiddleware(app *newrelic.Application) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			txn := app.StartTransaction(r.Method + " " + r.URL.Path)
			defer txn.End()

			txn.SetWebRequestHTTP(r)
			w = txn.SetWebResponse(w)
			next.ServeHTTP(w, r.WithContext(newrelic.NewContext(r.Context(), txn)))
		})
	}
}

func (s *Server) tebexReachable(w http.ResponseWriter, _ *http.Request) {
	sendOK(w)
}

func (s *Server) tebexWebhook(w http.ResponseWriter, r *http.Request) {

	ctx, cancel := context.WithTimeout(r.Context(), webhookBudget)
	defer cancel()

	body, ok := s.verifiedBody(w, r)
	if !ok {
		return
	}

	var event tebexEvent
	if err := codec.Unmarshal(body, &event); err != nil {
		monitor.TxnLogger(r.Context(), s.log).Warn("tebex webhook json rejected", zap.Error(err))
		sendJSON(w, http.StatusBadRequest, errorBody{Error: "bad json"})
		return
	}
	if event.ID == "" || event.Type == "" {
		sendJSON(w, http.StatusBadRequest, errorBody{Error: "webhook id and type are required"})
		return
	}

	if event.Type == "validation.webhook" {
		s.handleValidation(ctx, w, event)
		return
	}
	if work, ok := billingWorkFor(event); ok {
		s.processBillingEvent(ctx, w, work)
		return
	}
	if strings.HasPrefix(event.Type, trialEventPrefix) {
		s.trialLifecycle(ctx, w, event)
		return
	}
	s.auditIgnored(ctx, w, eventAudit{event: event})
}

func billingWorkFor(event tebexEvent) (billingWork, bool) {
	if spec, ok := billingEventActions[event.Type]; ok {
		return billingWork{event: event, action: spec.action, notify: spec.notify}, true
	}
	if declinedRenewal(event) {
		return billingWork{event: event, action: billingrpc.ActionPaymentFailed}, true
	}
	return billingWork{}, false
}

func (s *Server) verifiedBody(w http.ResponseWriter, r *http.Request) ([]byte, bool) {

	log := monitor.TxnLogger(r.Context(), s.log)

	if s.cfg.WebhookSecret == "" {
		log.Warn("tebex webhook secret not configured")
		sendJSON(w, http.StatusServiceUnavailable, errorBody{Error: "webhook not configured"})
		return nil, false
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		log.Warn("tebex webhook body rejected", zap.Error(err))
		sendJSON(w, http.StatusRequestEntityTooLarge, errorBody{Error: "body too large"})
		return nil, false
	}

	if !verifyTebexSignature(body, r.Header.Get("X-Signature"), s.cfg.WebhookSecret) {
		log.Warn("tebex webhook signature rejected", zap.String("remote", r.RemoteAddr))
		w.WriteHeader(http.StatusUnauthorized)
		return nil, false
	}
	return body, true
}

func (st settlement) settledAfterCoverage() bool {
	if st.event.Type != eventDisputeWon && st.event.Type != eventPaymentRefunded {
		return false
	}
	if st.own.oneTime() {
		return !paymentReturned(st.own.eventTypes) && st.event.Type == eventPaymentRefunded
	}
	if st.payment.ExpiresAt == nil {
		return false
	}
	occurredAt, ok := parseTebexTime(st.event.Date)
	return ok && !st.payment.ExpiresAt.After(occurredAt)
}

func (st settlement) outdatedCancellation() bool {
	agreement := st.history.agreements[st.payment.RecurringReference]
	if agreement == nil || !changesCancellation(st.event.Type) {
		return false
	}
	return agreement.ended() || agreement.cancelling() != (st.event.Type == eventCancelRequested)
}

func (s *Server) superseded(ctx context.Context, st settlement) (bool, error) {
	if st.settledAfterCoverage() || st.outdatedCancellation() {
		return true, nil
	}
	if !dependsOnEarlierEvents(st.billingWork) || st.payment.unnamedRenewal {
		return false, nil
	}
	recorded, err := s.store.EarlierEventTypes(ctx, webhookRow(eventAudit{event: st.event, payment: st.payment}))
	if err != nil {
		return false, err
	}
	return st.supersededBy(recorded), nil
}

func (st settlement) supersededBy(recorded []string) bool {
	switch {
	case st.event.Type == eventDisputeOpened:
		return wonBeforeOpening(recorded)
	case st.own.oneTime():
		return paymentReturned(st.own.eventTypes)
	case paymentReturned(append(recorded, st.event.Type)):
		return true
	}
	return st.history.agreementEndedOn(st.own)
}

func eventTime(event tebexEvent) *time.Time {
	at, ok := parseTebexTime(event.Date)
	if !ok {
		return nil
	}
	return &at
}

func wonBeforeOpening(recorded []string) bool {
	return slices.Contains(recorded, eventDisputeWon) && !slices.Contains(recorded, eventDisputeOpened)
}

func dependsOnEarlierEvents(work billingWork) bool {
	return work.action == billingrpc.ActionActivate || work.event.Type == eventDisputeWon || work.event.Type == eventDisputeOpened
}

func (s *Server) processBillingEvent(ctx context.Context, w http.ResponseWriter, work billingWork) {
	payment, err := s.recordableFromEvent(work.event)
	if err != nil {
		s.failEvent(ctx, w, eventFailure{event: work.event, payment: payment, status: http.StatusUnprocessableEntity, cause: err})
		return
	}
	s.settlePayment(ctx, w, work, payment)
}

func (s *Server) settlePayment(ctx context.Context, w http.ResponseWriter, work billingWork, payment recordablePayment) {
	event, action, notify := work.event, work.action, work.notify

	if err := s.store.LogWebhookEvent(ctx, webhookRow(eventAudit{event: event, status: repository.WebhookFailed, payment: payment, message: "not applied yet"})); err != nil {
		s.saveError(w)
		return
	}
	superseded, err := s.settle(ctx, work, payment)
	if err != nil && !endsPlanOfMissingAccount(action, err) {
		s.failEvent(ctx, w, eventFailure{event: event, payment: payment, status: http.StatusInternalServerError, cause: err})
		return
	}
	if superseded {
		s.auditIgnored(ctx, w, eventAudit{event: event, payment: payment})
		return
	}
	if !s.finishApplied(ctx, w, appliedEvent{event: event, payment: payment, action: action}) {
		return
	}
	if notify {
		s.notifyGift(ctx, event, payment)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) settle(ctx context.Context, work billingWork, payment recordablePayment) (superseded bool, err error) {
	st, err := s.settlement(ctx, work, payment)
	if err != nil {
		return false, err
	}
	superseded, err = s.superseded(ctx, st)
	if err != nil {
		return false, err
	}
	if superseded {
		return true, s.settleFromLog(ctx, work, payment)
	}
	if err := s.applyBilling(ctx, st); err != nil {
		return false, err
	}
	return false, s.settleFromLog(ctx, work, payment)
}

// Two events handled at the same moment each miss the other one, so the log is read again until nothing was added.
func (s *Server) settleFromLog(ctx context.Context, work billingWork, payment recordablePayment) error {
	for counted := 0; ; {
		st, err := s.settlement(ctx, work, payment)
		if err != nil || len(st.history.events) == counted {
			return err
		}
		if err := s.sendSettlement(ctx, st); err != nil {
			return err
		}
		counted = len(st.history.events)
	}
}

func (s *Server) sendSettlement(ctx context.Context, st settlement) error {
	paid := st.history.paidBeside(nil)
	err := s.cfg.ApplyBilling(ctx, billingrpc.ApplyRequest{
		UserID:         st.payment.UserID,
		EventID:        st.event.ID,
		Action:         billingrpc.ActionSettle,
		OccurredAt:     st.history.lastPaidAt(),
		OtherPaidUntil: paid.otherPaidUntil,
		OtherPaidKnown: paid.otherPaidKnown && st.history.endIsCertain(),
		Agreement:      st.history.agreementState(),
		CountedEvents:  st.history.events,
	})
	if bus.NotFoundReply(err) {
		return nil
	}
	return err
}

func endsPlanOfMissingAccount(action billingrpc.Action, err error) bool {
	return action != billingrpc.ActionActivate && bus.NotFoundReply(err)
}

func (s *Server) handleValidation(ctx context.Context, w http.ResponseWriter, event tebexEvent) {
	if err := s.saveEvent(ctx, eventAudit{event: event, status: repository.WebhookValidation, payment: recordablePayment{}}); err != nil {
		s.saveError(w)
		return
	}
	sendJSON(w, http.StatusOK, map[string]string{"id": event.ID})
}

func (s *Server) auditIgnored(ctx context.Context, w http.ResponseWriter, audit eventAudit) {
	audit.status = repository.WebhookIgnored
	if err := s.saveEvent(ctx, audit); err != nil {
		s.saveError(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) saveError(w http.ResponseWriter) {
	sendJSON(w, http.StatusInternalServerError, errorBody{Error: "failed to save webhook state"})
}

func (s *Server) trialLifecycle(ctx context.Context, w http.ResponseWriter, event tebexEvent) {

	action, ok := trialAction(event.Type)
	if !ok {
		s.auditIgnored(ctx, w, eventAudit{event: event})
		return
	}

	payment, ok := s.trialPayment(ctx, w, event)
	if !ok {
		return
	}
	s.settlePayment(ctx, w, billingWork{event: event, action: action}, payment)
}

func (s *Server) finishApplied(ctx context.Context, w http.ResponseWriter, applied appliedEvent) bool {
	if s.cfg.RecordBillingIncident != nil {
		occurredAt, err := time.Parse(time.RFC3339, applied.event.Date)
		if err != nil {
			s.failEvent(ctx, w, eventFailure{event: applied.event, payment: applied.payment, status: http.StatusUnprocessableEntity, cause: err})
			return false
		}
		incident := BillingIncident{EventID: applied.event.ID, EventType: applied.event.Type, Action: string(applied.action), TransactionID: applied.payment.TransactionID, UserID: applied.payment.UserID, OccurredAt: occurredAt}
		if err := s.cfg.RecordBillingIncident(ctx, incident); err != nil {
			s.failEvent(ctx, w, eventFailure{event: applied.event, payment: applied.payment, status: http.StatusInternalServerError, cause: err})
			return false
		}
	}
	if err := s.saveEvent(ctx, eventAudit{event: applied.event, status: repository.WebhookProcessed, payment: applied.payment}); err != nil {
		s.saveError(w)
		return false
	}
	return true
}

func (s *Server) trialPayment(ctx context.Context, w http.ResponseWriter, event tebexEvent) (recordablePayment, bool) {
	payment, err := s.recordableFromEvent(event)
	if err == nil {
		return payment, true
	}
	if !errors.Is(err, errNoRecordablePayment) && !errors.Is(err, errPaymentUserMissing) {
		s.failEvent(ctx, w, eventFailure{event: event, payment: payment, status: http.StatusUnprocessableEntity, cause: err})
		return recordablePayment{}, false
	}
	monitor.TxnLogger(ctx, s.log).Warn("tebex trial webhook without attributable payment",
		zap.String("webhook_id", event.ID), zap.String("webhook_type", event.Type), zap.Error(err))
	if saveErr := s.saveEvent(ctx, eventAudit{event: event, status: repository.WebhookIgnored, payment: payment, message: err.Error()}); saveErr != nil {
		s.saveError(w)
		return recordablePayment{}, false
	}
	w.WriteHeader(http.StatusNoContent)
	return recordablePayment{}, false
}

func (s *Server) logRejectedGift(ctx context.Context, event tebexEvent, payment recordablePayment) {
	if payment.giftRejection == "" {
		return
	}
	monitor.TxnLogger(ctx, s.log).Warn("discarded unverified gift attribution",
		zap.String("webhook_id", event.ID),
		zap.String("transaction_id", payment.TransactionID),
		zap.Uint64("user_id", payment.UserID),
		zap.Uint64("claimed_gifted_by", payment.claimedGifter),
		zap.String("reason", payment.giftRejection))
	if s.cfg.App != nil {
		s.cfg.App.RecordCustomMetric("Custom/Transactions/RejectedGift/"+payment.giftRejection, 1)
	}
}

func (s *Server) applyBilling(ctx context.Context, st settlement) error {
	event, payment, action := st.event, st.payment, st.action
	s.logRejectedGift(ctx, event, payment)
	if s.cfg.ApplyBilling == nil {
		return errors.New("billing entitlement handler not configured")
	}
	occurredAt, err := time.Parse(time.RFC3339, event.Date)
	if err != nil {
		return fmt.Errorf("invalid webhook date: %w", err)
	}
	expiresAt, err := requiredCoverageEnd(event, action, occurredAt, st.paidEnd())
	if err != nil {
		return err
	}
	others := st.otherPayments()
	return s.cfg.ApplyBilling(ctx, billingrpc.ApplyRequest{
		UserID:             payment.UserID,
		EventID:            event.ID,
		Action:             action,
		OccurredAt:         occurredAt,
		ExpiresAt:          expiresAt,
		ExpiryEstimated:    event.Type == eventPaymentCompleted && payment.undatedAgreement,
		RecurringReference: payment.RecurringReference,
		GifterID:           payment.GiftedByID,
		Reinstates:         event.Type == eventDisputeWon,
		AgreementContinues: action == billingrpc.ActionRevoke && event.Type != eventRecurringEnded,
		OtherPaidUntil:     others.otherPaidUntil,
		OtherPaidKnown:     others.otherPaidKnown,
		Agreement:          st.history.agreementState(),
		CountedEvents:      st.history.events,
	})
}

func requiredCoverageEnd(event tebexEvent, action billingrpc.Action, occurredAt time.Time, paidUntil *time.Time) (*time.Time, error) {
	expiresAt := coverageEnd(event, action, occurredAt, paidUntil)
	if grantsPaid(action) && expiresAt == nil {
		return nil, errors.New("missing purchase expiry for billing adjustment")
	}
	return expiresAt, nil
}

func coverageEnd(event tebexEvent, action billingrpc.Action, occurredAt time.Time, paidUntil *time.Time) *time.Time {
	switch {
	case event.Type == eventRecurringEnded, action == billingrpc.ActionPaymentFailed:
		return &occurredAt
	case action == billingrpc.ActionActivate && paidUntil == nil:
		fallback := occurredAt.AddDate(0, 1, 0)
		return &fallback
	}
	return paidUntil
}

func (s *Server) failEvent(ctx context.Context, w http.ResponseWriter, failure eventFailure) {
	log := monitor.TxnLogger(ctx, s.log)

	if err := s.saveEvent(ctx, eventAudit{event: failure.event, status: repository.WebhookFailed, payment: failure.payment, message: failure.cause.Error()}); err != nil {
		log.Error("failed to persist tebex webhook failure",
			zap.String("webhook_id", failure.event.ID),
			zap.String("webhook_type", failure.event.Type),
			zap.Error(err),
		)
		s.saveError(w)
		return
	}

	log.Warn("tebex webhook failed",
		zap.String("webhook_id", failure.event.ID),
		zap.String("webhook_type", failure.event.Type),
		zap.String("transaction_id", failure.payment.TransactionID),
		zap.Uint64("user_id", failure.payment.UserID),
		zap.Error(failure.cause),
	)
	sendJSON(w, failure.status, errorBody{Error: failure.cause.Error()})
}

func (s *Server) notifyGift(ctx context.Context, event tebexEvent, payment recordablePayment) {

	if s.cfg.NotifyGift == nil || payment.GiftedByID == 0 {
		return
	}
	if event.Type == "recurring-payment.renewed" {
		return
	}

	err := s.cfg.NotifyGift(ctx, GiftNotice{
		WebhookID:   event.ID,
		RecipientID: payment.UserID,
		GiftedByID:  payment.GiftedByID,
		GiftMessage: payment.GiftMessage,
	})
	if err != nil {
		monitor.TxnLogger(ctx, s.log).Warn("gift notification failed",
			zap.String("webhook_id", event.ID),
			zap.Uint64("recipient", payment.UserID),
			zap.Uint64("gifted_by", payment.GiftedByID),
			zap.Error(err),
		)
	}
}

func (s *Server) saveEvent(ctx context.Context, audit eventAudit) error {
	return s.store.SaveWebhookEvent(ctx, webhookRow(audit))
}

func webhookRow(audit eventAudit) repository.WebhookEvent {
	return repository.WebhookEvent{
		ID:            audit.event.ID,
		Type:          audit.event.Type,
		Status:        audit.status,
		TransactionID: audit.payment.TransactionID,
		UserID:        audit.payment.UserID,
		CoversUntil:   paidPeriodEnd(audit),
		Error:         audit.message,

		RecurringReference: audit.payment.RecurringReference,
		OccurredAt:         eventTime(audit.event),
	}
}

type errorBody struct {
	Error string `json:"error"`
}

func sendOK(w http.ResponseWriter) {
	_, _ = io.WriteString(w, "ok\n")
}

func sendJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = codec.NewEncoder(w).Encode(payload)
}
