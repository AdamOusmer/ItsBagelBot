// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package web

import (
	"bytes"
	"cmp"
	"errors"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/app/db/transactions/tebex"
	billingrpc "ItsBagelBot/internal/domain/rpc/billing"
	transactionsrpc "ItsBagelBot/internal/domain/rpc/transactions"
	"ItsBagelBot/pkg/codec"
)

const trialEventPrefix = "recurring-payment.trial"

type tebexEvent struct {
	ID      string           `json:"id"`
	Type    string           `json:"type"`
	Date    string           `json:"date"`
	Subject codec.RawMessage `json:"subject"`
}

type paymentCustom map[string]codec.RawMessage

func (c *paymentCustom) UnmarshalJSON(data []byte) error {
	raw := bytes.TrimSpace(data)
	if rest, array := bytes.CutPrefix(raw, []byte("[")); array && bytes.Equal(bytes.TrimSpace(rest), []byte("]")) {
		*c = nil
		return nil
	}
	var fields map[string]codec.RawMessage
	if err := codec.Unmarshal(raw, &fields); err != nil {
		return err
	}
	*c = fields
	return nil
}

type paymentSubject struct {
	CreatedAt                 string        `json:"created_at"`
	TransactionID             string        `json:"transaction_id"`
	RecurringPaymentReference string        `json:"recurring_payment_reference"`
	Custom                    paymentCustom `json:"custom"`
	Products                  []productLine `json:"products"`
}

type productLine struct {
	Custom    paymentCustom `json:"custom"`
	ExpiresAt string        `json:"expires_at"`
}

type recurringSubject struct {
	Reference      string          `json:"reference"`
	NextPaymentAt  string          `json:"next_payment_at"`
	InitialPayment *paymentSubject `json:"initial_payment"`
	LastPayment    *paymentSubject `json:"last_payment"`
}

type recordablePayment struct {
	TransactionID      string
	UserID             uint64
	GiftedByID         uint64
	giftRejection      string
	claimedGifter      uint64
	GiftMessage        string
	RecurringReference string
	ExpiresAt          *time.Time
}

var (
	errNoRecordablePayment = errors.New("no recordable Tebex payment for event")
	errPaymentUserMissing  = errors.New("payment user id missing")
)

const eventDisputeWon = "payment.dispute.won"

var billingEventActions = map[string]struct {
	action billingrpc.Action
	notify bool
}{
	"payment.completed":                        {billingrpc.ActionActivate, true},
	"recurring-payment.started":                {billingrpc.ActionActivate, true},
	"recurring-payment.renewed":                {billingrpc.ActionActivate, true},
	"recurring-payment.cancellation.requested": {billingrpc.ActionCancelRequested, false},
	"recurring-payment.cancellation.aborted":   {billingrpc.ActionCancelAborted, false},
	eventDisputeWon:                            {billingrpc.ActionCancelAborted, false},
	"recurring-payment.ended":                  {billingrpc.ActionRevoke, false},
	"payment.refunded":                         {billingrpc.ActionRevoke, false},
	"payment.dispute.opened":                   {billingrpc.ActionRevoke, false},
	"payment.dispute.lost":                     {billingrpc.ActionRevoke, false},
}

func declinedRenewal(event tebexEvent) bool {
	if event.Type != "payment.declined" {
		return false
	}
	var payment paymentSubject
	if err := codec.Unmarshal(event.Subject, &payment); err != nil {
		return false
	}
	var identity recordablePayment
	err := identity.readAttribution(&payment, "")
	if err != nil {
		return false
	}
	return payment.RecurringPaymentReference != "" && identity.UserID != 0
}

func grantsPaid(action billingrpc.Action) bool {
	return action == billingrpc.ActionActivate ||
		action == billingrpc.ActionCancelRequested ||
		action == billingrpc.ActionCancelAborted
}

func trialAction(eventType string) (billingrpc.Action, bool) {
	switch {
	case strings.Contains(eventType, "cancel"):
		return billingrpc.ActionCancelRequested, true
	case strings.Contains(eventType, "start"):
		return billingrpc.ActionActivate, true
	default:
		return "", false
	}
}

func (s *Server) recordableFromEvent(event tebexEvent) (recordablePayment, error) {
	switch {
	case strings.HasPrefix(event.Type, "payment."):
		var payment paymentSubject
		if err := codec.Unmarshal(event.Subject, &payment); err != nil {
			return recordablePayment{}, err
		}
		return s.recordableFromPayment(event.Type, &payment, nil)

	case strings.HasPrefix(event.Type, "recurring-payment."):
		return s.recordableFromRecurring(event.Type, event.Subject)

	default:
		return recordablePayment{}, errNoRecordablePayment
	}
}

func (s *Server) recordableFromRecurring(eventType string, subject codec.RawMessage) (recordablePayment, error) {
	var recurring recurringSubject
	if err := codec.Unmarshal(subject, &recurring); err != nil {
		return recordablePayment{}, err
	}
	source, alternate := recurring.paymentSources(eventType)
	if source == nil {
		return recordablePayment{}, errNoRecordablePayment
	}
	payment, err := s.recordableFromPayment(eventType, source, alternate)
	if err != nil {
		return payment, err
	}
	payment.RecurringReference = cmp.Or(recurring.Reference, payment.RecurringReference)
	payment.ExpiresAt = recurring.expiry(eventType, source)
	return payment, nil
}

func (r recurringSubject) expiry(eventType string, source *paymentSubject) *time.Time {
	if next, ok := parseTebexTime(r.NextPaymentAt); ok {
		return &next
	}
	if strings.HasPrefix(eventType, trialEventPrefix) {
		return source.trialExpiry()
	}
	if r.LastPayment != nil {
		return cmp.Or(r.LastPayment.expiry(), source.expiry())
	}
	return source.expiry()
}

func (r recurringSubject) paymentSources(eventType string) (*paymentSubject, *paymentSubject) {
	useLatest := eventType == "recurring-payment.renewed" && r.LastPayment != nil
	if r.InitialPayment == nil || useLatest {
		return r.LastPayment, r.InitialPayment
	}
	return r.InitialPayment, r.LastPayment
}

func (s *Server) recordableFromPayment(eventType string, payment, alternate *paymentSubject) (recordablePayment, error) {
	if payment.TransactionID == "" {
		return recordablePayment{}, errors.New("payment transaction_id missing")
	}
	result := recordablePayment{
		TransactionID:      payment.TransactionID,
		RecurringReference: payment.RecurringPaymentReference,
		ExpiresAt:          payment.expiry(),
	}
	for _, source := range []*paymentSubject{payment, alternate} {
		if err := result.readAttribution(source, s.cfg.WebhookSecret); err != nil {
			return recordablePayment{TransactionID: payment.TransactionID}, err
		}
	}
	if result.UserID == 0 {
		return recordablePayment{TransactionID: payment.TransactionID}, errPaymentUserMissing
	}
	if result.giftRejection != "" || eventType == "recurring-payment.renewed" {
		result.GiftedByID, result.GiftMessage = 0, ""
	}
	return result, nil
}

func (p *paymentSubject) expiry() *time.Time {
	if expiry := latestProductExpiry(p.Products); expiry != nil {
		return expiry
	}
	created, ok := parseTebexTime(p.CreatedAt)
	if !ok {
		return nil
	}
	expires := created.AddDate(0, 1, 0)
	return &expires
}

func (p *paymentSubject) trialExpiry() *time.Time {
	created, ok := parseTebexTime(p.CreatedAt)
	if !ok {
		return nil
	}
	ends := created.AddDate(0, 0, transactionsrpc.TrialDays)
	return &ends
}

func latestProductExpiry(products []productLine) *time.Time {
	var latest *time.Time
	for _, product := range products {
		expiresAt, ok := parseTebexTime(product.ExpiresAt)
		if !ok {
			continue
		}
		if latest == nil || expiresAt.After(*latest) {
			e := expiresAt
			latest = &e
		}
	}
	return latest
}

func parseTebexTime(raw string) (time.Time, bool) {
	if raw == "" {
		return time.Time{}, false
	}
	parsed, err := time.Parse(time.RFC3339, raw)
	return parsed, err == nil
}

func (p *recordablePayment) readAttribution(source *paymentSubject, secret string) error {
	if source == nil {
		return nil
	}
	if err := p.readCustom(source.Custom, secret); err != nil {
		return err
	}
	for _, product := range source.Products {
		if err := p.readCustom(product.Custom, secret); err != nil {
			return err
		}
	}
	return nil
}

func (p *recordablePayment) readCustom(custom paymentCustom, secret string) error {
	for _, key := range []string{"user_id", "twitch_user_id", "broadcaster_user_id"} {
		if err := mergeTwitchID(&p.UserID, custom[key]); err != nil {
			return err
		}
	}
	if custom["gifted_by"] != nil || custom["gift_message"] != nil {
		p.readGift(custom, secret)
	}
	return nil
}

func (p *recordablePayment) readGift(custom paymentCustom, secret string) {
	if p.giftRejection != "" {
		return
	}
	spec := tebex.BasketSpec{UserID: p.UserID, GiftMessage: rawString(custom["gift_message"])}
	if err := mergeTwitchID(&spec.GiftedByID, custom["gifted_by"]); err != nil || spec.GiftedByID == 0 {
		p.giftRejection = "invalid_gifter"
		return
	}
	p.claimedGifter = spec.GiftedByID
	p.giftRejection = p.checkGift(spec, custom, secret)
	if p.giftRejection == "" {
		p.GiftedByID, p.GiftMessage = spec.GiftedByID, spec.GiftMessage
	}
}

func (p *recordablePayment) checkGift(spec tebex.BasketSpec, custom paymentCustom, secret string) string {
	signature := rawString(custom["sig"])
	switch {
	case custom["user_id"] == nil:
		return "missing_user_id"
	case signature == "":
		return "unsigned"
	case !spec.ValidGift(secret, signature):
		return "bad_sig"
	case p.GiftedByID == 0:
		return ""
	case p.GiftedByID != spec.GiftedByID || p.GiftMessage != spec.GiftMessage:
		return "conflict"
	}
	return ""
}

func mergeTwitchID(id *uint64, raw codec.RawMessage) error {
	if raw == nil {
		return nil
	}
	parsed, err := strconv.ParseUint(string(unquoteJSON(bytes.TrimSpace(raw))), 10, 64)
	if err != nil || parsed == 0 {
		return errors.New("invalid Twitch user id in payment")
	}
	if *id != 0 && *id != parsed {
		return errors.New("conflicting Twitch user ids in payment")
	}
	*id = parsed
	return nil
}

func rawString(raw codec.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var value string
	if err := codec.Unmarshal(raw, &value); err != nil {
		return ""
	}
	return value
}

func unquoteJSON(raw []byte) []byte {
	if len(raw) < 2 {
		return raw
	}
	if raw[0] == '"' && raw[len(raw)-1] == '"' {
		return raw[1 : len(raw)-1]
	}
	return raw
}
