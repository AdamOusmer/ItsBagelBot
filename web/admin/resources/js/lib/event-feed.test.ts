// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import type { FeedEvent } from '#lib/wire/events';
import { renumberFeed } from './event-feed.ts';

const event = (id: number, payload: string, at = '2026-12-23T18:05:00.000Z'): FeedEvent => ({
  id, payload, at, subject: 'twitch.ingress.status.shard.up', label: 'shard.up', tone: 'up'
});

test('a feed continued by another server keeps its rows and counts only later events as new', () => {
  const held = { events: [event(41, 'b'), event(40, 'a')], pending: [event(42, 'c')], liveAfter: 40 };
  assert.deepEqual(renumberFeed(held, event(42, 'c'), [event(8, 'd'), event(7, 'c'), event(6, 'b')]), {
    events: [event(6, 'b'), event(5, 'a')], pending: [event(7, 'c')], liveAfter: 5, clearedThrough: 7
  });
});

test('a history that starts after the last known event is new in full', () => {
  const held = { events: [event(42, 'c')], pending: [], liveAfter: 40 };
  assert.deepEqual(renumberFeed(held, event(42, 'c'), [event(2, 'e'), event(1, 'd')]), {
    events: [event(0, 'c')], pending: [], liveAfter: -2, clearedThrough: 0
  });
});

test('a later repeat of the last known event counts as new', () => {
  const last = event(42, 'c');
  const held = { events: [last], pending: [], liveAfter: 40 };
  const repeat = event(12, 'c', '2026-12-23T18:15:00.000Z');
  const replayed = event(9, 'c', '2026-12-23T18:04:59.960Z');
  assert.equal(renumberFeed(held, last, [repeat, event(10, 'd'), replayed]).clearedThrough, 9);
  assert.equal(renumberFeed(held, last, [repeat]).clearedThrough, 0);
});
