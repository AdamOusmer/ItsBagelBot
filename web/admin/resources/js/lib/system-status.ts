// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { ShardSnapshot } from '@bagel/kit';
import type { StatusTone } from '@bagel/kit/status-tone';
import type { Panel, ServiceHealth } from '#lib/wire/overview';
import type { TrialSnapshot } from '#lib/wire/trials';

export type Reading = { good: number; total: number };
export type SystemState = 'checking' | 'ok' | 'issues' | 'unknown';

const ENDED_TRIALS = new Set(['removed', 'promoted']);

export function shardReading({ shards, shard_count }: ShardSnapshot): Reading {
  return { good: shards.filter((shard) => shard.state === 'connected').length, total: shard_count || shards.length };
}

export function serviceReading(probes: readonly ServiceHealth[]): Reading {
  return { good: probes.filter((probe) => probe.ok).length, total: probes.length };
}

export function trialReading({ trials }: TrialSnapshot): Reading {
  const running = trials.filter((trial) => trial.enabled && !ENDED_TRIALS.has(trial.state));
  return { good: running.filter((trial) => trial.state === 'receiving').length, total: running.length };
}

export function failedTrials({ trials }: TrialSnapshot): number {
  return trials.filter((trial) => trial.enabled && trial.state === 'failed').length;
}

export function readingTone(panel: Panel<unknown> | undefined, reading: Reading | undefined): StatusTone {
  if (!panel?.ok || !reading) return 'neutral';
  return reading.good === reading.total ? 'success' : 'danger';
}

export function systemState(reads: readonly (Panel<unknown> | undefined)[], issues: number): SystemState {
  if (reads.includes(undefined)) return 'checking';
  if (issues > 0) return 'issues';
  return reads.every((read) => read?.ok) ? 'ok' : 'unknown';
}

export const SYSTEM_TONE: Record<SystemState, StatusTone> = {
  checking: 'neutral',
  ok: 'success',
  issues: 'warning',
  unknown: 'neutral'
};
