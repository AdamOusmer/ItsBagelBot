// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { failureText } from './action-result';

const FALLBACK = 'Try again.';

test.each([
  { name: 'a refused action shows its reason', result: { type: 'failure', status: 400, data: { error: 'Accept the terms.' } }, want: 'Accept the terms.' },
  { name: 'a changed board shows its reason', result: { type: 'failure', status: 409, data: { ok: false, error: 'Channel changed.' } }, want: 'Channel changed.' },
  { name: 'a refusal without a reason shows the fallback', result: { type: 'failure', status: 403, data: {} }, want: FALLBACK },
  { name: 'a server failure shows the fallback', result: { type: 'failure', status: 502, data: { error: 'enable failed' } }, want: FALLBACK },
  { name: 'an unreachable server shows the fallback', result: { type: 'error', error: { message: 'Failed to fetch' } }, want: FALLBACK },
  { name: 'a redirect shows the fallback', result: { type: 'redirect', status: 303, location: '/login' }, want: FALLBACK }
])('$name', ({ result, want }) => {
  expect(failureText(result, FALLBACK)).toBe(want);
});
