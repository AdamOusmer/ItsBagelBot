// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { GiveawayEligibility, GiveawaySummary } from '@bagel/kit/giveaway';

type GiveawayStatus = 'draft' | 'frozen' | 'drawn' | 'cancelled' | 'complete';
type AwardState = 'selected' | 'preparing' | 'needs_review' | 'scheduled' | 'active' | 'completed' | 'voided';
type BillingState = 'not_required' | 'pending' | 'protected' | 'uncertain' | 'incident' | 'reconciled';
type EmailState = 'queued' | 'accepted' | 'missing_contact' | 'failed' | 'uncertain' | 'needs_review';

type GiveawayCapabilities = {
  newAwardsEnabled: boolean;
  schedulingEnabled: boolean;
  providerMutationsEnabled: boolean;
  intervalRuleVerified: boolean;
  reason?: string;
};

export type GiveawayWire = {
  id: string; title: string; reason: string; status: GiveawayStatus; winnerCount: number; prizeMonths: number;
  summary?: GiveawaySummary; eligible?: GiveawayEligibility; createdAt: string; drawnAt?: string | null;
  pendingAwards?: number; version: number; capabilities?: GiveawayCapabilities;
};

export type GiveawayWinnerWire = {
  id: string; userId: string; login: string; displayName?: string; selectedAt: string; prizeMonths: number;
  awardState: AwardState; billingState: BillingState; startAt?: string | null; endAt?: string | null;
  paidThroughAt?: string | null; nextChargeAt?: string | null; providerVerifiedAt?: string | null;
  emailState: EmailState; emailWarning?: string | null; failureReason?: string | null; retryCount: number;
};

export type GiveawayAlertWire = {
  id: string; awardId: string; reason: string; pendingSince: string; upcomingChargeAt?: string | null; urgent?: boolean;
};

export type GiveawayExcludedWire = { userId: string; login: string; reason: string; included: boolean; includable: boolean };

export type GiveawayDetailWire = GiveawayWire & {
  winners: GiveawayWinnerWire[]; excluded?: GiveawayExcludedWire[]; eligible?: GiveawayEligibility; poolDigest?: string | null;
  eligibleCount?: number; selectionMethod?: 'random_draw'; algorithmVersion?: string | null; alerts?: GiveawayAlertWire[];
};

export type GiveawayPreviewWire = {
  eligible: GiveawayEligibility; exclusions: Record<string, number>; summary: GiveawaySummary;
  durationProtectionWarnings?: string[]; frozen?: boolean; poolDigest?: string; capabilities?: GiveawayCapabilities;
  excluded: GiveawayExcludedWire[]; included: number;
};
