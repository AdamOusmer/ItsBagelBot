// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { upsertQuote } from './quotes.ts';

const first = { number: 1, text: 'First', created_at: '2026-12-12' };
const second = { ...first, number: 2, text: 'Second' };

test('shows a quote returned by create before the next page load', () => {
  assert.deepEqual(upsertQuote([first], second), [first, second]);
});

test('replaces a quote returned by edit without adding a duplicate', () => {
  const edited = { ...second, text: 'Edited' };
  assert.deepEqual(upsertQuote([first, second], edited), [first, edited]);
});
