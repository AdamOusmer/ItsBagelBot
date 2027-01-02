<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import ListToolbar from '@bagel/ui/svelte/ListToolbar.svelte';
  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import FilterTabs from '#lib/components/FilterTabs.svelte';
  import type { AccessFilter } from './staff-roles';

  let {
    search = $bindable(''),
    access = $bindable('all'),
    counts
  }: {
    search?: string;
    access?: AccessFilter;
    counts?: Record<AccessFilter, number>;
  } = $props();

  const { t, locale } = getI18n();
  const numberFormat = new Intl.NumberFormat(locale);

  const FILTERS = [
    { value: 'all', label: 'admin.staff.filterAll' },
    { value: 'active', label: 'admin.staff.activeChip' },
    { value: 'inactive', label: 'admin.staff.inactiveChip' }
  ] as const;

  const filterOptions = $derived(FILTERS.map(({ value, label }) => ({
    value,
    label: t(label),
    count: counts ? numberFormat.format(counts[value]) : ''
  })));
</script>

<ListToolbar>
  {#snippet searchField()}
    <SearchInput
      fill
      id="staff-search"
      bind:value={search}
      placeholder={t('admin.staff.search')}
      clearLabel={t('common.searchClear')}
      aria-label={t('admin.staff.search')}
    />
  {/snippet}
  <FilterTabs
    options={filterOptions}
    bind:value={() => access, (value) => (access = value as AccessFilter)}
    label={t('admin.staff.activeLabel')}
    disabled={!counts}
    countWidth="3ch"
  />
</ListToolbar>
