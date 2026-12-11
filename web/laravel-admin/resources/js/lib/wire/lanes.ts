// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export type LaneCategory = 'system' | 'projection' | 'ephemeral';

export interface LaneView {
  stream: string;
  consumer: string;
  display: string;
  alias?: string;
  defaultDisplay?: string;
  subject: string;
  category: LaneCategory;
  ephemeral: boolean;
  orphan: boolean;
  pending: number;
  inFlight: string;
  rate: string;
  redelivered: number;
  delivered?: number;
  ratePerSecond?: number | null;
  ackPending?: number;
  maxAckPending?: number;
  waiting?: number;
  mode?: 'push' | 'pull';
  ackPolicy?: string;
  connection?: 'bound' | 'waiting' | 'unbound' | 'unknown';
}

export interface LanesResult {
  lanes: LaneView[];
  degraded: boolean;
  notice: string;
}
