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

const BLOCK_SELECTOR = [
  '.nr-block',
  '.bolota',
  'script',
  'meta',
  'input',
  'textarea',
  'select',
  '[contenteditable]',
  '[value]',
  '[placeholder]',
  '[alt]',
  '[title]',
  '[aria-label]',
  '[aria-valuetext]',
  '[src]',
  '[srcset]',
  '[style*="url("]',
  'a[href]',
  '[formaction]',
  '[action*="?"]',
  '[name*="token"]',
  '[name*="secret"]',
  '[name*="api_key"]',
  '[name*="apikey"]'
].join(',');

export function replayInit() {
  return {
    privacy: { cookies_enabled: true },
    session_replay: {
      enabled: true,
      mask_all_inputs: true,
      mask_text_selector: '*',
      mask_input_options: { password: true },
      block_selector: BLOCK_SELECTOR,
      collect_fonts: false,
      inline_images: false
    },
    session_trace: { enabled: true },
    ajax: { enabled: false, capture_payloads: 'none' },
    browser_consent_mode: { enabled: true },
    feature_flags: ['no_spv'],
    generic_events: { enabled: true },
    jserrors: { enabled: true },
    user_actions: { enabled: true, elementAttributes: ['id', 'className', 'tagName', 'type'] },
    soft_navigations: { enabled: false },
    distributed_tracing: { enabled: false },
    logging: { enabled: false },
    page_action: { enabled: false },
    obfuscate: [
      { regex: /\?[^\s"'<>\\]*/g, replacement: '?redacted' },
      { regex: /(\/[^\s"'<>\\/?#]*)#[^\s"'<>\\]*/g, replacement: '$1#redacted' },
      { regex: /(\/(?:automations|flows|u)\/)[^\s"'<>\\/?#]+/gi, replacement: '$1redacted' }
    ]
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

const REPLAY_CHANNEL = 'dashboard-replay-consent';
let listener: BroadcastChannel | undefined;
let started = false;
let withdrawn = false;

type Agent = { consent?: (accepted: boolean) => void; pauseReplay?: () => void };
const agent = () => (window as Window & { newrelic?: Agent }).newrelic;

function stopCapture(): void {
  withdrawn = true;
  listener?.close();
  listener = undefined;
  agent()?.consent?.(false);
  agent()?.pauseReplay?.();
}

export function withdrawReplay(): void {
  stopCapture();
  if (typeof BroadcastChannel === 'undefined') return;
  const channel = new BroadcastChannel(REPLAY_CHANNEL);
  channel.postMessage('withdrawn');
  channel.close();
}

export const replayWithdrawn = (): boolean => withdrawn;

export function startReplay(config: ReplayConfig): void {
  if (started || withdrawn) return;
  started = true;
  if (typeof BroadcastChannel !== 'undefined') {
    listener = new BroadcastChannel(REPLAY_CHANNEL);
    listener.onmessage = ({ data }) => {
      if (data === 'withdrawn') stopCapture();
    };
  }
  Object.assign(window, { NREUM: replayGlobals(config) });
  const script = document.createElement('script');
  script.src = LOADER_SRC;
  script.integrity = LOADER_INTEGRITY;
  script.crossOrigin = 'anonymous';
  script.referrerPolicy = 'no-referrer';
  script.async = true;
  script.onload = () => {
    if (withdrawn) stopCapture();
    else agent()?.consent?.(true);
  };
  document.head.append(script);
}
