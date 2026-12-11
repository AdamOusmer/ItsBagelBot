// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { LoyaltyStanding } from '@bagel/kit';
import type { ComponentProps } from 'svelte';
import type TermsStep from '#lib/components/TermsStep.svelte';
import type { GiveawayWinner } from '#lib/channel-giveaway';
import type { QueueSnapshot } from '#lib/queue-snapshot';
import type { SongQueueSnapshot } from '#lib/songqueue-snapshot';

export type PublicCommand = {
  trigger: string;
  aliases: string[];
  response: string;
  perm: string;
  cooldown: number;
  userCooldown: number;
  liveOnly: boolean;
  uses: string;
};

export type ModuleDetail = {
  label: string;
  meta: string;
};

export type ModuleCommand = ModuleDetail & {
  perm: string;
  aliases: string[];
  cooldown: number;
  liveOnly: boolean;
};

export type PublicModule = {
  id: string;
  label: string;
  category: string;
  tagline: string;
  commands: ModuleCommand[];
  events: ModuleDetail[];
};

export interface PublicStats {
  messages_total: string;
  events_total: string;
  sampled_at?: number | null;
  msg_rate: number | null;
  event_rate: number | null;
  msg_rate_now: number | null;
  event_rate_now: number | null;
  degraded: boolean;
}

export interface ChannelTraffic {
  id: string;
  name: string;
  messages: string;
  events: string;
}

export interface FeedEntry {
  id: string;
  name: string;
  count: string;
}

export interface PublicBoards {
  channels: ChannelTraffic[];
  feed: { total: string; ranked: string; entries: FeedEntry[] };
  degraded: boolean;
}

export interface BoardRange {
  from: number;
  to: number;
  total: number;
}

export type CommandsPageData = {
  userId: string;
  channelName: string;
  creatorCode: string | null;
  commands: PublicCommand[];
  modules: PublicModule[];
  degraded: boolean;
};

export type LeaderboardPageData = {
  login: string;
  channelName: string;
  currencyName: string;
  podium: LoyaltyStanding[];
  frozen: { asOf: number } | null;
  query: string;
  page: number;
  pages: number;
  rows: LoyaltyStanding[];
  range: BoardRange;
  degraded: boolean;
  busy: boolean;
  commandsPage: boolean;
  showStandings: boolean;
  giveawayWinners: GiveawayWinner[];
  giveawayHistoryUnavailable: boolean;
};

export type ConsentPageData = {
  screen: 'terms' | 'emails' | 'improve';
  next: string;
  consent: Omit<ComponentProps<typeof TermsStep>, 'kicker' | 'locale' | 'action' | 'serverError' | 'instant'> | null;
  mailingAddress: string;
};

export type StatsPageData ={ stats: PublicStats; boards: PublicBoards };

export type QueuePageData = { login: string; channelName: string; snapshot: QueueSnapshot };

export type SongQueuePageData = { login: string; channelName: string; snapshot: SongQueueSnapshot };
