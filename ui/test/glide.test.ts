// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { mountGlide } from '../lib/glide';

test('measuring an idle tab strip does not trigger another observed class mutation', () => {
  let shown = true;
  let writes = 0;
  const glide = {
    style: {},
    classList: {
      contains: () => shown,
      remove: () => { shown = false; writes++; },
    },
  };
  const container = {
    querySelector: (selector: string) => selector === ':scope > .bb-glide' ? glide : null,
  } as unknown as HTMLElement;
  const dispose = mountGlide(container);
  dispose.measure();
  dispose();
  expect(shown).toBe(false);
  expect(writes).toBe(1);
});
