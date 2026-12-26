// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { afterAll, beforeEach, expect, mock, test } from 'bun:test';
import { dismissToast, toasts } from '@bagel/ui/svelte/toast';
import { get } from 'svelte/store';

const opened: string[] = [];
let reloads = 0;
let navigated = () => {};
mock.module('virtual:bagel-i18n', () => ({ locales: ['en'], localeNames: {}, urls: {}, loaders: {}, sliced: true }));
mock.module('@inertiajs/svelte', () => ({
  page: { props: {} },
  router: {
    flushAll: () => {},
    on: (_: string, run: () => void) => (navigated = run),
    push: ({ component }: { component: string }) => opened.push(component),
    reload: () => (reloads += 1)
  }
}));

const browser = { location: globalThis.location, document: globalThis.document, fetch: globalThis.fetch };
const sent: FormData[] = [];
let answering = Promise.resolve();
const open = (path: string) => Object.assign(globalThis, { location: new URL(path, 'http://localhost') });
open('/flows');
Object.assign(globalThis, {
  document: { querySelector: () => null, documentElement: { lang: 'en' } },
  fetch: async (_: URL, init: { body: FormData }) => {
    sent.push(init.body);
    await answering;
    return Response.json({ ok: true });
  }
});

const { actionFetch, applyAction, resetActionFormOnNavigate } = await import('../inertia/actions.svelte');
resetActionFormOnNavigate();
afterAll(() => Object.assign(globalThis, browser));

beforeEach(() => {
  open('/flows');
  navigated();
  sent.length = 0;
  opened.length = 0;
  reloads = 0;
  for (const { id } of get(toasts)) dismissToast(id);
});

test('an action posts repeated fields as a list', async () => {
  const body = new FormData();
  for (const pick of ['0', '2']) body.append('index', pick);
  await actionFetch('?/flowImportCommit', body);
  expect([...sent[0]!.entries()]).toEqual([['index[]', '0'], ['index[]', '2']]);
});

test.each([
  { status: 403, pages: ['Error'], messages: 0 },
  { status: 429, pages: [], messages: 1 },
  { status: 500, pages: [], messages: 1 },
  { status: 503, pages: [], messages: 1 }
])('a form answered with $status opens $pages.length error page(s)', async ({ status, pages, messages }) => {
  await applyAction({ type: 'error', status, error: { message: 'refused' } });
  expect(opened).toEqual(pages);
  expect(get(toasts)).toHaveLength(messages);
});

test.each([
  { name: 'reloads a page opened before its answer', next: '/modules', want: 1 },
  { name: 'leaves the page it was made on alone', next: '/flows', want: 0 }
])('a save $name', async ({ next, want }) => {
  let answer = () => {};
  answering = new Promise((resolve) => (answer = resolve));
  const saved = actionFetch('?/save', new FormData());
  open(next);
  navigated();
  answer();
  await saved;
  expect(reloads).toBe(want);
});
