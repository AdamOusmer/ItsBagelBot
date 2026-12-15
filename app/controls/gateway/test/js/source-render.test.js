// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const root = path.join(__dirname, '../../../../../overlays');
const noop = () => {};

function source(doc) {
  const timers = new Map();
  let id = 0;
  const element = {
    content: '/assets/runtime.js',
    dataset: {},
    style: { setProperty: noop },
    classList: { add: noop, remove: noop, toggle: noop },
    querySelector: () => null,
    querySelectorAll: () => []
  };
  const env = vm.createContext({
    URL, URLSearchParams, innerWidth: 1920, innerHeight: 1080, addEventListener: noop,
    document: {
      getElementById: () => element, querySelector: () => element,
      createElement: () => ({}), head: { append: tag => tag.onload() }
    },
    location: new URL('https://example.org/o#secret'),
    matchMedia: () => ({ matches: false }),
    requestAnimationFrame: () => 1, cancelAnimationFrame: noop,
    setTimeout: (fn, delay) => { timers.set(++id, { fn, delay }); return id; },
    clearTimeout: key => timers.delete(key),
    fetch: async () => ({ ok: true, json: async () => ({ document: doc }) }),
    createOverlayClient: options => {
      env.client = options;
      return { start: noop, serverNow: Date.now, shown: () => env.shown++ };
    },
    shown: 0, timers
  });
  env.window = env;
  for (const file of ['base/page.js', 'kinds/powered/powered.js', 'kinds/songs/songs.js', 'kinds/chatbox/chatbox.js']) {
    vm.runInContext(fs.readFileSync(path.join(root, file), 'utf8'), env);
  }
  return env;
}

test('powered test uses configured style once and leaves scheduled usage alone', async () => {
  const env = source({ kind: 'system', template: 'powered', config: { style: 'classic', show_seconds: 7 } });
  const powered = env.overlayPage.kind('powered');
  const runs = [];
  powered.registerStyle('classic', {
    run: (placement, duration) => {
      runs.push([placement.dir, duration]);
      powered.kit.later(powered.kit.clearRun, duration);
      return duration;
    }
  });
  await env.overlayPage.boot();
  const [scheduled] = env.timers.values();
  env.client.onTest();
  env.client.onTest();
  assert.deepEqual([env.shown, runs], [0, [['top', 7000]]]);
  assert.ok([...env.timers.values()].includes(scheduled));
  scheduled.fn();
  assert.deepEqual([env.shown, runs[1]], [1, ['top', 7000]]);
});

test('chatbox receives typed batches and resets without retaining live text', async () => {
  const env = source({ kind: 'system', template: 'chatbox', widget: { kind: 'chatbox', settings: {} } });
  const calls = [];
  env.BagelChatbox = class {
    receive(batch) { calls.push(batch); }
    append(lines) { calls.push(lines[0].message.text); }
  };
  await env.overlayPage.boot();
  const batch = { items: [] };
  env.client.onFeed({ type: 'chat', data: batch });
  env.client.onFeed({ type: 'chat_reset', data: {} });
  env.client.onTest();
  assert.deepEqual(calls, [batch, null, 'Chatbox test']);
  assert.equal(env.shown, 0);
});

async function songsSource() {
  const env = source({ kind: 'system', template: 'songqueue' });
  const songs = env.overlayPage.kind('songqueue');
  const titles = [];
  songs.background = { parse: () => null, paint: noop };
  songs.registerStyle('glass', { build: () => ({
    upNext: noop, show: track => titles.push(track.id), paused: noop, empty: noop
  }) });
  await env.overlayPage.boot();
  const feed = id => env.client.onFeed({ type: 'songs', data: { current: { id } } });
  feed('live');
  env.client.onTest();
  return { env, titles, feed };
}

test('song test restores the prior track and never restarts the preview loop', async () => {
  const { env, titles } = await songsSource();
  env.client.onTest();
  assert.equal(env.timers.size, 1);
  const [restore] = env.timers.values();
  env.timers.clear();
  restore.fn();
  assert.deepEqual(titles, ['live', 'demo-1', 'live']);
  assert.equal(env.timers.size, 0);
});

test('live song changes cancel pending demo restoration', async () => {
  const { env, titles, feed } = await songsSource();
  feed('new-live');
  assert.deepEqual(titles, ['live', 'demo-1', 'new-live']);
  assert.equal(env.timers.size, 0);
  env.client.onTest();
  env.overlayPage.kind('songqueue').stop();
  assert.equal(env.timers.size, 0);
});

test('cache bypass keeps the bearer fragment private and replaces the previous cache key', async () => {
  const env = source({ kind: 'system', template: 'powered', config: {} });
  const nonce = require('node:crypto').randomUUID();
  env.crypto = { randomUUID: () => nonce };
  let next;
  env.location.replace = href => next = href;
  await env.overlayPage.boot();
  env.location.search = '?mode=1&fresh=old';
  env.client.reload(true);
  assert.equal(next, 'https://example.org/o?mode=1&fresh=' + nonce + '#secret');
});
