// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export interface FreezeStamp {
  id: string;
  asOf: number;
  expiresAt: number;
}

export type FreezeView = Omit<FreezeStamp, 'id'>;

export interface RaffleStatus {
  accrual_health: 'healthy' | 'starting' | 'offline' | 'stalled';
  unpaid?: string[];
}
