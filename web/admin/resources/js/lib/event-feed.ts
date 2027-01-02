// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { FeedEvent } from '#lib/wire/events';

export type HeldFeed = { events: FeedEvent[]; pending: FeedEvent[]; liveAfter: number };

const SAME_EVENT_MS = 1_000;

function sameEvent(a: FeedEvent, b: FeedEvent): boolean {
  const apart = Math.abs(Date.parse(a.at) - Date.parse(b.at));
  return a.subject === b.subject && a.payload === b.payload && apart < SAME_EVENT_MS;
}

export function renumberFeed(held: HeldFeed, newest: FeedEvent | undefined, history: FeedEvent[]) {
  const seen = (newest && history.find((event) => sameEvent(event, newest))?.id) ?? 0;
  const shift = seen - (newest?.id ?? 0);
  const move = (event: FeedEvent): FeedEvent => ({ ...event, id: event.id + shift });
  return {
    events: held.events.map(move),
    pending: held.pending.map(move),
    liveAfter: held.liveAfter + shift,
    clearedThrough: seen
  };
}
