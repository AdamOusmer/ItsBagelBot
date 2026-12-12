// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { ComponentProps } from 'svelte';
import type TermsStep from '#lib/components/TermsStep.svelte';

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

export type ConsentPageData = {
  screen: 'terms' | 'emails' | 'improve';
  next: string;
  consent: Omit<ComponentProps<typeof TermsStep>, 'kicker' | 'locale' | 'action' | 'serverError' | 'instant'> | null;
};
