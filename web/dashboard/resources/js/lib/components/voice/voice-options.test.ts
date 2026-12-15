// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { CLOUD_VOICES } from '@bagel/kit/voice-plan';
import { voiceOptions, wheelPosition, wheelVoices } from './voice-options.ts';

test('the wheel and picker expose the same complete voice catalog in the same order', () => {
  const options = voiceOptions((key) => key);
  assert.deepEqual(options.map(({ value }) => value), wheelVoices);
  assert.deepEqual([...wheelVoices].sort(), [...CLOUD_VOICES].sort());
});

test('the wheel wraps both ends to the middle copy without losing partial scroll offsets', () => {
  const span = wheelVoices.length;
  for (const [index, expected] of [
    [span - 1, 2 * span - 1],
    [span - 0.25, span - 0.25],
    [2 * span, span],
    [2 * span + 0.25, span + 0.25]
  ]) {
    assert.equal(wheelPosition(index), expected);
  }
});
