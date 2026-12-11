// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export type AccountStatus = 'free' | 'paid' | 'vip';

export type BillingGrantSource = 'tebex' | 'admin' | '';

export type BillingState = {
  active: boolean;
  status: AccountStatus;
  expiresAt: string | null;
  source: BillingGrantSource;
  subscriptionRef: string | null;
  cancelPending: boolean;
  paymentFailed?: boolean;
};

export type PrizeAward = {
  id: string;
  prizeMonths: number;
  state: string;
  billingState: string;
  emailState: string;
  plannedStart?: string | null;
  plannedEnd?: string | null;
  confirmedStart?: string | null;
  confirmedEnd?: string | null;
  selectedAt?: string | null;
  failureReason?: string | null;
  retryCount: number;
};
