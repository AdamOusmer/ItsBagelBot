// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { CommitResponse, ImportManifest } from '@bagel/kit';

export type ImportOutcome = 'none' | 'partial' | 'complete';

type Picks = Readonly<Record<string, boolean>>;

const AUTOMOD_KEY = 'automod';

export function automodTermCount(m: ImportManifest | undefined): number {
  const terms = m?.automod;
  return (terms?.block?.length ?? 0) + (terms?.allow?.length ?? 0);
}

export function isAutomodPicked(selected: Picks): boolean {
  return selected[AUTOMOD_KEY] === true;
}

export function withAutomodPick<T extends Picks>(selected: T, on: boolean): T {
  return { ...selected, [AUTOMOD_KEY]: on };
}

export function pickedAutomod(m: ImportManifest | undefined, selected: Picks): ImportManifest['automod'] {
  return automodTermCount(m) > 0 && isAutomodPicked(selected) ? m?.automod : undefined;
}

export function automodApplied(sent: boolean, commit: CommitResponse): boolean {
  return sent && !(commit.failed ?? []).some((f) => f.kind === 'automod');
}

export function importOutcome(commit: CommitResponse, automodSent: boolean): ImportOutcome {
  const a = commit.applied;
  const rows = a.commands + a.timers + a.triggers + a.quotes;
  if (rows === 0 && !automodApplied(automodSent, commit)) return 'none';
  return commit.failed?.length || commit.skipped?.length ? 'partial' : 'complete';
}
