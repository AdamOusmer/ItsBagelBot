// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package giveaway

type AlertState string

const (
	AlertUnresolved AlertState = "unresolved"
	AlertResolved   AlertState = "resolved"
)

type alertCategory string

const (
	alertFulfillment           alertCategory = "fulfillment"
	alertBilling               alertCategory = "billing"
	alertBillingReconciliation alertCategory = "billing-reconciliation"
	alertEmail                 alertCategory = "email"
	alertMissingContact        alertCategory = "missing-contact"
	alertEmailAmbiguous        alertCategory = "email-ambiguous"
)

type outboxState string

const (
	outboxQueued     outboxState = "queued"
	outboxProcessing outboxState = "processing"
	outboxRetry      outboxState = "retry"
	outboxCompleted  outboxState = "completed"
)

type outboxEvent string

const (
	eventAwardFulfill      outboxEvent = "award.fulfill"
	eventEmailSelection    outboxEvent = "award.email.selection"
	eventEmailConfirmation outboxEvent = "award.email.confirmation"
)

type operationState string

const (
	operationProtecting  operationState = "protecting"
	operationUncertain   operationState = "uncertain"
	operationVerified    operationState = "verified"
	operationNeedsReview operationState = "needs_review"
)

type emailKind string

const (
	emailSelection    emailKind = "selection"
	emailConfirmation emailKind = "confirmation"
)

type errorCategory string

const (
	errorMissingContact    errorCategory = "missing-contact"
	errorAmbiguousDelivery errorCategory = "ambiguous-delivery"
	errorRateLimited       errorCategory = "rate-limited"
)
