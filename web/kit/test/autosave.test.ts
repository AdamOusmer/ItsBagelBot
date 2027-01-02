// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { afterAll, beforeEach, expect, mock, test } from 'bun:test';
import { actionPayload } from '../lib/action-result';
import { DISABLED_TRIGGERS_KEY } from '../lib/catalog/module-triggers';

const posted: string[] = [];
const reply = { type: 'success', status: 200, data: { ok: true } };
mock.module('@bagel/kit', () => ({ actionPayload, DISABLED_TRIGGERS_KEY }));
mock.module('@bagel/kit/inertia', () => ({
  actionFetch: async (action: string) => {
    posted.push(new URL(action, location.href).pathname);
    return reply;
  }
}));

const realLocation = globalThis.location;
const open = (path: string) => Object.assign(globalThis, { location: new URL(path, 'http://localhost') });
open('/voice');

const { Autosave } = await import('../../dashboard/resources/js/lib/autosave.svelte');
afterAll(() => Object.assign(globalThis, { location: realLocation }));

const voicePage = () =>
  new Autosave({ revision: 7, onConflict: async () => {}, text: { failed: () => '', conflict: () => '' } });

beforeEach(() => {
  posted.length = 0;
  open('/voice');
});

test('a delayed save goes to the page it was made on', async () => {
  const autosave = voicePage();
  const settled = new Promise((resolve) => autosave.schedule('voice', { voice: 'amy' }, 5, resolve));
  open('/modules/alerts');
  expect(await settled).toBe('saved');
  expect(posted).toEqual(['/voice']);
});

test('a newer revision is taken over only when nothing is being saved', async () => {
  const autosave = voicePage();
  const loaded: number[] = [];
  const saving = autosave.save('speed', { speed: '1' });
  autosave.adopt(9, () => loaded.push(9));
  await saving;
  autosave.adopt(1, () => loaded.push(1));
  autosave.adopt(10, () => loaded.push(10));
  expect(loaded).toEqual([10]);
  expect(autosave.revision).toBe(10);
});

test('queued saves go to the page they were made on', async () => {
  const autosave = voicePage();
  const saves = [autosave.save('speed', { speed: '1' }), autosave.save('volume', { volume: '50' })];
  open('/modules/alerts');
  expect(await Promise.all(saves)).toEqual(['saved', 'saved']);
  expect(posted).toEqual(['/voice', '/voice']);
});
