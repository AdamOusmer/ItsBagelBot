// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, mock, test } from 'bun:test';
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

function emit(type: 'start' | 'finish', id: string, flags = {}) {
  const visit = { id, url: new URL('/' + id, 'https://example.test'), ...flags };
  events.dispatchEvent(new CustomEvent(type, { detail: { visit } }));
}

test('a late save waits for the active page visit through reloads and superseded visits', async () => {
  const changes: (string | null)[] = [];
  observeVisits((url) => changes.push(url?.pathname ?? null));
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

  emit('finish', 'commands');
  await reply;
  expect(changes.at(-1)).toBeNull();
  expect(saved).toHaveBeenCalledWith(true);
});
