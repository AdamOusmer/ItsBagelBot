// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { CommitResponse, ImportStats } from '@bagel/kit';

export type ImportOutcome = 'none' | 'partial' | 'complete';

const STAT_KEYS: readonly (keyof ImportStats)[] = ['commands', 'timers', 'triggers', 'quotes'];

export function mergeRetry(prev: CommitResponse, next: CommitResponse): CommitResponse {
  const applied = { ...prev.applied };
  for (const key of STAT_KEYS) applied[key] += next.applied[key];
  const skipped = [...(prev.skipped ?? []), ...(next.skipped ?? [])];
  return { ...prev, applied, skipped, failed: next.failed, diagnostics: next.diagnostics };
}

export function importOutcome(commit: CommitResponse): ImportOutcome {
  const a = commit.applied;
  const rows = a.commands + a.timers + a.triggers + a.quotes;
  if (rows === 0) return 'none';
  return commit.failed?.length || commit.skipped?.length ? 'partial' : 'complete';
}
