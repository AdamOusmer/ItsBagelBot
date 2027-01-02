// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export interface QueueProgress {
  positionMs: number;
  durationMs: number;
  playing: boolean;
}

export interface QueueRow {
  requestId: string;
  delivery: 'waiting' | 'checking' | 'sent' | 'review' | '';
  tid: string;
  title: string;
  artists: string;
  requester: string;
  requesterId: string;
}

export interface SongRules {
  maxPerArtist: number | null;
  maxMinutes: number | null;
  refuseExplicit: boolean;
  refuseDuplicates: boolean;
}

export type SongBlockKind = 'track' | 'artist' | 'album';

export interface SongBlock {
  k: SongBlockKind;
  id: string;
  n: string;
}

export interface SongMatch extends SongBlock {
  detail: string;
}

export interface BannedViewer {
  id: string;
  n: string;
}

export type SongListEdit =
  | { action: 'block' | 'unblock'; entries: SongBlock[] }
  | { action: 'ban' | 'unban'; entries: BannedViewer[] };

export interface QueueView {
  current: QueueRow | null;
  up: QueueRow[];
  progress?: QueueProgress;
}
