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
  mergeLive,
  okLanes,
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

test('a failed stream lookup keeps the last stream but does not freshen it', () => {
  const first = mergeLive({}, frame(true, true));
  const failed = frame(false, false);
  const merged = mergeLive(first, failed);
  assert.deepEqual(
    { live: merged.stream?.live, lanes: okLanes(failed) },
    { live: true, lanes: ['counters', 'volume', 'answered'] }
  );
});
