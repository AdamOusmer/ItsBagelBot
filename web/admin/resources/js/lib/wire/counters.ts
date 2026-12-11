// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export interface BotCounter {
  name: string;
  scope: string;
  value: string;
}

export type BotCountersBundle = { counters: BotCounter[]; degraded: boolean };

export type CounterAction = { ok: boolean; error?: string; counter?: BotCounter };
