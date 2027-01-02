<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import StatRow from '@bagel/ui/svelte/StatRow.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { Fact } from '#lib/analytics-page';
  import AnalyticsFacts from './AnalyticsFacts.svelte';
  import AnalyticsPanel from './AnalyticsPanel.svelte';

  let { id, items, height = '5rem', list = false }: { id: string; items?: Fact[]; height?: string; list?: boolean } = $props();
  const { t } = getI18n();
  const stats = $derived(items?.map((fact) => ({ label: t(`admin.analytics.fact.${fact.key}`), value: fact.value })) ?? []);
</script>

<AnalyticsPanel {id} {height} loading={!items} empty={items?.length === 0}>
  {#if list && items}
    <AnalyticsFacts {items} />
  {:else}
    <StatRow bare even columns={3} {stats} />
  {/if}
</AnalyticsPanel>
