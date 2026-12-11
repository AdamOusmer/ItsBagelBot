// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export interface FeedRecord {
  at: string;
  subject: string;
  label: string;
  tone: 'up' | 'down' | 'neutral';
  payload: string;
}

export type FeedEvent = FeedRecord & { id: number };
