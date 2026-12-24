// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { beforeEach, test } from 'node:test';
import { boardItem } from './board-storage.ts';

beforeEach(() => sessionStorage.clear());

test('a tab value is read and removed only by the board that wrote it', () => {
  const [mine, other] = [boardItem('bb-welcome-tour', 'board-a'), boardItem('bb-welcome-tour', 'board-b')];
  mine.write('finish');
  other.remove();
  assert.deepEqual([mine.read(), other.read()], ['finish', null]);
  mine.remove();
  assert.equal(mine.read(), null);
});

test('a tab value stored without a board is dropped on first use', () => {
  const item = boardItem('bagel_checkout_intent', 'board-a');
  for (const use of [item.read, item.remove, () => item.write('gift')]) {
    sessionStorage.setItem('bagel_checkout_intent', 'premium');
    use();
    assert.equal(sessionStorage.getItem('bagel_checkout_intent'), null);
  }
  assert.equal(item.read(), 'gift');
});
