// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { replayInit, replayWithdrawn, startReplay, withdrawReplay } from './session-replay.ts';

test('replay masks text and form fields and blocks sensitive element attributes', () => {
  const replay = replayInit().session_replay;
  assert.deepEqual([replay.mask_text_selector, replay.mask_all_inputs], ['*', true]);
  const blocked = new Set(replay.block_selector.split(','));
  const privateNodes = ['script', 'input', 'textarea', 'select', '[contenteditable]', '[value]', '[src]', 'a[href]', '[aria-label]'];
  assert.deepEqual(privateNodes.filter((selector) => !blocked.has(selector)), []);
});

test('replay reports errors and click friction and leaves requests, logs and custom events off', () => {
  const config = replayInit();
  const friction = [config.jserrors, config.generic_events, config.user_actions];
  assert.equal(friction.every((feature) => feature.enabled), true);
  const extras = [config.ajax, config.logging, config.page_action, config.soft_navigations];
  assert.equal(extras.some((feature) => feature.enabled), false);
  assert.equal(config.ajax.capture_payloads, 'none');
});

test('click reports name the element by its markup and never by its content', () => {
  assert.deepEqual(replayInit().user_actions.elementAttributes, ['id', 'className', 'tagName', 'type']);
});

test('replay redacts URL parameters, editor identifiers and unsubscribe tokens', () => {
  const cases = [
    ['https://example.test/auth/callback?code=private&state=private', 'https://example.test/auth/callback?redacted'],
    ['/settings?custom=private#private', '/settings?redacted'],
    ['/commands#private', '/commands#redacted'],
    ['/flows/private?source=private', '/flows/redacted?redacted'],
    ['/automations/private', '/automations/redacted'],
    ['/u/private', '/u/redacted']
  ] as const;
  for (const [input, expected] of cases) {
    const result = replayInit().obfuscate.reduce<string>((url, rule) => url.replace(rule.regex, rule.replacement), input);
    assert.equal(result, expected);
  }
});

test('withdrawal stops every report and prevents stale props from restarting capture', (t) => {
  const calls: string[] = [];
  const newrelic = {
    consent: (accepted: boolean) => { calls.push(`consent ${accepted}`); },
    pauseReplay: () => { calls.push('pause'); }
  };
  Object.defineProperty(globalThis, 'window', { configurable: true, value: { newrelic } });
  t.after(() => { Reflect.deleteProperty(globalThis, 'window'); });
  assert.equal(replayInit().browser_consent_mode.enabled, true);
  withdrawReplay();
  startReplay({ accountID: '1', applicationID: '2', licenseKey: 'unused' });
  assert.deepEqual([calls, replayWithdrawn()], [['consent false', 'pause'], true]);
});
