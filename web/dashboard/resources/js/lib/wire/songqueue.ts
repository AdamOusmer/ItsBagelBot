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
}

export interface QueueView {
  current: QueueRow | null;
  up: QueueRow[];
  progress?: QueueProgress;
}
