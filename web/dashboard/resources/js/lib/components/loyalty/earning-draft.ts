// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { LOYALTY_DEFAULTS, type LoyaltyConfig } from '@bagel/kit/loyalty';
import { changedFields } from '../../changed-fields.ts';

export const RATE_KEYS = ['subPoints', 'resubPoints', 'giftSubPoints', 'cheerPointsPer100', 'watchPointsPerTick'] as const;
export type RateKey = (typeof RATE_KEYS)[number];
type RateState = { on: boolean; amount: number | null; touched: boolean };

export const TIER_KEYS = ['watchTier1Percent', 'watchTier2Percent', 'watchTier3Percent'] as const;
export type TierKey = (typeof TIER_KEYS)[number];
type TierState = { multiplier: number | null; touched: boolean };

export interface EarningDraft {
  config: LoyaltyConfig;
  rates: Record<RateKey, RateState>;
  tiers: Record<TierKey, TierState>;
}

export function earningDraftFor(config: LoyaltyConfig): EarningDraft {
  const shown = (key: RateKey | TierKey) => (config[key] > 0 ? config[key] : LOYALTY_DEFAULTS[key]);
  return {
    config: { ...config },
    rates: Object.fromEntries(
      RATE_KEYS.map((key) => [key, { on: config[key] >= 0, amount: shown(key), touched: false }])
    ) as Record<RateKey, RateState>,
    tiers: Object.fromEntries(
      TIER_KEYS.map((key) => [key, { multiplier: shown(key) / 100, touched: false }])
    ) as Record<TierKey, TierState>
  };
}

function encodeRate(key: RateKey, { on, amount }: RateState): number {
  if (!on) return -1;
  return amount === LOYALTY_DEFAULTS[key] ? 0 : (amount ?? 0);
}

function encodeTier(key: TierKey, { multiplier }: TierState): number {
  const percent = Math.round((multiplier ?? 0) * 100);
  return percent === LOYALTY_DEFAULTS[key] ? 0 : percent;
}

function encode({ config, rates, tiers }: EarningDraft): LoyaltyConfig {
  return {
    ...config,
    ...Object.fromEntries(RATE_KEYS.map((key) => [key, encodeRate(key, rates[key])])),
    ...Object.fromEntries(TIER_KEYS.map((key) => [key, encodeTier(key, tiers[key])]))
  };
}

export function earningEdits(stored: LoyaltyConfig, draft: EarningDraft): Partial<LoyaltyConfig> {
  return changedFields(encode(earningDraftFor(stored)), encode(draft));
}

export function earningBefore(stored: LoyaltyConfig, edits: Partial<LoyaltyConfig>): Partial<LoyaltyConfig> {
  return Object.fromEntries(Object.entries(stored).filter(([key]) => key in edits)) as Partial<LoyaltyConfig>;
}

export function changedElsewhere(stored: LoyaltyConfig, edits: Partial<LoyaltyConfig>, latest: LoyaltyConfig): boolean {
  const others = changedFields(stored, latest);
  return (Object.keys(edits) as (keyof LoyaltyConfig)[]).some((key) => key in others && latest[key] !== edits[key]);
}

export function rebaseEarning(stored: LoyaltyConfig, draft: EarningDraft, latest: LoyaltyConfig): EarningDraft {
  const edits = earningEdits(stored, draft);
  const next = earningDraftFor(latest);
  const typed = <T extends object>(fields: T) =>
    Object.fromEntries(Object.entries(fields).filter(([key]) => key in edits)) as Partial<T>;
  return {
    config: { ...next.config, ...edits },
    rates: { ...next.rates, ...typed(draft.rates) },
    tiers: { ...next.tiers, ...typed(draft.tiers) }
  };
}
