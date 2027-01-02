<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import Skeleton from '@bagel/ui/svelte/Skeleton.svelte';
  import StatRow, { type Stat } from '@bagel/ui/svelte/StatRow.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { Kpi } from '#lib/analytics-page';

  let { metrics, degraded, empty }: { metrics?: Kpi[]; degraded?: boolean; empty?: boolean } = $props();
  const { t } = getI18n();

  function stat(metric: Kpi): Stat {
    return {
      label: t(`admin.analytics.kpi.${metric.key}`),
      value: metric.value,
      unit: metric.unit ? t(metric.unit.key, metric.unit.params) : undefined,
      note: t(metric.delta.key, metric.delta.params)
    };
  }

  const stats = $derived(metrics?.map(stat));
</script>

<div class="overview" aria-live="polite" aria-busy={!stats}>
  {#if degraded}
    <AlertBanner>{t('admin.analytics.degraded')}</AlertBanner>
  {:else if empty}
    <EmptyState title={t('admin.analytics.empty')} />
  {:else if stats}
    <StatRow even columns={4} {stats} />
  {:else}
    <Skeleton variant="block" height="13.5rem" />
  {/if}
</div>

<style>
  .overview { min-block-size: 13.5rem; }
</style>
