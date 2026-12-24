// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import {
  GOVEE_GROUP_MAX_LIGHTS,
  GOVEE_GROUP_MIN_LIGHTS,
  namespaceReplyTemplate,
  type GoveeBinding,
  type GoveeDevice,
  type GoveeGroup,
  type GoveeLight,
  type GoveeRewardBinding
} from '@bagel/kit';
import { GOVEE_MODULE } from '@bagel/kit/catalog/govee';
import { HUE_MODULE } from '@bagel/kit/catalog/hue';
import {
  rewardCoreErrors,
  rewardCoreFormFields,
  type RewardCoreDraft,
  type RewardCoreErrorField,
  type RewardCoreErrors
} from '#lib/reward-fields';
import type { LightBrand } from '../lights/lights';

export interface GoveeDraft extends RewardCoreDraft {
  allowOff: boolean;
  liveOnly: boolean;
  name: string;
  lights: GoveeLight[];
}

const MODULES = { govee: GOVEE_MODULE, hue: HUE_MODULE };

const replyOf = (brand: LightBrand) => MODULES[brand].replies.find((r) => r.key === 'reply')!;

export const defaultReply = (brand: LightBrand): string => replyOf(brand).defaultMessage;

const namespaceReply = (brand: LightBrand) => (message: string) => namespaceReplyTemplate(brand, replyOf(brand), message);

type RewardFields = Pick<GoveeDraft, 'title' | 'cost' | 'color' | 'cooldown'>;
type BindingFields = Omit<GoveeDraft, keyof RewardFields | 'name' | 'lights'>;

function rewardFields(reward: GoveeRewardBinding['reward'], fallbackTitle: () => string): RewardFields {
  return {
    title: reward?.title || fallbackTitle(),
    cost: reward?.cost ?? 500,
    color: reward?.color || '#9147ff',
    cooldown: reward?.cooldown ?? 0
  };
}

function bindingFields(brand: LightBrand, binding: GoveeRewardBinding | null): BindingFields {
  return {
    onRedeem: binding?.onRedeem ?? 'fulfill',
    replyMessage: namespaceReply(brand)(binding?.replyMessage ?? ''),
    allowOff: binding?.allowOff ?? false,
    liveOnly: !binding?.allowOffline
  };
}

export function goveeDraftFor(
  brand: LightBrand,
  device: GoveeDevice,
  binding: GoveeBinding | null,
  defaultTitle: (name: string) => string
): GoveeDraft {
  return {
    ...rewardFields(binding?.reward ?? null, () => defaultTitle(device.name)),
    ...bindingFields(brand, binding),
    name: device.name,
    lights: []
  };
}

export function goveeGroupDraftFor(brand: LightBrand, group: GoveeGroup | null, defaultTitle: () => string): GoveeDraft {
  return {
    ...rewardFields(group?.reward ?? null, defaultTitle),
    ...bindingFields(brand, group),
    name: group?.name ?? '',
    lights: group?.lights ?? []
  };
}

export type GoveeErrorField = RewardCoreErrorField;
export type GoveeErrors = RewardCoreErrors;

export const GOVEE_ERROR_KEYS: Readonly<Record<GoveeErrorField, string>> = Object.freeze({
  title: 'govee.errTitleRequired',
  cost: 'govee.errCost',
  cooldown: 'govee.errCooldown'
});

export const goveeErrors = (draft: GoveeDraft): GoveeErrors => rewardCoreErrors(draft, GOVEE_ERROR_KEYS);

export interface GoveeGroupErrors {
  name?: boolean;
  lights?: boolean;
}

export function goveeGroupErrors(draft: GoveeDraft): GoveeGroupErrors {
  const count = draft.lights.length;
  return {
    ...(draft.name.trim() ? {} : { name: true }),
    ...(count >= GOVEE_GROUP_MIN_LIGHTS && count <= GOVEE_GROUP_MAX_LIGHTS ? {} : { lights: true })
  };
}

export function goveeFormFields(brand: LightBrand, draft: GoveeDraft): Record<string, string> {
  return {
    ...rewardCoreFormFields(draft, namespaceReply(brand)),
    allow_off: draft.allowOff ? 'on' : '',
    allow_offline: draft.liveOnly ? '' : 'on'
  };
}

export function goveeGroupFormFields(brand: LightBrand, draft: GoveeDraft, rewardId: string): Record<string, string> {
  return {
    ...goveeFormFields(brand, draft),
    reward_id: rewardId,
    name: draft.name.trim(),
    lights: JSON.stringify(draft.lights)
  };
}
