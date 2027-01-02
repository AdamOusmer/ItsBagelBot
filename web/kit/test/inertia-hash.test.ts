// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { afterAll, beforeEach, expect, mock, test } from 'bun:test';

const inertia = { url: '/analytics#revenue', component: 'Admin/Analytics', props: {}, version: null };
const visits: Record<string, () => void> = {};
mock.module('virtual:bagel-i18n', () => ({ locales: ['en'], localeNames: {}, urls: {}, loaders: {}, sliced: true }));
mock.module('@inertiajs/svelte', () => ({
  page: inertia,
  router: { on: (name: string, run: () => void) => (visits[name] = run) }
}));

const browser = { location: globalThis.location, addEventListener: globalThis.addEventListener, setInterval: globalThis.setInterval };
let onHashChange = () => {};
const place = new URL('http://localhost/analytics#revenue');
Object.assign(globalThis, {
  location: place,
  addEventListener: (_: string, run: () => void) => (onHashChange = run),
  setInterval: () => 0
});

const { page, setShallow, startPageSync } = await import('../inertia/state.svelte');
startPageSync();
afterAll(() => Object.assign(globalThis, browser));

function moveTo(hash: string) {
  place.hash = hash;
  onHashChange();
}

beforeEach(() => {
  inertia.url = '/analytics#revenue';
  place.href = 'http://localhost/analytics#revenue';
  visits.navigate();
});

test('a page opened on one section follows a change to another', () => {
  moveTo('#community');
  expect(page.url.hash).toBe('#community');
  moveTo('');
  expect(page.url.hash).toBe('');
});

test('a later visit is not given the section of the page before it', () => {
  moveTo('#community');
  inertia.url = '/settings#devices';
  place.href = 'http://localhost/settings#devices';
  expect(page.url.hash).toBe('#devices');
});

test('an address set without a visit wins over the last section change', () => {
  moveTo('#community');
  setShallow('/analytics#growth', {});
  expect(page.url.hash).toBe('#growth');
});
