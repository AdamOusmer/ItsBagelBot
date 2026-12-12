// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { timerEnabledForSave } from './timer-draft.ts';

test('a timer message edit preserves the current active flag', () => {
  assert.equal(timerEnabledForSave(true, true, false), false);
  assert.equal(timerEnabledForSave(false, false, true), true);
});

test('creating a timer or explicitly changing its active flag uses the draft', () => {
  assert.equal(timerEnabledForSave(true), true);
  assert.equal(timerEnabledForSave(false, true, true), false);
  assert.equal(timerEnabledForSave(true, false, false), true);
});
