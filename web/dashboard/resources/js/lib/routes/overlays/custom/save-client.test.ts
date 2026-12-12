// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import test from 'node:test';
import type { OverlayDocument } from '@bagel/kit/overlay-document';
import { postSave } from './save-client.ts';

const draft: OverlayDocument = {
  version: 2, kind: 'custom', id: 'draft', name: 'Draft', rev: 0,
  width: 1920, height: 1080, template: '', config: null, songs: null, widgets: [], assets: {}
};

test('a connection failure leaves the draft save retryable', async () => {
  const result = await postSave(0, draft, () => Promise.reject(new TypeError('Failed to fetch')));
  assert.deepEqual(result, { ok: false, error: '', current: undefined });
});

test('a save needs a valid overlay ID and revision before leaving the draft URL', async () => {
  const cases = [
    { data: {}, ok: false },
    { data: { id: 0, revision: 1 }, ok: false },
    { data: { id: 7, revision: 0 }, ok: false },
    { data: { id: 7, revision: 1 }, ok: true }
  ];
  for (const { data, ok } of cases) {
    const result = await postSave(0, draft, async () => ({ type: 'success', status: 200, location: '/overlays/custom', data }));
    assert.equal(result.ok, ok);
  }
});
