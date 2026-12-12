// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { dependencies } from './routes.ts';

test('giveaway round refreshes include the winner history', () => {
  assert.deepEqual(new Set(dependencies['giveaways:rounds']), new Set(['live', 'serverNow', 'history']));
});

test('giveaway settings refreshes include controls, failures and the next write revision', () => {
  assert.deepEqual(
    new Set(dependencies['giveaways:settings']),
    new Set(['enabled', 'revision', 'config', 'disabledTriggers', 'degraded'])
  );
});
