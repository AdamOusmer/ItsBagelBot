// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export const SPOTIFY_ERROR_KEYS: Record<string, string> = {
  state: 'spotify.errors.state',
  oauth: 'spotify.errors.oauth',
  declined: 'spotify.errors.declined',
  notoken: 'spotify.errors.noToken',
  noapp: 'spotify.errors.noApp',
  unconfigured: 'spotify.errors.unconfigured',
  store: 'spotify.errors.store'
};

export const SPOTIFY_WARNING_KEYS: Record<string, string> = {
  owner_premium: 'spotify.errors.connectOwnerPremium',
  not_registered: 'spotify.errors.connectNotRegistered'
};
