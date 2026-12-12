// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { afterAll, expect, mock, test } from 'bun:test';
import { setImmediate } from 'node:timers/promises';

const events = new EventTarget();
const router = {
  flushAll() {},
  visit: mock(() => {}),
  prefetch: mock(() => {}),
  on(name: string, callback: EventListener) {
    events.addEventListener(name, callback);
    return () => events.removeEventListener(name, callback);
  }
};

mock.module('@inertiajs/svelte', () => ({ page: { url: '/giveaways', props: {} }, router }));
const { observeVisits, trackPage } = await import('./navigation');

const url = new URL('https://example.test/settings');
function browserGlobal(key: string, value: unknown) {
  const original = Object.getOwnPropertyDescriptor(globalThis, key);
  Object.defineProperty(globalThis, key, { value, configurable: true });
  afterAll(() => {
    if (original) Object.defineProperty(globalThis, key, original);
    else Reflect.deleteProperty(globalThis, key);
  });
}
browserGlobal('location', url);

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

class Form extends EventTarget {
  method = 'post';
  enctype = '';
  isConnected = true;

  getAttribute(name: string) {
    return name === 'action' ? '?/save&name=a+b&sort=asc' : null;
  }

  cloneNode() { return this; }
}

class Link extends EventTarget {
  href = 'https://example.test/settings';
  relList = { contains: () => false };
  policy = 'off';

  getAttribute(name: string) { return name === 'data-sveltekit-preload-data' ? this.policy : null; }
  closest() { return this; }
  hasAttribute() { return false; }
  querySelector() { return null; }
}

const document = new Link();
for (const key of ['HTMLInputElement', 'HTMLButtonElement', 'HTMLElement']) browserGlobal(key, Form);
browserGlobal('Element', Link);
browserGlobal('document', document);
browserGlobal('$state', (value: unknown) => value);
const request = mock(() => Promise.resolve(Response.json({ ok: true })));
browserGlobal('fetch', request);
const { enhance, actionForm } = await import('./actions.svelte');

test.each([
  { to: '/settings', connected: false, keepQuery: true, delivered: false, applied: false },
  { to: '/settings', connected: true, keepQuery: false, delivered: true, applied: false },
  { to: '?sort=desc', connected: false, keepQuery: false, delivered: false, applied: false },
  { to: '?sort=desc', connected: false, keepQuery: true, delivered: true, applied: false },
  { to: '?name=a+b&sort=asc', connected: true, keepQuery: false, delivered: true, applied: true }
])('a reply after visiting $to with connected=$connected and keepQuery=$keepQuery', async (row) => {
  navigate('/giveaways?sort=asc&name=a%20b');
  const reply = Promise.withResolvers<Response>();
  request.mockReturnValueOnce(reply.promise);
  const form = new Form();
  actionForm.current = null;
  const received = mock(() => {});
  const binding = enhance(form as unknown as HTMLFormElement, (input) => {
    input.keepQueryChanges = row.keepQuery;
    return async ({ update }) => {
      received();
      await update({ reset: false, refreshAll: false });
    };
  });
  form.dispatchEvent(new Event('submit'));
  await setImmediate();
  form.isConnected = row.connected;
  navigate(row.to);
  reply.resolve(Response.json({ ok: true }));
  await setImmediate();
  binding.destroy();
  expect(received).toHaveBeenCalledTimes(Number(row.delivered));
  expect(actionForm.current).toEqual(row.applied ? { ok: true } : null);
  expect(router.visit).not.toHaveBeenCalled();
});

test('press loads route code but only an opted-in link prefetches page data', async () => {
  const { defineRoutes } = await import('./routes');
  const { interceptLinks } = await import('./links');
  defineRoutes({ Settings: '/settings' });
  const preload = mock(async () => {});
  interceptLinks(preload);
  for (const policy of ['off', 'hover']) {
    document.policy = policy;
    document.dispatchEvent(new Event('mousedown'));
    expect(preload).toHaveBeenCalledWith('Settings');
    expect(router.prefetch).toHaveBeenCalledTimes(Number(policy === 'hover'));
    preload.mockClear();
  }
});
