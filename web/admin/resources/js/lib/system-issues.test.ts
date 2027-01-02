// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import type { ShardSnapshot } from '@bagel/kit';
import { systemIssues, type AwardAlert, type SystemReads } from './system-issues.ts';

const t = (key: string, params: Record<string, string | number> = {}) => [key.split('.').at(-1), ...Object.values(params)].join(' ');
const award = (id: string, campaignId?: string): AwardAlert => ({ id, awardId: id, reason: 'late', pendingSince: '', campaignId });
const shards = (connected: number, total: number) =>
  ({ shard_count: total, shards: Array.from({ length: connected }, () => ({ state: 'connected' })) }) as ShardSnapshot;
const service = (label: string, ok: boolean) => ({ id: label, label, ok, ms: 4 });
const loaded = <T>(value: T) => ({ ok: true, value });

const cases: { name: string; reads: SystemReads; issues: [text: string, href: string][] }[] = [
  { name: 'nothing has loaded yet', reads: {}, issues: [] },
  {
    name: 'everything is healthy',
    reads: { bot: loaded(true), services: loaded([service('users', true)]), shards: loaded(shards(2, 2)), awards: loaded([]) },
    issues: []
  },
  {
    name: 'a failed read is not reported as an outage',
    reads: { bot: { ok: false, value: false }, shards: { ok: false, value: shards(0, 3) } },
    issues: []
  },
  {
    name: 'each problem links to the page that fixes it',
    reads: { bot: loaded(false), services: loaded([service('users', true), service('sesame', false)]), shards: loaded(shards(1, 3)) },
    issues: [['bot', '/settings#bot'], ['services sesame', '#services'], ['shards 2', '/shards']]
  },
  { name: 'awards of one giveaway open it', reads: { awards: loaded([award('a', 'g1'), award('b', 'g1')]) }, issues: [['awards 2', '/giveaways/g1']] },
  { name: 'awards of several giveaways open the list', reads: { awards: loaded([award('a', 'g1'), award('b', 'g2')]) }, issues: [['awards 2', '/giveaways']] }
];

for (const { name, reads, issues } of cases) {
  test(name, () => {
    assert.deepEqual(systemIssues(reads, t).map((issue) => [issue.text, issue.href]), issues);
  });
}
