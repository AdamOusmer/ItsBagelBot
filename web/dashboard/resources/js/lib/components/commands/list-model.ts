// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { CommandView, Perm } from '@bagel/kit/types';
import { usesCount } from '@bagel/kit/uses';

export const STATE_FILTERS = ['all', 'active', 'disabled', 'builtin', 'custom'] as const;
export type StateFilter = (typeof STATE_FILTERS)[number];
export type SortKey = 'uses' | 'name' | 'recent';
export type PermFilter = Perm | 'all';

interface ListQuery {
  state: StateFilter;
  perm: PermFilter;
  search: string;
  keep?: ReadonlySet<string>;
}

interface IndexedCommand {
  command: CommandView;
  uses: bigint;
  fields: string[];
  state: 'active' | 'disabled';
  kind: 'builtin' | 'custom';
}

const compareNames = (a: IndexedCommand, b: IndexedCommand) => a.command.name.localeCompare(b.command.name);
const SORTERS: Record<SortKey, typeof compareNames> = {
  uses: (a, b) => Number(b.uses - a.uses) || compareNames(a, b),
  name: compareNames,
  recent: (a, b) => (b.command.created_at ?? 0) - (a.command.created_at ?? 0) || compareNames(a, b)
};

function indexCommand(command: CommandView): IndexedCommand {
  return {
    command,
    uses: usesCount(command),
    fields: [command.name, command.response, ...(command.aliases ?? [])].map((field) => field.toLowerCase()),
    state: command.is_active ? 'active' : 'disabled',
    kind: command.builtin ? 'builtin' : 'custom'
  };
}

export function indexCommands(items: readonly CommandView[]) {
  const byName = new Map<string, CommandView>();
  const customNames: string[] = [];
  let activeCount = 0;
  let hasCreatedAt = false;
  let fires = 0n;
  let busiest: IndexedCommand | undefined;
  const entries: IndexedCommand[] = [];
  for (const command of items) {
    const entry = indexCommand(command);
    entries.push(entry);
    byName.set(command.name, command);
    fires += entry.uses;
    if (!busiest || entry.uses > busiest.uses) busiest = entry;
    if (entry.kind === 'custom') customNames.push(command.name);
    if (command.is_active) activeCount++;
    if (command.created_at !== undefined) hasCreatedAt = true;
  }

  function sorted(key: SortKey) {
    const sort = key === 'recent' && !hasCreatedAt ? 'uses' : key;
    return entries.toSorted(SORTERS[sort]);
  }

  return { byName, customNames, activeCount, hasCreatedAt, fires, busiest: busiest?.command ?? null, sorted };
}

function matchesPerm(command: CommandView, perm: PermFilter) {
  return perm === 'all' || (command.perm ?? 'everyone') === perm;
}

function matchesState(entry: IndexedCommand, state: StateFilter) {
  if (state === 'all') return true;
  return state === entry.state || state === entry.kind;
}

export function listCommands(sorted: readonly IndexedCommand[], q: ListQuery) {
  const counts = { all: 0, active: 0, disabled: 0, builtin: 0, custom: 0 };
  const groups: Record<IndexedCommand['kind'], CommandView[]> = { custom: [], builtin: [] };
  const rows: CommandView[] = [];
  const search = q.search.toLowerCase();
  let usesMax = 1n;
  for (const entry of sorted) {
    const { command, uses, fields, state, kind } = entry;
    if (!matchesPerm(command, q.perm)) continue;
    if (search && !fields.some((field) => field.includes(search))) continue;
    counts.all++;
    counts[state]++;
    counts[kind]++;
    if (!matchesState(entry, q.state) && !q.keep?.has(command.name)) continue;
    rows.push(command);
    groups[kind].push(command);
    if (uses > usesMax) usesMax = uses;
  }
  return { counts, rows, ...groups, usesMax };
}

export interface BulkResult {
  revision?: number;
  name: string;
  ok: boolean;
  missing?: boolean;
}

export function bulkOutcome(
  before: readonly CommandView[],
  pending: ReadonlyMap<string, CommandView>,
  current: ReadonlyMap<string, CommandView>,
  results?: readonly BulkResult[]
) {
  const replies = new Map(results?.map((r) => [r.name, r]));
  const saved: string[] = [];
  const missing = new Set<string>();
  const retry = new Map<string, CommandView>();
  for (const row of before) {
    const { name } = row;
    if (current.get(name) !== pending.get(name)) continue;
    const result = replies.get(name);
    if (result?.ok) saved.push(name);
    else if (result?.missing) missing.add(name);
    else retry.set(name, row);
  }
  return { saved, missing, retry };
}
