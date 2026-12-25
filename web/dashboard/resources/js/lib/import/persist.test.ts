// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { beforeEach, test } from 'node:test';
import { clearSnapshot, loadSnapshot, retainedSnapshot, saveSelection, saveSnapshot } from './persist.ts';
import type { ImportSnapshot } from './session.svelte';

const STAGES = ['pick', 'review'];
const draft: ImportSnapshot = {
  source: 'moobot',
  stage: 'review',
  overwrite: true,
  previewResult: { stats: { commands: 1, timers: 0, triggers: 0, quotes: 0 } },
  commitResult: null,
  selected: { 'commands:0': true }
};

beforeEach(() => sessionStorage.clear());

test('an import draft opens only on the board that made it', () => {
  saveSnapshot('board-a', draft);
  assert.deepEqual([loadSnapshot('board-a', STAGES), retainedSnapshot('board-a')], [draft, draft]);
  assert.deepEqual([loadSnapshot('board-b', STAGES), retainedSnapshot('board-b')], [null, null]);
});

test('choosing rows or finishing on one board keeps the import draft of another', () => {
  saveSnapshot('board-a', draft);
  saveSelection('board-b', { selected: {}, overwrite: false });
  clearSnapshot('board-b');
  assert.deepEqual(loadSnapshot('board-a', STAGES), draft);
  clearSnapshot('board-a');
  assert.equal(loadSnapshot('board-a', STAGES), null);
});

test('an import draft stored without a board is dropped', () => {
  const unscoped = ['bb-welcome-import', 'bb-welcome-import-selection'];
  unscoped.forEach((key) => sessionStorage.setItem(key, JSON.stringify(draft)));
  assert.equal(loadSnapshot('board-a', STAGES), null);
  assert.deepEqual(unscoped.map((key) => sessionStorage.getItem(key)), [null, null]);
});
