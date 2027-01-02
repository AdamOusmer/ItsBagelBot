// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { MessageKey, ShardSnapshot } from '@bagel/kit';
import type { AttentionIssue } from '@bagel/ui/svelte/AttentionList.svelte';
import type { GiveawayAlertWire } from '#lib/wire/giveaways';
import type { Panel, ServiceHealth } from '#lib/wire/overview';
import type { TrialSnapshot } from '#lib/wire/trials';
import { failedTrials, shardReading } from './system-status.ts';

export type AwardAlert = GiveawayAlertWire & { campaignId?: string };

export type SystemReads = {
  bot?: Panel<boolean>;
  services?: Panel<ServiceHealth[]>;
  shards?: Panel<ShardSnapshot>;
  trials?: Panel<TrialSnapshot>;
  awards?: Panel<AwardAlert[]>;
};

type Translate = (key: MessageKey, params?: Record<string, string | number>) => string;
type Issue = AttentionIssue | null;

function loaded<T>(panel: Panel<T> | undefined): T | undefined {
  return panel?.ok ? panel.value : undefined;
}

function counted(kind: 'shards' | 'trials' | 'awards', { count, href }: { count: number; href: string }, t: Translate): Issue {
  if (count < 1) return null;
  return {
    id: kind,
    text: t(`admin.overview.attention.${kind}`, { count }),
    cta: t(`admin.overview.attention.${kind}Cta`),
    href
  };
}

function botIssue(reads: SystemReads, t: Translate): Issue {
  if (loaded(reads.bot) !== false) return null;
  return {
    id: 'bot',
    text: t('admin.overview.attention.bot'),
    cta: t('admin.overview.attention.botCta'),
    href: '/settings#bot'
  };
}

function serviceIssue(reads: SystemReads, t: Translate): Issue {
  const down = loaded(reads.services)?.filter((probe) => !probe.ok) ?? [];
  if (!down.length) return null;
  return {
    id: 'services',
    text: t('admin.overview.attention.services', { names: down.map((probe) => probe.label).join(', ') }),
    cta: t('admin.overview.attention.servicesCta'),
    href: '#services'
  };
}

function missingShards(reads: SystemReads): number {
  const snapshot = loaded(reads.shards);
  if (!snapshot) return 0;
  const { good, total } = shardReading(snapshot);
  return total - good;
}

function awardsHref(alerts: readonly AwardAlert[]): string {
  const campaigns = new Set(alerts.map((alert) => alert.campaignId));
  const [only] = campaigns;
  return campaigns.size === 1 && only ? `/giveaways/${encodeURIComponent(only)}` : '/giveaways';
}

export function systemIssues(reads: SystemReads, t: Translate): AttentionIssue[] {
  const trials = loaded(reads.trials);
  const awards = loaded(reads.awards) ?? [];
  const issues = [
    botIssue(reads, t),
    serviceIssue(reads, t),
    counted('shards', { count: missingShards(reads), href: '/shards' }, t),
    counted('trials', { count: trials ? failedTrials(trials) : 0, href: '/trials' }, t),
    counted('awards', { count: awards.length, href: awardsHref(awards) }, t)
  ];
  return issues.filter((issue) => issue !== null);
}
