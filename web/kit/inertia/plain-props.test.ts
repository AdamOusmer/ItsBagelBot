// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, mock, test } from 'bun:test';

mock.module('virtual:bagel-i18n', () => ({ locales: ['en', 'fr'], localeNames: {}, urls: {}, loaders: {}, sliced: true }));
mock.module(new URL('./PlainPage.svelte', import.meta.url).pathname, () => ({ default: () => ({}) }));

const { pageResolver } = await import('./plain-props');

test.each(['loaded', 'failed'])('Forward finishes after a slower Back lookup that %s', async (outcome) => {
  const page = { default: () => ({}) };
  const list = Promise.withResolvers<typeof page>();
  const visits: string[] = [];
  const editor = mock(async () => page);
  const pages = { './pages/List.svelte': () => list.promise, './pages/Editor.svelte': editor };
  const router = pageResolver(pages);
  const back = router.resolvePage('List').then(() => visits.push('loaded'), () => visits.push('failed'));
  const forward = router.resolvePage('Editor').then(() => visits.push('editor'));

  expect(editor).toHaveBeenCalledTimes(1);
  await pageResolver(pages).resolvePage('Editor');
  expect(visits).toEqual([]);
  if (outcome === 'loaded') list.resolve(page);
  else list.reject(new Error('list failed to load'));
  await Promise.all([back, forward]);
  expect(visits).toEqual([outcome, 'editor']);
});

test.each(['preloadPage', 'resolvePage'] as const)('%s reports a failed route import for document recovery', async (load) => {
  const recover = mock(() => {});
  const pages = { './pages/List.svelte': () => Promise.reject(new Error('missing page styles')) };
  const router = pageResolver(pages, recover);
  await expect(router[load]('List')).rejects.toThrow('missing page styles');
  expect(recover).toHaveBeenCalledTimes(1);
});
