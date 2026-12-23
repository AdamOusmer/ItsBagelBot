// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import type { ShardSnapshot } from '@bagel/kit';
import type { TrialChannel, TrialSnapshot } from '#lib/wire/trials';
import { failedTrials, readingTone, shardReading, systemState, trialReading } from './system-status.ts';

const trial = (state: TrialChannel['state'], enabled = true): TrialChannel => ({ broadcaster_id: state, state, enabled });
const trials = (...rows: TrialChannel[]): TrialSnapshot => ({ version: 1, trials: rows });
const read = (ok: boolean) => ({ ok, value: null });

test('a missing shard counts against the expected total', () => {
  const snapshot = { shard_count: 3, shards: [{ state: 'connected' }, { state: 'connected' }] } as ShardSnapshot;
  assert.deepEqual(shardReading(snapshot), { good: 2, total: 3 });
});

test('trials that are off or finished are left out of the count', () => {
  const snapshot = trials(trial('receiving'), trial('failed'), trial('disabled', false), trial('promoted'), trial('removed'));
  assert.deepEqual(trialReading(snapshot), { good: 1, total: 2 });
  assert.equal(failedTrials(snapshot), 1);
});

test('a reading that could not load is neutral, never healthy', () => {
  const full = { good: 2, total: 2 };
  assert.equal(readingTone(read(false), full), 'neutral');
  assert.equal(readingTone(read(true), full), 'success');
  assert.equal(readingTone(read(true), { good: 1, total: 2 }), 'danger');
});

test('the headline waits for every check, then reports issues before unknown reads', () => {
  const cases = [
    { reads: [read(true), undefined], issues: 1, state: 'checking' },
    { reads: [read(true), read(false)], issues: 1, state: 'issues' },
    { reads: [read(true), read(false)], issues: 0, state: 'unknown' },
    { reads: [read(true), read(true)], issues: 0, state: 'ok' }
  ];
  for (const { reads, issues, state } of cases) assert.equal(systemState(reads, issues), state);
});
