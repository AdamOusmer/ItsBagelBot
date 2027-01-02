// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { test } from 'node:test';
import type { CommitResponse } from '@bagel/kit';
import { importOutcome, mergeRetry, type ImportOutcome } from './outcome.ts';

const commit = (rows: number, failed: CommitResponse['failed'] = []): CommitResponse => ({
  applied: { commands: rows, timers: 0, triggers: 0, quotes: 0 },
  failed
});

const outcomes: { name: string; commit: CommitResponse; want: ImportOutcome }[] = [
  { name: 'zero applied rows', commit: commit(0), want: 'none' },
  { name: 'rows applied with a failure', commit: commit(2, [{ kind: 'command', name: 'x', reason: 'rejected' }]), want: 'partial' },
  { name: 'collision', commit: { ...commit(1), skipped: [{ kind: 'command', name: 'hi' }] }, want: 'partial' },
  { name: 'every row applied', commit: commit(2), want: 'complete' }
];

test('commit outcome separates zero, partial and complete results', () => {
  assert.deepEqual(
    outcomes.map((c) => [c.name, importOutcome(c.commit)]),
    outcomes.map((c) => [c.name, c.want])
  );
});

test('a retry adds the commands it kept to the result', () => {
  const first = { ...commit(1, [{ kind: 'command', name: 'b', reason: 'module' }]), skipped: [{ kind: 'command', name: 'a' }] };
  const retry = { ...commit(2), skipped: [{ kind: 'command', name: 'b' }] };
  const merged = mergeRetry(first, retry);
  assert.deepEqual(merged.skipped, [...first.skipped, ...retry.skipped]);
  assert.equal(merged.applied.commands, 3);
});
