// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { MessageKey } from '@bagel/kit';
import type { GoveeDevice } from '@bagel/kit';

export type LightBrand = 'govee' | 'hue';

export type LightDevices = { devices: GoveeDevice[]; error?: string; code?: 'key_rejected' | 'unreachable' };

export const LIGHT_COPY = Object.freeze({
  govee: Object.freeze({
    description: 'govee.description',
    titlePre: 'govee.titlePre',
    titleEm: 'govee.titleEm',
    masterLabel: 'govee.masterLabel',
    masterAria: 'govee.masterAria',
    masterFail: 'govee.masterFail',
    loading: 'govee.loadingLights',
    unreachable: 'govee.devicesError',
    rejected: 'govee.devicesKeyRejected',
    noDevices: 'govee.noDevices',
    noDevicesBody: 'govee.noDevicesBody',
    noLights: 'govee.noLights',
    noLightsBody: 'govee.noLightsBody',
    connection: 'govee.keyCardTitle',
    connected: 'govee.keyOnFile',
    statusUnknown: 'govee.keyStatusUnknown',
    remove: 'govee.keyRemove',
    removeTitle: 'govee.keyRemoveTitle',
    removeBody: 'govee.keyRemoveBody',
    removed: 'govee.keyRemoved',
    removeFailed: 'govee.keyRemoveFailed'
  }),
  hue: Object.freeze({
    description: 'hue.description',
    titlePre: 'hue.titlePre',
    titleEm: 'hue.titleEm',
    masterLabel: 'hue.masterLabel',
    masterAria: 'hue.masterAria',
    masterFail: 'hue.masterFail',
    loading: 'hue.loadingLights',
    unreachable: 'hue.devicesError',
    rejected: 'hue.devicesKeyRejected',
    noDevices: 'hue.noDevices',
    noDevicesBody: 'hue.noDevicesBody',
    noLights: 'hue.noLights',
    noLightsBody: 'hue.noLightsBody',
    connection: 'hue.connectionTitle',
    connected: 'hue.connected',
    statusUnknown: 'hue.statusUnknown',
    remove: 'hue.disconnect',
    removeTitle: 'hue.disconnectTitle',
    removeBody: 'hue.disconnectBody',
    removed: 'hue.disconnected',
    removeFailed: 'hue.disconnectFailed'
  })
});

const HUE_KIND_KEYS: Readonly<Record<string, string>> = Object.freeze({
  light: 'hue.typeLight',
  room: 'hue.typeRoom',
  zone: 'hue.typeZone'
});

export function lightDetail(t: (key: MessageKey) => string, sku: string): string {
  return Object.hasOwn(HUE_KIND_KEYS, sku) ? t(HUE_KIND_KEYS[sku]!) : sku;
}

const HUE_PROBLEM_KEYS: Readonly<Record<string, string>> = Object.freeze({
  state: 'hue.problemState',
  declined: 'hue.problemDeclined',
  oauth: 'hue.problemOauth',
  bridge: 'hue.problemBridge',
  store: 'hue.problemStore',
  unconfigured: 'hue.problemUnconfigured'
});

export function hueProblem(t: (key: MessageKey) => string, problem: string): string {
  return Object.hasOwn(HUE_PROBLEM_KEYS, problem) ? t(HUE_PROBLEM_KEYS[problem]!) : '';
}
