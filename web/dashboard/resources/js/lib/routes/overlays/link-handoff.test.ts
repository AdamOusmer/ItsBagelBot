// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { handOffLink, takeLink } from './link-handoff.ts';

test('a handed off link is taken once by its overlay only', () => {
  handOffLink(5, 'https://o.example/p');
  assert.deepEqual([takeLink(6), takeLink(5), takeLink(5)], ['', 'https://o.example/p', '']);
});
