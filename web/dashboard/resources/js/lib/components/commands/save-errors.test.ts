// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { saveFailureErrors, saveFailureText } from './save-errors.ts';

const t = (key: string) => key;

test('a save that no field explains says why it was refused', () => {
  const cases: [string | undefined, string][] = [
    ['conflict', 'commands.errChanged'],
    ['unavailable', 'commands.errUnavailable'],
    [undefined, 'commands.toastSaveFailed']
  ];
  for (const [code, text] of cases) {
    assert.deepEqual([saveFailureErrors({ code }, t), saveFailureText({ code }, t)], [null, text]);
  }
});
