// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { MAX_REWARD_COOLDOWN, MAX_REWARD_COST, MAX_REWARD_TITLE } from '@bagel/kit/automations/limits';

export const REWARD_COST_MIN = 1;

const HEX_COLOR = /^#[0-9a-fA-F]{6}$/;

export const isHexColor = (value: string) => HEX_COLOR.test(value);

export const isValidRewardTitle = (title: string) => title.length > 0 && title.length <= MAX_REWARD_TITLE;

export const isValidRewardCost = (cost: number) =>
  Number.isFinite(cost) && cost >= REWARD_COST_MIN && cost <= MAX_REWARD_COST;

export const wholeBetween = (n: unknown, min: number, max = Number.MAX_SAFE_INTEGER) =>
  Number.isInteger(n) && (n as number) >= min && (n as number) <= max;

export interface RewardCoreDraft {
  title: string;
  cost: number;
  color: string;
  cooldown: number;
  onRedeem: string;
  replyMessage: string;
}

export type RewardCoreErrorField = 'title' | 'cost' | 'cooldown';
export type RewardCoreErrors = Partial<Record<RewardCoreErrorField, string>>;

export function rewardCoreErrors(
  draft: Pick<RewardCoreDraft, RewardCoreErrorField>,
  keys: Readonly<Record<RewardCoreErrorField, string>>
): RewardCoreErrors {
  const errors: RewardCoreErrors = {};
  if (!draft.title.trim()) errors.title = keys.title;
  if (!wholeBetween(draft.cost, REWARD_COST_MIN, MAX_REWARD_COST)) errors.cost = keys.cost;
  if (!wholeBetween(draft.cooldown, 0, MAX_REWARD_COOLDOWN)) errors.cooldown = keys.cooldown;
  return errors;
}

export function rewardCoreFormFields(
  draft: RewardCoreDraft,
  namespaceReply: (message: string) => string
): Record<string, string> {
  return {
    title: draft.title,
    cost: String(draft.cost),
    color: draft.color,
    cooldown: String(draft.cooldown),
    onRedeem: draft.onRedeem,
    replyMessage: namespaceReply(draft.replyMessage)
  };
}
