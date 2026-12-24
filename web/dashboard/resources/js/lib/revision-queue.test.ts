// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { createRevisionQueue } from './revision-queue.ts';

test('saves run one at a time, each from the revision the last one answered', async () => {
  const queue = createRevisionQueue(7, () => {});
  const sent: number[] = [];
  const save = async (answered: number) => {
    const done = await queue.turn();
    sent.push(queue.opened);
    await Promise.resolve();
    done(answered);
  };
  await Promise.all([save(8), save(9), save(10)]);
  assert.deepEqual(sent, [7, 8, 9]);
});

const loads: { name: string; answered: (number | undefined)[]; page: number; shown: boolean; opened: number }[] = [
  { name: 'a page read before the last save is not shown', answered: [8, 9], page: 8, shown: false, opened: 9 },
  { name: 'a page read after the last save is shown', answered: [8, 9], page: 9, shown: true, opened: 9 },
  { name: 'a page with a later change is shown', answered: [8], page: 10, shown: true, opened: 10 },
  { name: 'a save on top of a change this page has not shown keeps the opened revision', answered: [9], page: 8, shown: false, opened: 7 },
  { name: 'a refused save keeps the opened revision', answered: [undefined], page: 7, shown: true, opened: 7 }
];

for (const { name, answered, page, shown, opened } of loads) {
  test(name, async () => {
    const queue = createRevisionQueue(7, () => {});
    for (const revision of answered) (await queue.turn())(revision);
    assert.deepEqual([queue.load(page), queue.opened], [shown, opened]);
  });
}

test('a page that arrives during a save is shown once every save has answered', async () => {
  const shown: boolean[] = [];
  const queue = createRevisionQueue(7, () => { shown.push(queue.load(9)); });
  const turns = [queue.turn(), queue.turn()];
  shown.push(queue.load(9));
  (await turns[0])(8);
  assert.deepEqual(shown, [false]);
  (await turns[1])(9);
  assert.deepEqual(shown, [false, true]);
});
