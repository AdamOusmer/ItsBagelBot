// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { afterAll, expect, mock, test } from 'bun:test';
import { setImmediate } from 'node:timers/promises';

const events = new EventTarget();
const router = {
  on(name: string, callback: EventListener) {
    events.addEventListener(name, callback);
    return () => events.removeEventListener(name, callback);
  }
};

mock.module('@inertiajs/svelte', () => ({ page: {}, router }));
const { observeVisits, trackPage } = await import('./navigation');

const url = new URL('https://example.test/settings');
const original = Object.getOwnPropertyDescriptor(globalThis, 'location');
Object.defineProperty(globalThis, 'location', { value: url, configurable: true });
afterAll(() => {
  if (original) Object.defineProperty(globalThis, 'location', original);
  else Reflect.deleteProperty(globalThis, 'location');
});

function navigate(path: string) {
  url.href = new URL(path, url).href;
  events.dispatchEvent(new Event('navigate'));
}

function emit(type: 'start' | 'finish', id: string, flags = {}) {
  const visit = { id, url: new URL('/' + id, 'https://example.test'), ...flags };
  events.dispatchEvent(new CustomEvent(type, { detail: { visit } }));
}

const changes: (string | null)[] = [];
observeVisits((url) => changes.push(url?.pathname ?? null));

test('a late save waits for the active page visit through reloads and superseded visits', async () => {
  changes.length = 0;
  const active = trackPage();
  emit('start', 'voice');
  for (const flags of [{ async: true }, { async: true, prefetch: true }]) {
    emit('start', 'refresh', flags);
    emit('finish', 'refresh', flags);
  }
  const saved = mock(() => {});
  const reply = active().then(saved);
  await Promise.resolve();
  expect(changes).toEqual(['/voice']);
  expect(saved).not.toHaveBeenCalled();

  emit('finish', 'voice');
  emit('start', 'commands');
  await setImmediate();
  expect(changes).toEqual(['/voice', null, '/commands']);
  expect(saved).not.toHaveBeenCalled();

  navigate('/commands');
  emit('finish', 'commands');
  await reply;
  expect(changes.at(-1)).toBeNull();
  expect(saved).toHaveBeenCalledWith(false);
});

test.each([
  { target: '/overlays/custom?id=7', current: true, samePath: true },
  { target: '#settings', current: true, samePath: true },
  { target: '?id=8', current: false, samePath: true },
  { target: '/voice', current: false, samePath: false }
])('an overlay response after visiting $target is current: $current', async ({ target, current, samePath }) => {
  navigate('/overlays/custom?id=7');
  const active = trackPage();
  navigate(target);
  expect([await active(), await active('path')]).toEqual([current, samePath]);
  navigate('/overlays/custom?id=7');
  expect([await active(), await active('path')]).toEqual([current, samePath]);
});

test.each([
  { event: 'clientVisit', replace: () => {
    url.search = '?id=8';
    events.dispatchEvent(new Event('clientVisit'));
  } },
  { event: 'finish', replace: () => {
    emit('start', 'custom');
    url.search = '?id=8';
    emit('finish', 'custom');
  } }
])('leaving through a replacement invalidates pending saves on $event', async ({ replace }) => {
  navigate('/overlays/custom?id=7');
  const active = trackPage();
  replace();
  navigate('/overlays/custom?id=7');
  expect(await active()).toBe(false);
});

test('query order and equivalent encodings keep the current page', async () => {
  navigate('/commands?name=a%20b&sort=asc');
  const active = trackPage();
  navigate('/commands?sort=asc&name=a+b');
  expect(await active()).toBe(true);
});

test('Back changes the browser location before the previous editor mounts', async () => {
  navigate('/settings');
  const active = trackPage();
  url.pathname = '/commands';
  expect(await active()).toBe(false);
});
