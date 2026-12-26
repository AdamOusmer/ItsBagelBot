// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package billingrpc

import "ItsBagelBot/internal/domain/rpc"

import "time"

type Action string

const (
	ActionActivate        Action = "activate"
	ActionCancelRequested Action = "cancel_requested"
	ActionCancelAborted   Action = "cancel_aborted"
	ActionRevoke          Action = "revoke"
	ActionPaymentFailed   Action = "payment_failed"
)

type ApplyRequest struct {
	UserID             uint64     `json:"user_id"`
	EventID            string     `json:"event_id"`
	Action             Action     `json:"action"`
	OccurredAt         time.Time  `json:"occurred_at"`
	ExpiresAt          *time.Time `json:"expires_at,omitempty"`
	ExpiryEstimated    bool       `json:"expiry_estimated,omitempty"`
	RecurringReference string     `json:"recurring_reference,omitempty"`
	GifterID           uint64     `json:"gifter_id,omitempty"`
	Reinstates         bool       `json:"reinstates,omitempty"`
	AgreementContinues bool       `json:"agreement_continues,omitempty"`
	CancelPending      bool       `json:"cancel_pending,omitempty"`
	OtherPaidUntil     *time.Time `json:"other_paid_until,omitempty"`

	// Set only when every payment was read: a revoke then ends the plan at OtherPaidUntil, a purchase sets it to ExpiresAt.
	OtherPaidKnown bool     `json:"other_paid_known,omitempty"`
	CountedEvents  []string `json:"counted_events,omitempty"`
}

type ApplyReply struct {
	Applied bool `json:"applied"`
	rpc.Refusal
}
