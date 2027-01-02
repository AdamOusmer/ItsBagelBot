// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { afterEach, describe, expect, it } from 'bun:test';
import { reconnectNotice, visibleEventSource } from './visible-stream';

const CONNECTING = 0;
const OPEN = 1;
const CLOSED = 2;
const realSetTimeout = globalThis.setTimeout;
const realClearTimeout = globalThis.clearTimeout;

function fakeTimers() {
  const timers = new Map<number, { fn: () => void; ms: number }>();
  let id = 0;
  globalThis.setTimeout = ((fn: () => void, ms: number) => {
    timers.set(++id, { fn, ms });
    return id;
  }) as unknown as typeof setTimeout;
  globalThis.clearTimeout = ((handle: number) => void timers.delete(handle)) as unknown as typeof clearTimeout;
  const elapse = (wait: number) => {
    const due = [...timers].filter(([, { ms }]) => ms === wait);
    for (const [handle, { fn }] of due) {
      timers.delete(handle);
      fn();
    }
  };
  return { timers, elapse };
}

function noticeOnFakeTimers() {
  const { timers } = fakeTimers();
  const shown: boolean[] = [];
  return { notice: reconnectNotice((reconnecting) => shown.push(reconnecting)), timers, shown };
}

class FakeSource extends EventTarget {
  readonly CLOSED = CLOSED;
  readyState = OPEN;

  close() {
    this.readyState = CLOSED;
  }

  drop(readyState: number) {
    this.readyState = readyState;
    this.dispatchEvent(new Event('error'));
  }
}

function streamOnFakeTimers() {
  const sources: FakeSource[] = [];
  const win = new EventTarget();
  const clock = fakeTimers();
  const stop = visibleEventSource('/events', () => {}, {
    doc: Object.assign(new EventTarget(), { hidden: false }),
    win,
    connect: () => {
      const source = new FakeSource();
      sources.push(source);
      return source as unknown as EventSource;
    }
  });
  return { ...clock, sources, win, stop };
}

afterEach(() => {
  globalThis.setTimeout = realSetTimeout;
  globalThis.clearTimeout = realClearTimeout;
});

describe('reconnectNotice', () => {
  it('stays quiet when the stream is back before ten seconds pass', () => {
    const { notice, timers, shown } = noticeOnFakeTimers();
    notice.lost();
    expect([...timers.values()].map(({ ms }) => ms)).toEqual([10_000]);
    notice.restored();
    expect({ waiting: timers.size, shown }).toEqual({ waiting: 0, shown: [false] });
  });

  it('shows one notice for a longer outage and removes it when the stream is back', () => {
    const { notice, timers, shown } = noticeOnFakeTimers();
    notice.lost();
    notice.lost();
    for (const { fn } of timers.values()) fn();
    notice.restored();
    expect(shown).toEqual([true, false]);
  });
});

describe('visibleEventSource', () => {
  it.each([
    ['opens one new stream thirty seconds after the server refuses it', CLOSED, 2],
    ['leaves a stream alone while the browser is reconnecting it', CONNECTING, 1]
  ])('%s', (_name, readyState, opened) => {
    const { sources, win, elapse } = streamOnFakeTimers();
    sources[0].drop(readyState);
    win.dispatchEvent(new Event('pointermove'));
    expect(sources).toHaveLength(1);
    elapse(30_000);
    elapse(30_000);
    expect(sources).toHaveLength(opened);
  });

  it('opens nothing more once it is stopped', () => {
    const { sources, stop, timers } = streamOnFakeTimers();
    sources[0].drop(CLOSED);
    stop();
    expect({ opened: sources.length, waiting: timers.size }).toEqual({ opened: 1, waiting: 0 });
  });
});
