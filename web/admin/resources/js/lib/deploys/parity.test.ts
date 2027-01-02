// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { FAILURE_ACTIONS, FAILURE_CODES, RUN_STATES } from './types.ts';

const root = new URL('../../../../../../', import.meta.url);
const sources = ['internal/domain/rpc/deploy/deploy.go', 'web/admin/services/release.go']
  .map((path) => readFileSync(new URL(path, root), 'utf8'))
  .join('\n');

const declared = (type: string) =>
  [...sources.matchAll(new RegExp(`^\\s*\\w+\\s+(?:deploy\\.)?${type}\\s*=\\s*"([a-z_]+)"`, 'gm'))].map((match) => match[1]).sort();

for (const [type, values] of [
  ['RunState', RUN_STATES],
  ['FailureCode', FAILURE_CODES],
  ['Action', FAILURE_ACTIONS]
] as const) {
  test(`deploy ${type} values match Go`, () => assert.deepEqual([...values].sort(), declared(type)));
}
