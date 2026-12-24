// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { banner, target } from '../build';

test('the committed bundle is built from the current source', async () => {
  expect((await Bun.file(target).text()).startsWith(await banner())).toBe(true);
});
