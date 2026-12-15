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

test('replay leaves message-bearing instrumentation off', () => {
  const config = replayInit();
  const extras = [config.ajax, config.generic_events, config.jserrors, config.logging, config.user_actions, config.soft_navigations];
  assert.equal(extras.some((feature) => feature.enabled), false);
  assert.equal(config.ajax.capture_payloads, 'none');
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

test('withdrawal pauses capture and prevents stale props from restarting it', (t) => {
  let pauses = 0;
  const pauseReplay = () => { pauses += 1; };
  Object.defineProperty(globalThis, 'window', { configurable: true, value: { newrelic: { pauseReplay } } });
  t.after(() => { Reflect.deleteProperty(globalThis, 'window'); });
  withdrawReplay();
  startReplay({ accountID: '1', applicationID: '2', licenseKey: 'unused' });
  assert.deepEqual([pauses, replayWithdrawn()], [1, true]);
});
