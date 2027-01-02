// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export type QueueRole = 'follower' | 'sub' | 'vip' | 'mod';

export interface QueuePlayer {
  id: string;
  login: string;
  name: string;
  note: string;
  role: QueueRole | '';
  guest: boolean;
  joinedAt: number;
  games: number;
  boost: number;
  wait: number | null;
}

export interface QueueLine {
  open: boolean;
  closesAt: number;
  calledAt: number;
  access: string;
  total: number;
  playing: QueuePlayer[];
  waiting: QueuePlayer[];
  degraded: boolean;
  at: number;
}

export interface QueueReward {
  id: string;
  title: string;
  cost: number;
  color: string;
  cooldown: number;
}

export interface BlockedViewer {
  id: string;
  n: string;
}

export interface PageData {
  enabled: boolean;
  revision: number;
  config: Record<string, string>;
  blocked: BlockedViewer[];
  degraded: boolean;
  line: QueueLine;
  reward: QueueReward | null;
  login: string;
  delegateLogin?: string;
}

export type LineCommand = 'open' | 'close' | 'next' | 'rotate' | 'pick' | 'add' | 'remove' | 'move' | 'shuffle' | 'clear';
