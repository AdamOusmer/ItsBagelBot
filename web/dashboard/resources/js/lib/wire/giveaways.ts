// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { GiveawayConfig, GiveawayRound, GiveawayWinner } from '#lib/channel-giveaway';

export interface LiveGiveaways {
  rounds: GiveawayRound[];
  degraded: boolean;
}

export interface PageData {
  enabled: boolean;
  revision: number;
  config: GiveawayConfig;
  disabledTriggers: string;
  degraded: boolean;
  serverNow: number;
  live: LiveGiveaways;
  history: { page: number; winners: GiveawayWinner[]; more: boolean; degraded: boolean };
}

export type ActionData = { ok: false; error: string } | null | undefined;
