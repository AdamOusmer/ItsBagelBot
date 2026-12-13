// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export const SPOTIFY_SCREENS = ['app', 'keys', 'signin', 'done'] as const;

export type SpotifyScreen = (typeof SPOTIFY_SCREENS)[number];

export const SPOTIFY_RAIL_KEYS = Object.freeze({
  app: 'spotifySetup.railApp',
  keys: 'spotifySetup.railKeys',
  signin: 'spotifySetup.railSignIn',
  done: 'spotifySetup.railTest'
});

export type SpotifySetupData = {
  app: { present: boolean; clientId: string };
  redirectUri: string;
  handoffUrl: string;
  error: string;
  invalidClient: boolean;
  warning: string;
};

const SPOTIFY_ERROR_KEYS: Readonly<Record<string, string>> = Object.freeze({
  state: 'spotify.errors.state',
  oauth: 'spotify.errors.oauth',
  invalid_client: 'spotify.app.invalidKeys',
  declined: 'spotify.errors.declined',
  notoken: 'spotify.errors.noToken',
  noapp: 'spotify.errors.noApp',
  unconfigured: 'spotify.errors.unconfigured',
  store: 'spotify.errors.store'
});

const SPOTIFY_WARNING_KEYS: Readonly<Record<string, string>> = Object.freeze({
  owner_premium: 'spotify.errors.connectOwnerPremium',
  not_registered: 'spotify.errors.connectNotRegistered'
});

export function spotifyFeedback(error: string, warning: string, t: (key: string) => string) {
  return {
    invalidClient: error === 'invalid_client',
    error: error ? t(SPOTIFY_ERROR_KEYS[error] ?? 'spotify.errors.oauth') : '',
    warning: warning ? t(SPOTIFY_WARNING_KEYS[warning]) : ''
  };
}
