// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package transactionsrpc

import "ItsBagelBot/internal/domain/rpc"

const (
	VerbTrialOffer = "trial_offer"

	// Must match the trial length set on the Tebex trial package, or customers are promised the wrong charge date.
	TrialDays = 14
)

type TrialOfferRequest struct {
	UserID string `json:"user_id"`
}

type TrialOfferReply struct {
	TrialDays int `json:"trial_days"`
	rpc.Refusal
}

type BasketCreateRequest struct {
	UserID            string `json:"user_id"`
	RecipientUsername string `json:"recipient_username,omitempty"`
	IPAddress         string `json:"ip_address,omitempty"`
	PackageType       string `json:"package_type,omitempty"`
	GiftMessage       string `json:"gift_message,omitempty"`
}

type BasketCreateReply struct {
	Ident          string `json:"ident,omitempty"`
	CheckoutURL    string `json:"checkout_url,omitempty"`
	RecipientLogin string `json:"recipient_login,omitempty"`
	rpc.Refusal
}
