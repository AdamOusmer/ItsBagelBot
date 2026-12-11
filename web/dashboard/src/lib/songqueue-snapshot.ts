// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export const MAX_SONG_ROWS = 10;

export type SongRow = { title: string; artists: string; requester: string; joinedAt: number; href: string };

const SPOTIFY_TRACK = 'https://open.spotify.com/track/';
const SPOTIFY_TRACK_ID = /^[A-Za-z0-9]{22}$/;

export const spotifyTrackHref = (tid: string): string => (SPOTIFY_TRACK_ID.test(tid) ? SPOTIFY_TRACK + tid : '');

export type SongQueuePublicView = { open: boolean; current: SongRow | null; up: SongRow[]; total: number; degraded: boolean };

export type SongQueueSnapshot = SongQueuePublicView & { at: number };

export const degradedSongQueue = (): SongQueuePublicView => ({ open: false, current: null, up: [], total: 0, degraded: true });

export const songSnapshotOf = (view: SongQueuePublicView, at: number): SongQueueSnapshot => ({ ...view, at });

const TEXT_FIELDS = ['title', 'artists', 'requester'] as const;

const ROW_CHECKS: readonly ((row: Partial<SongRow>) => boolean)[] = [
  (r) => TEXT_FIELDS.every((field) => typeof r[field] === 'string'),
  (r) => Number.isFinite(r.joinedAt),
  (r) => typeof r.href === 'string' && spotifyTrackHref(r.href.slice(SPOTIFY_TRACK.length)) === r.href
];

function validRow(raw: unknown): raw is SongRow {
  const row = (raw ?? {}) as Partial<SongRow>;
  return ROW_CHECKS.every((check) => check(row));
}

const SNAPSHOT_CHECKS: readonly ((snap: Partial<SongQueueSnapshot>) => boolean)[] = [
  (s) => typeof s.open === 'boolean',
  (s) => typeof s.degraded === 'boolean',
  (s) => Number.isFinite(s.total),
  (s) => Number.isFinite(s.at),
  (s) => s.current === null || validRow(s.current),
  (s) => Array.isArray(s.up) && s.up.every(validRow)
];

function validSnapshot(raw: unknown): raw is SongQueueSnapshot {
  const snap = (raw ?? {}) as Partial<SongQueueSnapshot>;
  return SNAPSHOT_CHECKS.every((check) => check(snap));
}

export function parseSongSnapshot(raw: unknown): SongQueueSnapshot | null {
  if (!validSnapshot(raw)) return null;
  const { open, current, up, total, degraded, at } = raw;
  return { open, current, up, total, degraded, at };
}
