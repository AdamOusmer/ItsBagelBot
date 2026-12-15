<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { replaceState } from '$app/navigation';
  import { page } from '$app/state';
  import Section from '@bagel/ui/svelte/Section.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import StatTile from '@bagel/ui/svelte/StatTile.svelte';
  import AreaSeries from '@bagel/ui/svelte/AreaSeries.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import Skeleton from '@bagel/ui/svelte/Skeleton.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { EnrollmentWire } from '#lib/wire/overview';
  import {
    DEFAULT_ENROLLMENT_WINDOW,
    ENROLLMENT_WINDOWS,
    parseEnrollmentWindow,
    type EnrollmentWindow
  } from '#lib/enrollment-window';

  type EnrollmentRead = Promise<{ value: EnrollmentWire; ok: boolean }>;
  type WindowRead = {
    source: EnrollmentRead;
    days: EnrollmentWindow;
    result: Promise<EnrollmentWire | null>;
  };

  let { enrollment, days }: { enrollment: EnrollmentRead; days: EnrollmentWindow } = $props();

  const { t, locale } = getI18n();
  const CHART_HEIGHT = 162;
  const dayLabel = new Intl.DateTimeFormat(locale, { month: 'short', day: 'numeric', timeZone: 'UTC' });
  const numbers = new Intl.NumberFormat(locale);

  function chartLabel(date: string) {
    const timestamp = Date.parse(date);
    return Number.isFinite(timestamp) ? dayLabel.format(timestamp) : date;
  }

  const WINDOW_LABEL = {
    7: 'admin.overview.window7',
    30: 'admin.overview.window30',
    90: 'admin.overview.window90'
  } as const;

  const options = ENROLLMENT_WINDOWS.map((window) => ({
    value: String(window),
    label: t(WINDOW_LABEL[window])
  }));

  let request = $state.raw<WindowRead | null>(null);
  const initial = $derived(enrollment.then(({ value, ok }) => ok ? value : null, () => null));
  const selected = $derived(request?.source === enrollment ? request : { days, result: initial });

  async function readWindow(next: EnrollmentWindow): Promise<EnrollmentWire | null> {
    try {
      const response = await fetch(`/overview/enrollment?days=${next}`);
      return response.ok ? await response.json() : null;
    } catch {
      return null;
    }
  }

  function selectWindow(raw: string) {
    const next = parseEnrollmentWindow(raw);
    if (next === selected.days) return;
    request = { source: enrollment, days: next, result: readWindow(next) };

    const url = new URL(location.href);
    if (next === DEFAULT_ENROLLMENT_WINDOW) url.searchParams.delete('days');
    else url.searchParams.set('days', String(next));
    if (url.href !== location.href) void replaceState(url, page.state);
  }
</script>

{#snippet metrics(values: readonly number[] | undefined)}
  {@const today = values?.at(-1)}
  {@const week = today === undefined ? undefined : values?.slice(-7).reduce((sum, count) => sum + count, 0)}
  <div class="metrics">
    {#each [
      { label: t('admin.overview.statToday'), delta: t('admin.overview.statTodayDelta'), value: today },
      { label: t('admin.overview.statWeek'), delta: t('admin.overview.statWeekDelta'), value: week }
    ] as metric (metric.label)}
      {#if values === undefined}
        <Skeleton variant="block" height="100%" />
      {:else}
        <StatTile
          label={metric.label}
          value={metric.value?.toLocaleString(locale) ?? '–'}
          delta={metric.delta}
          fitCopy
          flat
          inline
          static
        />
      {/if}
    {/each}
  </div>
{/snippet}

<Section size="flush">
  <CardHead title={t('admin.overview.enrollmentTitle')} headingLevel={2} variant="list">
    {#snippet actions()}
      <div class="window-picker">
        <SegmentedControl
          even
          plain
          {options}
          label={t('admin.overview.enrollmentWindow')}
          bind:value={() => String(selected.days), selectWindow}
        />
      </div>
    {/snippet}
  </CardHead>

  <div class="enrollment-body" style:--chart-height={`${CHART_HEIGHT}px`}>
    {#await selected.result}
      {@render metrics(undefined)}
      <div class="chart" role="status" aria-label={t('common.loading')} aria-busy="true">
        <Skeleton variant="block" height="100%" />
      </div>
    {:then series}
      {@const values = series?.days.map((day) => day.count) ?? []}
      {@render metrics(values)}
      <div class="chart">
        {#if !series}
          <EmptyState title={t('admin.overview.enrollmentUnavailable')} role="status" />
        {:else if values.length < 2}
          <EmptyState title={t('admin.overview.enrollmentEmpty')} role="status" />
        {:else}
          {@const labels = series.days.map((day) => chartLabel(day.date))}
          <AreaSeries
            {labels}
            formatValue={numbers.format}
            {values}
            height={CHART_HEIGHT}
            label={t('admin.overview.enrollmentChart', { days: String(selected.days) })}
          />
          <div class="axis" aria-hidden="true">
            <span>{labels[0]}</span>
            <span>{labels.at(-1)}</span>
          </div>
        {/if}
      </div>
    {/await}
  </div>
</Section>

<style>
  .window-picker {
    inline-size: min(100%, 15rem);
  }

  .enrollment-body {
    margin-block-start: var(--bb-space-4);
  }

  .chart {
    position: relative;
    display: grid;
    align-items: center;
    block-size: var(--chart-height);
    margin-block-start: var(--bb-space-3);
  }

  .axis {
    position: absolute;
    inset: auto 0 0;
    display: flex;
    justify-content: space-between;
    font-size: var(--bb-text-xs);
    color: var(--bb-muted);
    pointer-events: none;
  }

  .metrics {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--bb-space-4);
    min-block-size: 4.75rem;
  }
</style>
