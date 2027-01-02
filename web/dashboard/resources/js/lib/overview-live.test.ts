// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
  degradedActivityFeed,
  degradedAnsweredTonight,
  degradedChatVolume,
  degradedStreamCounters,
  degradedStreamHistory,
  degradedStreamMeta,
  applyLiveFrame,
  isFreshChannel,
  momentFace,
  streamLength,
  streamSpan,
  streamStart,
  type LiveState,
  type LiveSnapshot
} from './overview-live.ts';

const evening = {
  startedAt: new Date(2026, 11, 21, 22, 5).toISOString(),
  endedAt: new Date(2026, 11, 22, 1, 35).toISOString(),
  messages: 10,
  answered: 2,
  redemptions: 0,
  points: 0
};

test('a time that is not today carries its date', () => {
  const now = new Date(2026, 11, 22, 19, 0).getTime();
  assert.equal(momentFace(evening.startedAt, now, 'en-GB'), '21 Dec, 22:05');
  assert.equal(momentFace(new Date(2026, 11, 22, 13, 35).toISOString(), now, 'en-GB'), '13:35');
  assert.deepEqual([momentFace(null, now), momentFace('not a date', now)], ['', '']);
});

test('a finished stream shows both days and its real length', () => {
  const span = streamSpan(evening, 'en-GB');
  for (const part of ['21 Dec', '22:05', '22 Dec', '01:35']) assert.ok(span.includes(part), `${span} misses ${part}`);
  assert.match(streamStart(evening, 'en-GB'), /^Mon,? 21 Dec, 22:05$/);
  assert.equal(streamLength(evening), '3h 30m');
});

test('only a channel with neither streams nor commands counts as new', () => {
  const offline = { ...degradedStreamMeta(), ok: true };
  const empty = { ...degradedStreamHistory(), ok: true };
  const commands = { ok: true, top: [] };
  assert.equal(isFreshChannel(offline, empty, commands), true);
  assert.equal(isFreshChannel({ ...offline, live: true }, empty, commands), false);
  assert.equal(isFreshChannel(offline, { ...empty, recent: [evening] }, commands), false);
  assert.equal(isFreshChannel(offline, degradedStreamHistory(), commands), false);
});

function frame(streamOk: boolean, live: boolean): LiveSnapshot {
  return {
    stream: { ...degradedStreamMeta(), ok: streamOk, live },
    history: { ...degradedStreamHistory(), ok: true },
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
    { live: true, lanes: ['history', 'counters', 'volume', 'answered'] }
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
