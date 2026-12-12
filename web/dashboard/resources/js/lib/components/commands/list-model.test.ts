// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { test } from 'node:test';
import type { CommandView } from '@bagel/kit/types';
import { bulkOutcome, indexCommands, listCommands } from './list-model.ts';

const all = { state: 'all', perm: 'all', search: '' } as const;
const alpha: CommandView = { name: 'alpha', is_active: true, response: 'Hello', uses: '9223372036854775806' };
const beta: CommandView = {
  name: 'beta', is_active: false, aliases: ['SayHello'], response: '', builtin: true, uses: '9223372036854775807'
};
const gamma: CommandView = { ...beta, name: 'gamma', perm: 'mod' };

test('sorts adjacent large counts exactly and keeps the first busiest command across ties', () => {
  const model = indexCommands([gamma, alpha, beta]);
  assert.equal(model.fires, 27670116110564327420n);
  assert.equal(model.busiest, gamma);
  assert.deepEqual(listCommands(model.sorted('recent'), all).rows, [beta, gamma, alpha]);
});

test('search and permission scope the counts before the state and lingering filters', () => {
  const other = { ...alpha, name: 'other', response: '' };
  const sorted = indexCommands([gamma, beta, other, alpha]).sorted('name');
  const query = { search: 'HELLO', perm: 'everyone', state: 'active' } as const;
  const visible = listCommands(sorted, query);
  assert.deepEqual(visible.counts, { all: 2, active: 1, disabled: 1, builtin: 1, custom: 1 });
  assert.equal(visible.usesMax, 9223372036854775806n);

  const keep = new Set(['gamma', 'other', 'beta']);
  assert.deepEqual(listCommands(sorted, { ...query, keep }), {
    counts: visible.counts, rows: [alpha, beta], custom: [alpha], builtin: [beta], usesMax: 9223372036854775807n
  });
});

test('refreshes command lookups and recent order after a replacement', () => {
  const updated = { ...beta, is_active: true, created_at: 12 };
  const model = indexCommands([alpha, updated, gamma]);
  assert.deepEqual([model.activeCount, model.customNames, model.byName.get('beta')], [2, ['alpha'], updated]);
  const sorted = model.sorted('recent');
  assert.deepEqual(listCommands(sorted, all).rows, [updated, alpha, gamma]);
  assert.deepEqual(listCommands(sorted, { ...all, state: 'builtin', search: 'BE' }).rows, [updated]);
});

test('keeps an empty list at the minimum usage scale', () => {
  const model = indexCommands([]);
  assert.equal(model.busiest, null);
  assert.equal(listCommands(model.sorted('uses'), all).usesMax, 1n);
});

test('bulk results distinguish a deleted command, a retryable error and a concurrent replacement', () => {
  const other = { ...alpha, name: 'delta' };
  const before = [alpha, beta, gamma, other];
  const pending = indexCommands(before).byName;
  const current = new Map(pending).set('delta', { ...other, response: 'edited' });
  const outcome = bulkOutcome(before, pending, current, [
    { name: 'alpha', ok: false, missing: true },
    { name: 'beta', ok: true },
    { name: 'gamma', ok: false },
    { name: 'delta', ok: false, missing: true }
  ]);
  assert.deepEqual(outcome, { saved: ['beta'], missing: new Set(['alpha']), retry: new Map([['gamma', gamma]]) });
});

test('a failed bulk delete restores only rows that are still absent', () => {
  const { retry } = bulkOutcome([alpha, beta], new Map(), new Map([['alpha', { ...alpha }]]));
  assert.deepEqual([...retry.values()], [beta]);
});
