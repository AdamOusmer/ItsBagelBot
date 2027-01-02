<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { getI18n } from '@bagel/kit/i18n/context';
  import ListToolbar from '@bagel/ui/svelte/ListToolbar.svelte';
  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import FilterTabs from '#lib/components/FilterTabs.svelte';
  import type { LaneCategory } from '#lib/wire/lanes';
  import type { filterLanes, PipelineStageFilter, PipelineTrafficFilter } from './lane-pipeline';

  let {
    filtered,
    ready,
    search = $bindable(),
    stage = $bindable(),
    traffic = $bindable(),
    category = $bindable()
  }: {
    filtered: ReturnType<typeof filterLanes>;
    ready: boolean;
    search: string;
    stage: PipelineStageFilter;
    traffic: PipelineTrafficFilter;
    category: LaneCategory | 'all';
  } = $props();

  const { t, locale } = getI18n();
  const nf = new Intl.NumberFormat(locale);

  const STAGE = {
    all: 'admin.lanes.pipelineAll',
    twitch: 'admin.lanes.pipelineTwitch',
    ingress: 'admin.lanes.pipelineIngress',
    outgress: 'admin.lanes.pipelineOutgress',
    system: 'admin.lanes.pipelineSystem'
  } as const;
  const TRAFFIC = {
    all: 'admin.lanes.trafficAll',
    stream: 'admin.lanes.trafficStream',
    standard: 'admin.lanes.trafficStandard',
    premium: 'admin.lanes.trafficPremium'
  } as const;
  const CATEGORY = {
    all: 'admin.lanes.categoryAll',
    system: 'admin.lanes.categorySystem',
    projection: 'admin.lanes.categoryProjection',
    ephemeral: 'admin.lanes.categoryEphemeral'
  } as const;

  function counted<Value extends string>(labels: Record<Value, string>, counts: Record<Value, number>) {
    return (Object.keys(labels) as Value[]).map((value) => ({
      value,
      label: ready ? `${t(labels[value])} (${nf.format(counts[value])})` : t(labels[value])
    }));
  }

  const stageOptions = $derived((Object.keys(STAGE) as PipelineStageFilter[]).map((value) => ({
    value,
    label: t(STAGE[value]),
    count: ready ? nf.format(filtered.stageCounts[value]) : '\u00a0'
  })));
  const trafficOptions = $derived(counted(TRAFFIC, filtered.trafficCounts));
  const categoryOptions = $derived(counted(CATEGORY, filtered.categoryCounts));
</script>

<ListToolbar>
  {#snippet searchField()}
    <SearchInput
      id="lane-search"
      fill
      bind:value={search}
      placeholder={t('admin.lanes.searchPlaceholder')}
      aria-label={t('admin.lanes.searchPlaceholder')}
    />
  {/snippet}
  {#snippet filters()}
    <Select
      fill
      options={trafficOptions}
      bind:value={() => traffic, (value) => (traffic = value as PipelineTrafficFilter)}
      label={t('admin.lanes.trafficFilter')}
      aria-label={t('admin.lanes.trafficFilter')}
    />
    <Select
      fill
      options={categoryOptions}
      bind:value={() => category, (value) => (category = value as LaneCategory | 'all')}
      label={t('admin.lanes.categoryFilter')}
      aria-label={t('admin.lanes.categoryFilter')}
    />
  {/snippet}
  <FilterTabs
    label={t('admin.lanes.pipelineFilter')}
    options={stageOptions}
    bind:value={() => stage, (value) => (stage = value as PipelineStageFilter)}
    countWidth="6ch"
  />
</ListToolbar>
