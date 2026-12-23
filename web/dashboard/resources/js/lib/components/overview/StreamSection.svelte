<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import Fact from '@bagel/ui/svelte/Fact.svelte';
  import FactList from '@bagel/ui/svelte/FactList.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import StatTile from '@bagel/ui/svelte/StatTile.svelte';
  import StatusDot from '@bagel/ui/svelte/StatusDot.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { formatCounterValue } from '@bagel/kit/validation';
  import ChatVolumeChart from './ChatVolumeChart.svelte';
  import {
    formatDuration,
    minutesSince,
    momentFace,
    streamLength,
    streamSpan,
    type StreamMeta,
    type StreamHistory,
    type StreamCounters,
    type ChatVolume
  } from '#lib/overview-live';

  const { t, locale } = getI18n();

  let {
    meta,
    history,
    counters,
    volume,
    now,
    stale = false,
    slim = false
  }: {
    meta: StreamMeta;
    history: StreamHistory;
    counters: StreamCounters;
    volume: ChatVolume;
    now: number;
    stale?: boolean;
    slim?: boolean;
  } = $props();

  const last = $derived(meta.ok && !meta.live ? history.recent[0] : undefined);
  const startedAt = $derived(meta.startedAt ?? history.currentStartedAt);
  const started = $derived.by(() => {
    const time = momentFace(startedAt, now, locale);
    if (!time) return '';
    return meta.viewers === null
      ? t('overview.streamStarted', { time })
      : t('overview.streamStartedAt', { time, n: meta.viewers.toLocaleString(locale) });
  });

  type Stat = { id: string; value: string; label: string };

  const stats = $derived.by<Stat[]>(() => {
    const from = last ?? (counters.ok ? counters : null);
    if (!from) return [];
    return [
      { id: 'messages', value: formatCounterValue(String(from.messages), locale), label: t('overview.statMessagesSeen') },
      { id: 'answered', value: formatCounterValue(String(from.answered), locale), label: t('overview.statAnswered') },
      { id: 'rewards', value: formatCounterValue(String(from.redemptions), locale), label: t('overview.statRewards') }
    ];
  });
</script>

<section class="ov-stream" aria-labelledby="ov-stream-h">
  <div class="ov-stream__grid">
    <div class="ov-stream__main">
      <Heading level={6} as="h2" variant="title" id="ov-stream-h">
        {meta.live ? meta.title || t('overview.thisStream') : t('overview.lastStream')}
      </Heading>
      {#if meta.live}
        <div class="ov-stream__meta">
          <span class="ov-stream__live">
            <StatusDot flat tone={stale ? 'warning' : 'success'} />
            {stale ? t('overview.feedReconnecting') : t('overview.streamLive')}{#if startedAt}&nbsp;· {formatDuration(minutesSince(startedAt, now))}{/if}
          </span>
          {#if started}<Text size="sm" tone="muted" as="span">{started}</Text>{/if}
        </div>
      {:else if last}
        <Text size="sm">{streamSpan(last, locale)}</Text>
        <Text size="sm" tone="muted">{t('overview.streamRan', { d: streamLength(last) })}</Text>
      {:else}
        <Text size="sm" tone="muted">
          {meta.ok && history.ok ? t('overview.streamNeverSeen') : t('overview.streamUnavailable')}
        </Text>
      {/if}
    </div>
    {#if !slim && (meta.live || last)}
      <div class="ov-stream__stats" class:stale={stale && !last}>
        {#each stats as s (s.id)}
          <StatTile inline static label={s.label} value={s.value} />
        {:else}
          <Text size="sm" tone="muted">{t('overview.countersUnavailable')}</Text>
        {/each}
      </div>
      <div class="ov-stream__plot">
        {#if meta.live}
          <ChatVolumeChart {now} {volume} />
        {:else if history.month.streams}
          <div class="ov-stream__month">
            <Text as="span" size="sm">{t('overview.streams.last30Days')}</Text>
            <FactList>
              <Fact fit term={t('overview.streams.count')}>{history.month.streams.toLocaleString(locale)}</Fact>
              <Fact fit term={t('overview.streams.timeLive')}>{formatDuration(history.month.minutes)}</Fact>
              <Fact fit term={t('overview.streams.messages')}>{history.month.messages.toLocaleString(locale)}</Fact>
              <Fact fit term={t('overview.streams.answered')}>{history.month.answered.toLocaleString(locale)}</Fact>
              <Fact fit term={t('overview.streams.rewards')}>{history.month.redemptions.toLocaleString(locale)}</Fact>
              <Fact fit term={t('overview.streams.points')}>{history.month.points.toLocaleString(locale)}</Fact>
            </FactList>
          </div>
        {/if}
      </div>
    {/if}
  </div>
</section>

<style>
  .ov-stream {
    border-bottom:1px solid rgba(var(--bb-white-rgb),.1);
    margin-bottom:calc(var(--overview-space) - 12px);
    padding-block:calc(var(--overview-space) + 8px);
    container-type:inline-size;
  }
  .ov-stream__grid {
    display:grid;
    grid-template-columns:minmax(0,1fr) auto minmax(0,32%);
    gap:clamp(28px,4cqw,60px);
    align-items:center;
  }
  .ov-stream__main {
    display:grid;
    gap:9px;
    min-width:0;
    overflow-wrap:anywhere;
  }
  .ov-stream__meta,.ov-stream__live,.ov-stream__stats {
    display:flex;
    align-items:center;
  }
  .ov-stream__meta {gap:6px 16px; flex-wrap:wrap}
  .ov-stream__live {gap:8px; font-size:14px; font-weight:550}
  .ov-stream__stats {gap:clamp(18px,2.5cqw,40px); align-items:flex-start}
  .ov-stream__stats.stale {opacity:.6}
  .ov-stream__plot {min-width:0}
  .ov-stream__month {display:grid; gap:10px; max-width:420px}
  @container (max-width:980px) {
    .ov-stream__grid {grid-template-columns:minmax(0,1fr) minmax(0,40%); gap:26px 36px}
    .ov-stream__stats {grid-area:2/1;justify-content:space-between;max-width:420px;gap:12px}
    .ov-stream__plot {grid-area:1/2/3}
  }
  @container (max-width:670px) {
    .ov-stream__grid {grid-template-columns:minmax(0,1fr);gap:28px}
    .ov-stream__plot {grid-area:auto}
  }
</style>
