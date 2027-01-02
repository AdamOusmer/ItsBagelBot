<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { replaceState } from '$app/navigation';
  import { page } from '$app/state';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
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
  const CHART_HEIGHT = 208;
  const dayLabel = new Intl.DateTimeFormat(locale, { month: 'short', day: 'numeric', timeZone: 'UTC' });
  const numbers = new Intl.NumberFormat(locale);

  function chartLabel(date: string) {
    const timestamp = Date.parse(date);
    return Number.isFinite(timestamp) ? dayLabel.format(timestamp) : date;
  }

  const WINDOW_LABEL = {
    7: 'admin.overview.signups.window7',
    30: 'admin.overview.signups.window30',
    90: 'admin.overview.signups.window90'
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

<section aria-labelledby="overview-signups">
  <CardHead title={t('admin.overview.signups.title')} headingLevel={2} headingId="overview-signups" variant="list">
    {#snippet actions()}
      <div class="window-picker">
        <SegmentedControl
          even
          plain
          {options}
          label={t('admin.overview.signups.window')}
          bind:value={() => String(selected.days), selectWindow}
        />
      </div>
    {/snippet}
  </CardHead>

  <div style:--chart-height={`${CHART_HEIGHT}px`}>
    {#await selected.result}
      <div class="chart" role="status" aria-label={t('common.loading')} aria-busy="true">
        <Skeleton variant="block" height="100%" />
      </div>
    {:then series}
      {@const values = series?.days.map((day) => day.count) ?? []}
      <div class="chart">
        {#if !series}
          <EmptyState title={t('admin.overview.signups.unavailable')} role="status" />
        {:else if values.length < 2}
          <EmptyState title={t('admin.overview.signups.empty')} role="status" />
        {:else}
          {@const labels = series.days.map((day) => chartLabel(day.date))}
          <AreaSeries
            {labels}
            formatValue={numbers.format}
            {values}
            height={CHART_HEIGHT}
            label={t('admin.overview.signups.chart', { days: String(selected.days) })}
          />
          <div class="axis" aria-hidden="true">
            <span>{labels[0]}</span>
            <span>{labels.at(-1)}</span>
          </div>
        {/if}
      </div>
    {/await}
  </div>
</section>

<style>
  .window-picker {
    inline-size: min(100%, 15rem);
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
</style>
