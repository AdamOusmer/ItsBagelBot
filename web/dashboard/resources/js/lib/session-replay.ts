// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export interface ReplayConfig {
  accountID: string;
  applicationID: string;
  licenseKey: string;
}

const BEACON = 'bam.nr-data.net';

export const LOADER_SRC = 'https://js-agent.newrelic.com/nr-loader-full-1.325.1.min.js';
export const LOADER_INTEGRITY = 'sha384-llGFqduDSwEpoydG1GFJRdASdXNzF8POS+RVTXb5BQonPh8twnB0DJ2uVRSh/JMu';

const SECRET_SELECTOR = [
  'input[type="password"]',
  '[name="client_id"]',
  '[name="client_secret"]',
  '[name*="token"]',
  '[name*="secret"]',
  '[name*="api_key"]',
  '[name*="apikey"]',
  '[autocomplete="new-password"]',
  '[autocomplete="current-password"]',
  '.nr-block'
].join(',');

const IDENTITY_TEXT = [
  '.nr-mask',
  '.bb-profile__head b',
  '.bb-profile-topbar__op-id b',
  '.bb-profile-rail__who b',
  '.bb-topbar-ctx__text',
  '.bb-topbar__clock'
].join(',');

const MASK_SELECTOR = `${SECRET_SELECTOR},${IDENTITY_TEXT}`;
const BLOCK_SELECTOR = `${SECRET_SELECTOR},.bolota`;

export function replayInit() {
  return {
    privacy: { cookies_enabled: true },
    session_replay: {
      enabled: true,
      mask_all_inputs: false,
      mask_text_selector: MASK_SELECTOR,
      mask_input_options: { password: true },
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
