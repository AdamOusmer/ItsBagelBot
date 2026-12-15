// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { CommitResponse } from '@bagel/kit';

export type ImportOutcome = 'none' | 'partial' | 'complete';

export function importOutcome(commit: CommitResponse): ImportOutcome {
  const a = commit.applied;
  const rows = a.commands + a.timers + a.triggers + a.quotes;
  if (rows === 0) return 'none';
  return commit.failed?.length || commit.skipped?.length ? 'partial' : 'complete';
}
