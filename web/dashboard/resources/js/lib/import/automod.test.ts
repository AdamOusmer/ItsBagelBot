// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { test } from 'node:test';
import type { CommitResponse, ImportManifest } from '@bagel/kit';
import { automodTermCount, importOutcome, pickedAutomod, withAutomodPick, type ImportOutcome } from './automod.ts';

const terms: ImportManifest = { commands: [{ name: 'hi', responses: ['hey'] }], automod: { block: ['a', 'b'], allow: ['c'] } };

test('AutoMod terms stay out of the selection until explicitly picked, and terms-only picks still send', () => {
  const rowsOnly = { 'commands:0': true };
  const termsOnly = withAutomodPick({ 'commands:0': false }, true);
  assert.equal(automodTermCount(terms), 3);
  assert.deepEqual(
    [pickedAutomod(terms, rowsOnly), pickedAutomod(terms, termsOnly), pickedAutomod({}, termsOnly)],
    [undefined, terms.automod, undefined]
  );
});

const commit = (rows: number, failed: CommitResponse['failed'] = []): CommitResponse => ({
  applied: { commands: rows, timers: 0, triggers: 0, quotes: 0 },
  failed
});

const outcomes: { name: string; commit: CommitResponse; automodSent: boolean; want: ImportOutcome }[] = [
  { name: 'zero applied rows', commit: commit(0), automodSent: false, want: 'none' },
  {
    name: 'only AutoMod sent and refused',
    commit: commit(0, [{ kind: 'automod', name: 'automod', reason: 'module' }]),
    automodSent: true,
    want: 'none'
  },
  { name: 'terms-only import applied', commit: commit(0), automodSent: true, want: 'complete' },
  { name: 'rows applied with a failure', commit: commit(2, [{ kind: 'command', name: 'x', reason: 'rejected' }]), automodSent: false, want: 'partial' },
  { name: 'collision', commit: { ...commit(1), skipped: [{ kind: 'command', name: 'hi' }] }, automodSent: false, want: 'partial' },
  { name: 'every row applied', commit: commit(2), automodSent: false, want: 'complete' }
];

test('commit outcome separates zero, partial and complete results', () => {
  assert.deepEqual(
    outcomes.map((c) => [c.name, importOutcome(c.commit, c.automodSent)]),
    outcomes.map((c) => [c.name, c.want])
  );
});
