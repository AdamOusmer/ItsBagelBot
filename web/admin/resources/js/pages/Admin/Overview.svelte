<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { onMount } from 'svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import OverviewGrid from '@bagel/ui/svelte/OverviewGrid.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import Skeleton from '@bagel/ui/svelte/Skeleton.svelte';
  import StatRow, { type Stat } from '@bagel/ui/svelte/StatRow.svelte';
  import DashboardSunset from '@bagel/ui/drawings/DashboardSunset.svelte';
  import AttentionList from '@bagel/ui/svelte/AttentionList.svelte';
  import StatusStrip from '@bagel/ui/svelte/StatusStrip.svelte';
  import type { UserStats } from '@bagel/kit';
  import { greetingKey } from '@bagel/kit/greeting';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { deferred } from '@bagel/kit/inertia';
  import AuditPeek from '#lib/components/overview/AuditPeek.svelte';
  import EnrollmentPanel from '#lib/components/overview/EnrollmentPanel.svelte';
  import FeedPanel from '#lib/components/overview/FeedPanel.svelte';
  import SystemPanel, { type SystemRow } from '#lib/components/overview/SystemPanel.svelte';
  import UserLookup from '#lib/components/overview/UserLookup.svelte';
  import { getLiveCount } from '#lib/live-count-context';
  import { applyStreamed } from '#lib/streamed-load';
  import { systemIssues, type SystemReads } from '#lib/system-issues';
  import { SYSTEM_TONE, readingTone, shardReading, systemState, trialReading } from '#lib/system-status';
  import type { AuditEntry } from '#lib/wire/audit';
  import type { EnrollmentWire, FeedBoard, Panel } from '#lib/wire/overview';

  let data = $props();

  const { t, locale } = getI18n();
  const format = new Intl.NumberFormat(locale).format;
  const liveCounter = getLiveCount();

  const NOW_TICK_MS = 60_000;
  let hour = $state(new Date().getHours());
  onMount(() => {
    const id = setInterval(() => (hour = new Date().getHours()), NOW_TICK_MS);
    return () => clearInterval(id);
  });

  let accounts = $state.raw<Panel<UserStats>>();
  let enrollment = $state.raw<Panel<EnrollmentWire>>();
  let reads = $state.raw<SystemReads>({});

  $effect(() => applyStreamed(deferred<Panel<UserStats>>(data.accountStats), (read) => { accounts = read; }));
  $effect(() => applyStreamed(deferred<Panel<EnrollmentWire>>(data.enrollment), (read) => { enrollment = read; }));

  const PROPS = { bot: 'bot', services: 'health', shards: 'fleet', trials: 'trials', awards: 'giveawayAlerts' } as const;
  const visible = $derived<(keyof SystemReads)[]>([
    ...(data.canLinkBot ? ['bot' as const] : []),
    'services',
    'shards',
    ...(data.canViewTrials ? ['trials' as const] : []),
    ...(data.canViewGiveaways ? ['awards' as const] : [])
  ]);

  $effect(() => {
    for (const key of visible) {
      applyStreamed(deferred(data[PROPS[key]]), (read) => { reads = { ...reads, [key]: read }; });
    }
  });

  const issues = $derived(systemIssues(reads, t));
  const status = $derived(systemState(visible.map((key) => reads[key]), issues.length));

  const unavailable = $derived(t('admin.overview.kpi.unavailable'));

  function accountStat(label: string, pick: (stats: UserStats) => { count: number; note: string }): Stat {
    if (!accounts) return { label, value: undefined, note: '' };
    if (!accounts.ok) return { label, value: '–', note: unavailable };
    const { count, note } = pick(accounts.value);
    return { label, value: format(count), note };
  }

  const liveStat = $derived.by<Stat>(() => {
    const count = liveCounter.value;
    const label = t('admin.overview.kpi.live');
    return count === null ? { label, value: '–', note: '' } : { label, value: format(count), href: '/users?live=1', note: '' };
  });

  const signupStat = $derived.by<Stat>(() => {
    const label = t('admin.overview.kpi.week');
    if (!enrollment) return { label, value: undefined, note: '' };
    const days = enrollment.value.days.map((day) => day.count);
    if (!enrollment.ok || !days.length) return { label, value: '–', note: unavailable };
    return {
      label,
      value: format(days.slice(-7).reduce((sum, count) => sum + count, 0)),
      note: t('admin.overview.kpi.today', { count: format(days.at(-1) ?? 0) })
    };
  });

  const stats = $derived<Stat[]>([
    accountStat(t('admin.overview.kpi.accounts'), (read) => ({
      count: read.total_users,
      note: t('admin.overview.kpi.active', { count: format(read.active_users) })
    })),
    liveStat,
    signupStat,
    accountStat(t('admin.overview.kpi.premium'), (read) => ({
      count: read.paid_users + read.vip_users,
      note: t('admin.overview.kpi.premiumSplit', { paid: format(read.paid_users), vip: format(read.vip_users) })
    }))
  ]);

  const shardRow = $derived.by<SystemRow>(() => {
    const reading = reads.shards && shardReading(reads.shards.value);
    return {
      id: 'shards',
      href: '/shards',
      label: t('adminNav.shards'),
      tone: readingTone(reads.shards, reading),
      summary: reading && (reads.shards?.ok ? t('admin.overview.system.connected', { count: reading.good, total: reading.total }) : unavailable)
    };
  });

  function trialSummary(): string | undefined {
    if (!reads.trials) return undefined;
    if (!reads.trials.ok) return unavailable;
    const { good, total } = trialReading(reads.trials.value);
    return total ? t('admin.overview.system.receiving', { count: good, total }) : t('admin.overview.system.trialsNone');
  }

  const trialRow = $derived<SystemRow>({
    id: 'trials',
    href: '/trials',
    label: t('adminNav.trials'),
    tone: readingTone(reads.trials, reads.trials && trialReading(reads.trials.value)),
    summary: trialSummary()
  });

  function botSummary(): string | undefined {
    if (!reads.bot) return undefined;
    if (!reads.bot.ok) return unavailable;
    return reads.bot.value ? t('admin.overview.system.botOn') : t('admin.overview.system.botOff');
  }

  const botRow = $derived<SystemRow>({
    id: 'bot',
    href: '/settings#bot',
    label: t('admin.overview.system.bot'),
    tone: readingTone(reads.bot, { good: Number(reads.bot?.value ?? false), total: 1 }),
    summary: botSummary()
  });

  const systemRows = $derived([
    ...(data.canLinkBot ? [botRow] : []),
    shardRow,
    ...(data.canViewTrials ? [trialRow] : [])
  ]);
</script>

<section class="screen active overview">
  <div class="sunset">
    <DashboardSunset />
    <div class="welcome">
      <PageHead compact style="margin-bottom: 0">{t(greetingKey(hour))}, <em class="nr-mask">{data.displayName}</em></PageHead>
      <UserLookup />
    </div>
    <StatusStrip
      label={t('admin.overview.status.label')}
      title={status === 'checking' ? undefined : t(`admin.overview.status.${status}`)}
      loadingText={t('admin.overview.status.checking')}
      tone={SYSTEM_TONE[status]}
    >
      {#if data.canNotify}
        <ButtonLink variant="secondary" href="/notifications#compose">
          <Icon name="bell" size={14} />
          {t('admin.overview.notify')}
        </ButtonLink>
      {/if}
    </StatusStrip>
  </div>

  <AttentionList bare heading={t('admin.overview.attention.title')} {issues} style="padding-block-start: var(--bb-space-5)" />

  <StatRow even {stats} />

  <OverviewGrid style="--ov-gap: var(--overview-space); column-gap: clamp(40px, 5vw, 80px); margin-block-start: var(--bb-space-5)">
    {#snippet main()}
      <EnrollmentPanel enrollment={deferred(data.enrollment)} days={data.days} />
      {#if data.canReadAudit}
        {#await deferred<Panel<AuditEntry[]>>(data.audit)}
          <Skeleton variant="block" height="22rem" />
        {:then audit}
          <AuditPeek entries={audit.value} ok={audit.ok} />
        {/await}
      {/if}
    {/snippet}

    {#snippet side()}
      <SystemPanel rows={systemRows} services={reads.services} />
      {#await deferred<Panel<FeedBoard>>(data.feed)}
        <Skeleton variant="block" height="22rem" />
      {:then feed}
        <FeedPanel board={feed.value} ok={feed.ok} />
      {/await}
    {/snippet}
  </OverviewGrid>
</section>

<style>
  .overview { --overview-space: clamp(32px, 3.25vw, 52px); }
  .sunset { position: relative; isolation: isolate; }
  .welcome {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    justify-content: center;
    gap: var(--bb-space-4);
    inline-size: 58%;
    min-block-size: clamp(168px, 20vh, 222px);
  }
  @media (max-width: 1000px) {
    .welcome { inline-size: 66%; }
  }
  @media (max-width: 760px) {
    .welcome {
      justify-content: flex-start;
      inline-size: 100%;
      min-block-size: 196px;
      padding-block-start: 8px;
    }
  }
</style>
