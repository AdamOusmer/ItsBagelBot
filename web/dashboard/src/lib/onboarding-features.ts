// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export const SETUP_FEATURES = ['songqueue', 'mcsr', 'valorant'] as const;

export type SetupFeature = (typeof SETUP_FEATURES)[number];

export type LinkFeature = Exclude<SetupFeature, 'songqueue'>;

export const LINK_FIELDS: Record<LinkFeature, readonly string[]> = {
  mcsr: ['account'],
  valorant: ['account', 'platform']
};

export const isSetupFeature = (value: unknown): value is SetupFeature => SETUP_FEATURES.includes(value as SetupFeature);

export const isLinkFeature = (value: unknown): value is LinkFeature => Object.hasOwn(LINK_FIELDS, String(value));
