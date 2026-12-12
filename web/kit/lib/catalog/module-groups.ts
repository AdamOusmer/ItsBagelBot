// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { ModuleCommandInfo, ModuleDef } from './module-def';

export interface RowGroup<T> {
  label: string;
  rows: T[];
}

export function groupRows<T>(rows: readonly T[], groupOf: (row: T) => string | undefined): RowGroup<T>[] {
  const groups: RowGroup<T>[] = [];
  for (const row of rows) {
    const label = groupOf(row) ?? '';
    const last = groups.at(-1);
    if (last?.label === label) last.rows.push(row);
    else groups.push({ label, rows: [row] });
  }
  return groups;
}

export function commandGroup(def: ModuleDef | undefined, command: ModuleCommandInfo): string | undefined {
  if (!command.enableKey) return undefined;
  return def?.replies.find((r) => r.enableKey === command.enableKey)?.group;
}
