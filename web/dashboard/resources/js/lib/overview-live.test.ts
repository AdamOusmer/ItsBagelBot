// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
  degradedActivityFeed,
  degradedAnsweredTonight,
  degradedChatVolume,
  degradedStreamCounters,
  degradedStreamMeta,
  applyLiveFrame,
  type LiveState,
  type LiveSnapshot
} from './overview-live.ts';

function frame(streamOk: boolean, live: boolean): LiveSnapshot {
  return {
    stream: { ...degradedStreamMeta(), ok: streamOk, known: true, live },
    counters: { ...degradedStreamCounters(), ok: true },
    volume: { ...degradedChatVolume(), ok: true },
    feed: degradedActivityFeed(),
    answered: { ...degradedAnsweredTonight(), ok: true }
  };
}

const initial: LiveState = { live: {}, healthy: [] };

test('unchanged frames keep a quiet activity feed fresh without replacing its data', () => {
  const next = frame(true, true);
  next.feed.ok = true;
  const first = applyLiveFrame(initial, JSON.stringify(next));
  const repeat = applyLiveFrame(first, '{}');
  assert.equal(repeat.healthy.includes('feed'), true);
  assert.equal(repeat.live, first.live);
});

test('heartbeats preserve a failed lookup until a successful snapshot arrives', () => {
  const first = applyLiveFrame(initial, JSON.stringify(frame(true, true)));
  const failed = applyLiveFrame(first, JSON.stringify(frame(false, false)));
  const repeat = applyLiveFrame(failed, '{}');
  assert.deepEqual(
    { live: repeat.live.stream?.live, lanes: repeat.healthy },
    { live: true, lanes: ['counters', 'volume', 'answered'] }
  );
  const recovered = applyLiveFrame(repeat, JSON.stringify(frame(true, false)));
  assert.equal(recovered.healthy.includes('stream'), true);
});

test('heartbeats need a valid preceding snapshot', () => {
  const first = applyLiveFrame(initial, JSON.stringify(frame(true, true)));
  for (const state of [initial, applyLiveFrame(first, '{bad')]) {
    assert.deepEqual(applyLiveFrame(state, '{}').healthy, []);
  }
});
