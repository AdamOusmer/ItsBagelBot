// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export interface ReplayConfig {
  accountID: string;
  applicationID: string;
  licenseKey: string;
  consentRequired: boolean;
}

export type ReplayConsent = 'granted' | 'denied';

const REPLAY_ROUTES: ReadonlySet<string> = new Set(['/welcome', '/welcome/import', '/(app)/songqueue']);
const CONSENT_KEY = 'bagel:replay-consent';
const BEACON = 'bam.nr-data.net';

export const LOADER_SRC = 'https://js-agent.newrelic.com/nr-loader-full-1.325.1.min.js';
export const LOADER_INTEGRITY = 'sha384-llGFqduDSwEpoydG1GFJRdASdXNzF8POS+RVTXb5BQonPh8twnB0DJ2uVRSh/JMu';

export const BLOCK_SELECTOR = [
  'input[type="password"]',
  'input[type="email"]',
  '[autocomplete~="email"]',
  '[name="client_id"]',
  '[name="client_secret"]',
  '[name*="token"]',
  '[name*="secret"]',
  '[name*="email"]',
  '.bb-chat'
].join(',');

export const isReplayRoute = (routeId: string | null | undefined): boolean => !!routeId && REPLAY_ROUTES.has(routeId);

export function replayInit() {
  return {
    privacy: { cookies_enabled: true },
    session_replay: {
      enabled: true,
      mask_all_inputs: true,
      block_selector: BLOCK_SELECTOR,
      collect_fonts: false,
      inline_images: false
    },
    session_trace: { enabled: true },
    ajax: { capture_payloads: 'none' },
    distributed_tracing: { enabled: false },
    logging: { enabled: false },
    page_action: { enabled: false },
    obfuscate: [{ regex: /([?&](?:code|state)=)[^&#\s"']*/g, replacement: '$1redacted' }]
  };
}

export function replayGlobals(config: ReplayConfig) {
  const { accountID, applicationID, licenseKey } = config;
  return {
    init: replayInit(),
    info: { beacon: BEACON, errorBeacon: BEACON, licenseKey, applicationID, sa: 1 },
    loader_config: { accountID, trustKey: accountID, agentID: applicationID, licenseKey, applicationID }
  };
}

export function storedConsent(): ReplayConsent | null {
  try {
    const value = localStorage.getItem(CONSENT_KEY);
    return value === 'granted' || value === 'denied' ? value : null;
  } catch {
    return null;
  }
}

export function storeConsent(value: ReplayConsent): void {
  try {
    localStorage.setItem(CONSENT_KEY, value);
  } catch {
  }
}

let started = false;

export const replayStarted = (): boolean => started;

export function startReplay(config: ReplayConfig): void {
  if (started) return;
  started = true;
  Object.assign(window, { NREUM: replayGlobals(config) });
  const script = document.createElement('script');
  script.src = LOADER_SRC;
  script.integrity = LOADER_INTEGRITY;
  script.crossOrigin = 'anonymous';
  script.async = true;
  document.head.append(script);
}
