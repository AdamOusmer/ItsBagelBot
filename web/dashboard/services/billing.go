// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"errors"
	"net/url"
	"time"

	"ItsBagelBot/internal/domain/account"
	transactionsrpc "ItsBagelBot/internal/domain/rpc/transactions"

	"ItsBagelBot/web/console/platform/rpc"
)

const checkoutTimeout = 16 * time.Second

type BillingState struct {
	Active          bool           `json:"active"`
	Status          account.Status `json:"status"`
	ExpiresAt       *string        `json:"expiresAt"`
	Source          string         `json:"source"`
	SubscriptionRef *string        `json:"subscriptionRef"`
	CancelPending   bool           `json:"cancelPending"`
	PaymentFailed   *bool          `json:"paymentFailed,omitempty"`
}

func (s *Services) BillingState(ctx context.Context, userID string) (BillingState, error) {
	reply, err := s.StateReply(ctx, userID)
	if err != nil {
		return BillingState{}, err
	}
	failed := reply.SubscriptionPaymentFailed
	return BillingState{
		Active: reply.Active, Status: normalizeStatus(reply.Status), ExpiresAt: expiryText(reply.ExpiresAt), Source: reply.Source,
		SubscriptionRef: reply.SubscriptionRef, CancelPending: reply.SubscriptionCancelPending, PaymentFailed: &failed,
	}, nil
}

func expiryText(at *time.Time) *string {
	if at == nil {
		return nil
	}
	text := at.Format(time.RFC3339Nano)
	return &text
}

type CheckoutBasket struct {
	Ident          string
	CheckoutURL    string
	RecipientLogin string
}

func (s *Services) CheckoutBasketCreate(ctx context.Context, req transactionsrpc.BasketCreateRequest) (CheckoutBasket, error) {
	reply, err := rpc.Request[transactionsrpc.BasketCreateReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Transactions + ".basket_create", Body: req, Timeout: checkoutTimeout})
	if err != nil {
		return CheckoutBasket{}, err
	}
	if reply.Ident == "" {
		return CheckoutBasket{}, errors.New("basket create returned no ident")
	}
	return CheckoutBasket{Ident: reply.Ident, CheckoutURL: httpsURL(reply.CheckoutURL), RecipientLogin: reply.RecipientLogin}, nil
}

func (s *Services) TrialDays(ctx context.Context, userID string) (int, error) {
	subject := s.Config.Subjects.Transactions + "." + transactionsrpc.VerbTrialOffer
	reply, err := rpc.Request[transactionsrpc.TrialOfferReply](ctx, s.RPC, rpc.Call{Subject: subject, Body: transactionsrpc.TrialOfferRequest{UserID: userID}, Timeout: rpc.ReadTimeout})
	return reply.TrialDays, err
}

type BillingLinks struct {
	CancelURL *string `json:"cancelUrl"`
}

func (s *Services) BillingLinks() BillingLinks {
	link := s.Config.TebexCancelURL
	if link == "" {
		return BillingLinks{}
	}
	return BillingLinks{CancelURL: &link}
}

func isHTTPSHost(parsed *url.URL) bool { return parsed.Scheme == "https" && parsed.Host != "" }

func httpsURL(value string) string {
	parsed, err := url.Parse(value)
	if err != nil || !isHTTPSHost(parsed) {
		return ""
	}
	if parsed.Path == "" {
		parsed.Path = "/"
	}
	return parsed.String()
}
