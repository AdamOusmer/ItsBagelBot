// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { changedFields, rebaseFields } from './changed-fields.ts';

type Draft = { name: string; rate: number | string | null; on: boolean };

const saved: Draft = { name: 'bagels', rate: 10, on: true };

const edits: [string, Draft, Partial<Draft>][] = [
  ['an untouched form changes nothing', { ...saved }, {}],
  ['a number typed back as text is the same value', { ...saved, rate: '10' }, {}],
  ['a cleared field is a change', { ...saved, rate: null }, { rate: null }],
  ['only the edited fields are kept', { ...saved, name: '', on: false }, { name: '', on: false }]
];

for (const [name, draft, want] of edits) {
  test(name, () => assert.deepEqual(changedFields(saved, draft), want));
}

test('an open form keeps what was typed and follows the latest for the rest', () => {
  const latest: Draft = { name: 'crumbs', rate: 20, on: true };
  assert.deepEqual(rebaseFields(saved, { ...saved, name: 'cream cheese' }, latest), { ...latest, name: 'cream cheese' });
});
