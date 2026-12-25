// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { afterAll, expect, mock, test } from 'bun:test';

mock.module('@inertiajs/svelte', () => ({ page: { props: {} }, router: { flushAll: () => {} } }));

const browser = { location: globalThis.location, document: globalThis.document, fetch: globalThis.fetch };
const sent: FormData[] = [];
Object.assign(globalThis, {
  location: new URL('http://localhost/flows'),
  document: { querySelector: () => null },
  fetch: async (_: URL, init: { body: FormData }) => {
    sent.push(init.body);
    return Response.json({ ok: true });
  }
});

const { actionFetch } = await import('../inertia/actions.svelte');
afterAll(() => Object.assign(globalThis, browser));

test('an action posts repeated fields as a list', async () => {
  const body = new FormData();
  for (const pick of ['0', '2']) body.append('index', pick);
  await actionFetch('?/flowImportCommit', body);
  expect([...sent[0]!.entries()]).toEqual([['index[]', '0'], ['index[]', '2']]);
});
