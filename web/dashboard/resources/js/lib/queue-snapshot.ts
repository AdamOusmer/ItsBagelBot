// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

type QueueEntry = { login: string; joinedAt: number; wait?: number };

type QueueSnapshot = { open: boolean; total: number; random: boolean; playing: string[]; entries: QueueEntry[]; degraded: boolean; at: number };

function validEntry(raw: unknown): raw is QueueEntry {
  const entry = raw as Partial<QueueEntry> | null;
  return typeof entry?.login === 'string' && entry.login !== '' && Number.isFinite(entry.joinedAt);
}

const SNAPSHOT_CHECKS: readonly ((snap: Partial<QueueSnapshot>) => boolean)[] = [
  (s) => typeof s.open === 'boolean',
  (s) => typeof s.degraded === 'boolean',
  (s) => typeof s.random === 'boolean',
  (s) => Array.isArray(s.playing) && s.playing.every((name) => typeof name === 'string'),
  (s) => Number.isFinite(s.total),
  (s) => Number.isFinite(s.at),
  (s) => Array.isArray(s.entries) && s.entries.every(validEntry)
];

function validSnapshot(raw: unknown): raw is QueueSnapshot {
  const snap = (raw ?? {}) as Partial<QueueSnapshot>;
  return SNAPSHOT_CHECKS.every((check) => check(snap));
}

export function parseSnapshot(raw: unknown): QueueSnapshot | null {
  if (!validSnapshot(raw)) return null;
  const { open, degraded, total, random, playing, at, entries } = raw;
  return { open, degraded, total, random, playing, at, entries };
}

export function waitedSeconds(entry: Pick<QueueEntry, 'joinedAt'>, nowMs: number): number {
  return Math.max(0, Math.floor((nowMs - entry.joinedAt) / 1000));
}
