// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { describe, expect, test } from 'bun:test';
import { ChatProjection, LATE_WINDOW_MS } from './chat-projection';
import type { ChatBatch, FeedEvent } from './feed';
import { ModerationDelay } from './moderation-delay';
import { ChatFeed } from './chat-projection';

type OffsetSeconds = number;

const START = Date.parse('2026-01-01T12:00:00Z');
const LATE_SECONDS = LATE_WINDOW_MS / 1000;
const at = (seconds: OffsetSeconds): string => new Date(START + seconds * 1000).toISOString();
const fact = (seconds: OffsetSeconds) => ({ v: 1, channel: '123', event_id: `evt-${seconds}`, at: at(seconds) });

const say = (n: FeedEvent['seq'], seconds: OffsetSeconds, user = 456) => ({
  ...fact(seconds),
  kind: 'chat',
  id: `m${n}`,
  user: { id: String(user), name: 'Name', login: 'login', color: '#123456' },
  badges: ['subscriber'],
  message: {
    text: `hi m${n}`,
    parts: [
      { t: 'text', text: 'hi ' },
      { t: 'emote', id: '25', text: 'Kappa' }
    ]
  }
});
const deleted = (n: FeedEvent['seq'], seconds: OffsetSeconds) => ({ ...fact(seconds), kind: 'message_deleted', id: `m${n}` });
const userCleared = (user: number, seconds: OffsetSeconds) => ({
  ...fact(seconds),
  kind: 'user_cleared',
  user: { id: String(user) }
});
const chatCleared = (seconds: OffsetSeconds) => ({ ...fact(seconds), kind: 'chat_cleared' });

const held = (n: FeedEvent['seq'], seconds: OffsetSeconds, user = 456): FeedEvent => ({
  id: `m${n}`,
  kind: 'chat',
  at: at(seconds),
  user: { id: String(user) },
  seq: n
});
const ids = (lines?: readonly FeedEvent[] | null): string[] => (lines ?? []).map((line) => line.id);
const project = (items: unknown[], limit = 100) => ChatProjection.empty.apply(items, limit);
const oneByOne = (items: unknown[]): ChatProjection =>
  items.reduce<ChatProjection>((projection, item) => projection.apply([item], 100).projection, ChatProjection.empty);

const lineCases: [string, unknown[], string[]][] = [
  ['orders out of order messages by time', [say(2, 5), say(1, 1)], ['m1', 'm2']],
  ['keeps one line for a repeated message id', [say(1, 1), say(1, 1)], ['m1']],
  ['drops a message deleted after it arrived', [say(1, 1), say(2, 2), deleted(1, 3)], ['m2']],
  ['drops a message whose delete marker arrived first', [deleted(1, 3), say(1, 1), say(2, 2)], ['m2']],
  ['clears a user up to the cutoff only', [say(1, 1, 7), say(2, 2, 8), userCleared(7, 3), say(3, 4, 7)], ['m2', 'm3']],
  ['hides a late message from before a user clear', [userCleared(7, 3), say(1, 1, 7), say(2, 4, 7)], ['m2']],
  ['clears the whole chat up to the cutoff only', [say(1, 1), chatCleared(2), say(2, 3), say(3, 1.5)], ['m2']],
  ['rejects a message older than the late window', [say(1, 200), say(2, 199 - LATE_SECONDS)], ['m1']],
  ['accepts a message inside the late window', [say(1, 200), say(2, 201 - LATE_SECONDS)], ['m2', 'm1']],
  ['reads nanosecond timestamps', [{ ...say(1, 0), at: '2026-01-01T12:00:00.123456789Z' }], ['m1']],
  [
    'ignores malformed facts',
    [
      null,
      'chat',
      { ...say(1, 1), v: 2 },
      { ...say(2, 1), at: 'yesterday' },
      { ...say(3, 1), id: 3 },
      { ...say(4, 1), user: {} },
      { ...say(5, 1), kind: 'automod' },
      { ...say(7, 1), kind: ['chat'] },
      { ...say(8, 1), kind: { toString: null } },
      { ...deleted(6, 1), id: '' },
      say(6, 1)
    ],
    ['m6']
  ]
];

const changeCases: [string, unknown[], unknown[], { added: string[]; removed: boolean }][] = [
  ['reports new lines in time order', [say(1, 1)], [say(3, 3), say(2, 2)], { added: ['m2', 'm3'], removed: false }],
  ['reports nothing for a repeated message', [say(1, 1)], [say(1, 1)], { added: [], removed: false }],
  ['reports a removal for a delete', [say(1, 1)], [deleted(1, 2)], { added: [], removed: true }],
  ['reports a removal for a delete that came before its message', [], [deleted(1, 2)], { added: [], removed: true }],
  [
    'reports no added line for a message deleted in the same batch',
    [],
    [say(1, 1), deleted(1, 2)],
    { added: [], removed: true }
  ]
];

describe('live chat projection', () => {
  test('turns a chat fact into one line with only the known fields', () => {
    const extra = { ...say(1, 0), user: { ...say(1, 0).user, token: 'secret' }, raw: 'payload' };
    expect(project([extra]).projection.lines).toEqual([
      {
        id: 'm1',
        kind: 'chat',
        at: at(0),
        user: { id: '456', name: 'Name', login: 'login', color: '#123456' },
        badges: ['subscriber'],
        message: {
          text: 'hi m1',
          parts: [
            { t: 'text', text: 'hi ' },
            { t: 'emote', id: '25', text: 'Kappa' }
          ]
        },
        seq: 1
      }
    ]);
  });

  test('leaves the incoming facts and the earlier projection untouched', () => {
    const incoming = Object.freeze(say(1, 0));
    const before = structuredClone(incoming);
    const first = project([incoming]).projection;
    first.apply([deleted(1, 1), say(2, 2)], 100);
    expect([incoming, ids(first.lines)]).toEqual([before, ['m1']]);
  });

  test.each(lineCases)('%s', (_name, facts, want) => {
    expect([ids(project(facts).projection.lines), ids(oneByOne(facts).lines)]).toEqual([want, want]);
  });

  test.each(changeCases)('%s', (_name, seed, next, want) => {
    const { change } = project(seed).projection.apply(next, 100);
    expect({ added: ids(change.added), removed: change.removed, reset: change.reset }).toEqual({ ...want, reset: false });
  });

  test('keeps the newest lines within the limit and refuses an evicted one again', () => {
    const { projection } = project([say(1, 1), say(2, 2), say(3, 3)], 2);
    const again = projection.apply([say(1, 1)], 5).projection;
    expect([ids(projection.lines), ids(again.lines)]).toEqual([
      ['m2', 'm3'],
      ['m2', 'm3']
    ]);
  });

  test.each([
    ['a deleted message', held(1, 20, 8), true],
    ['a cleared user at the cutoff', held(2, 10, 7), true],
    ['a cleared user after the cutoff', held(3, 11, 7), false],
    ['an untouched message', held(4, 9, 8), false]
  ])('hidden answers for %s', (_name, line, want) => {
    const marks = project([deleted(1, 10), userCleared(7, 10)]).projection;
    expect(marks.hidden(line)).toBe(want);
  });
});

describe('chat feed', () => {
  test('a reset tells the widgets to drop everything live', () => {
    const state = new ChatFeed(8);
    state.batch({ items: [say(1, 1)] });
    const change = state.resetChat();
    expect({ added: ids(change.added), removed: change.removed, reset: change.reset }).toEqual({
      added: [],
      removed: true,
      reset: true
    });
  });

  test.each([[{}], [null], [{ items: 'chat' }]])('a batch without an item list adds nothing: %p', (payload) => {
    const change = new ChatFeed(8).batch(payload as unknown as ChatBatch);
    expect([ids(change.added), change.removed]).toEqual([[], false]);
  });
});

describe('widget moderation delay', () => {
  test.each([
    ['delete', deleted(1, 3), ['m2']],
    ['user clear', userCleared(456, 3), ['m2']],
    ['channel clear', chatCleared(3), []]
  ] as const)('%s cancels pending lines even after history eviction', (_, removal, expected) => {
    const feed = new ChatFeed(1);
    const queue = new ModerationDelay(5);
    for (const item of [say(1, 1), say(2, 2, 123), removal]) {
      queue.receive(feed.batch({ items: [item] }), feed.live, 100);
    }
    expect(ids(queue.release(5100) ?? [])).toEqual([...expected]);
  });

  test('timing starts on receipt, is independent per widget and survives normal history eviction', () => {
    const feed = new ChatFeed(8);
    const queues = [new ModerationDelay(1), new ModerationDelay(30)];
    for (let i = 0; i < 150; i++) {
      const change = feed.batch({ items: [say(i, i)] });
      for (const queue of queues) queue.receive(change, feed.live, i);
    }
    expect(queues[0].release(999)).toBeUndefined();
    expect(ids(queues[0].release(1000) ?? [])).toEqual(['m0']);
    expect(queues[0].release(1200)).toHaveLength(149);
    const reset = feed.resetChat();
    queues[1].receive(reset, feed.live, 1201);
    expect(queues[1].release(31000)).toBeUndefined();
  });
});
