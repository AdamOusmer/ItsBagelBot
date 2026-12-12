// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import test from 'node:test';
import { rebaseSongqueueDraft } from './songqueue-drafts.ts';

test('Song Requests refresh only replaces fields without local edits', () => {
  type Limits = Record<'everyone' | 'sub' | 'maxDepth', string | number | undefined>;
  const baseline: Limits = { everyone: 2, sub: 3, maxDepth: undefined };
  const draft: Limits = { everyone: '2', sub: 4, maxDepth: '' };
  const saved: Limits = { everyone: 5, sub: 6, maxDepth: 20 };
  assert.deepEqual(rebaseSongqueueDraft(draft, baseline, saved), { everyone: 5, sub: 4, maxDepth: 20 });
});

test('Song Requests acknowledgement preserves edits made during the save', () => {
  const submitted = { title: 'My reward', cost: 100 };
  const current = { title: 'My reward', cost: 200 };
  const saved = { title: 'My Reward', cost: 100 };
  assert.deepEqual(rebaseSongqueueDraft(current, submitted, saved), { title: 'My Reward', cost: 200 });
});
