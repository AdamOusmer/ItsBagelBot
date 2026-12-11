// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { UserStats } from '@bagel/kit';

export type Panel<T> = { value: T; ok: boolean };

export interface EnrollmentDayWire {
  date: string;
  count: number;
}

export interface EnrollmentWire {
  days: EnrollmentDayWire[];
  stats: UserStats;
}

export interface ServiceHealth {
  id: string;
  label: string;
  ok: boolean;
  ms: number;
  error?: string;
}

export interface FeedBoardEntry {
  id: string;
  name: string;
  count: string;
}

export interface FeedBoard {
  total: string;
  ranked: string;
  entries: FeedBoardEntry[];
}
