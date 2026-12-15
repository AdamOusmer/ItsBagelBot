<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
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
    clockFace,
    type StreamMeta,
    type StreamCounters,
    type ChatVolume
  } from '#lib/overview-live';

  const { t, locale } = getI18n();

  let {
    meta,
    counters,
    volume,
    now,
    stale = false,
    slim = false
  }: {
    meta: StreamMeta;
    counters: StreamCounters;
    volume: ChatVolume;
    now: number;
    stale?: boolean;
    slim?: boolean;
  } = $props();

  const elapsed = $derived(formatDuration(minutesSince(meta.startedAt, now)));
  const sinceEnd = $derived(formatDuration(minutesSince(meta.endedAt, now)));

  type Stat = { id: string; value: string; label: string };

  const stats = $derived.by<Stat[]>(() => [
    {
      id: 'messages',
      value: formatCounterValue(counters.messages, locale),
      label: t('overview.statMessagesSeen')
    },
    {
      id: 'answered',
      value: formatCounterValue(counters.answered, locale),
      label: t('overview.statAnswered')
    },
    {
      id: 'mod',
      value: formatCounterValue(counters.modActions, locale),
      label: t('overview.statModActions')
    }
  ]);
</script>

<section class="ov-stream" aria-labelledby="ov-stream-h">
  <div class="ov-stream__grid">
    <div class="ov-stream__main">
      <Heading level={6} as="h2" variant="title" id="ov-stream-h">
        {meta.ok && meta.live && meta.title ? meta.title : t('overview.thisStream')}
      </Heading>
      {#if !meta.ok}
        <Text size="sm" tone="muted">{t('overview.streamUnavailable')}</Text>
      {:else if !meta.known}
        <Text size="sm" tone="muted">{t('overview.streamNeverSeen')}</Text>
      {:else if meta.live}
        <div class="ov-stream__meta">
          <span class="ov-stream__live">
            <StatusDot flat tone={stale ? 'warning' : 'success'} />
            {stale ? t('overview.feedReconnecting') : t('overview.streamLive')} · {elapsed}
          </span>
          <Text size="sm" tone="muted" as="span">{t('overview.streamStartedAt', {
            time: clockFace(meta.startedAt, locale), n: meta.viewers.toLocaleString(locale)
          })}</Text>
        </div>
      {:else}
        <Text size="sm">{t('overview.streamOffline')} · {sinceEnd}</Text>
        <Text size="sm" tone="muted">{t('overview.streamLastRan', { d: formatDuration(meta.lastDurationMin) })}</Text>
        <Text size="sm" tone="muted">{t('overview.streamEndedAt', {
          time: clockFace(meta.endedAt, locale), n: meta.peakViewers.toLocaleString(locale)
        })}</Text>
      {/if}
    </div>
    {#if !slim}
      <div class="ov-stream__stats" class:stale>
        {#if counters.ok}
          {#each stats as s (s.id)}
            <StatTile inline static label={s.label} value={s.value} />
          {/each}
        {:else}
          <Text size="sm" tone="muted">{t('overview.countersUnavailable')}</Text>
        {/if}
      </div>
      <div class="ov-stream__plot">
        <ChatVolumeChart {now} {volume} />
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
  .ov-stream__stats {gap:clamp(18px,2.5cqw,40px)}
  .ov-stream__stats.stale {opacity:.6}
  .ov-stream__plot {min-width:0}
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
