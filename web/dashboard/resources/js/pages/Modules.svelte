<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { onMount, untrack } from 'svelte';
  import { isShortcut } from '@bagel/ui/lib/hotkeys';
  import { reconcileModuleToggles } from '#lib/module-toggle';
  import { hydrateModules } from '#lib/module-states';
  import { reseedOnChange } from '#lib/client-actions.svelte';
  import { page } from '$app/state';
  import { replaceState } from '$app/navigation';
  import type { SubmitFunction } from '$app/forms';
  import Kbd from '@bagel/ui/svelte/Kbd.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import {
    getI18n,
    filterModuleIndex,
    groupModulesByCategory,
    readModuleIndexQuery,
    writeModuleIndexQuery,
    MODULE_CATEGORY_I18N,
    categoryAnchorId,
    tModuleLabel,
    tModuleTagline,
    tModuleDescription,
    actionPayload,
    type ActionOk,
    type ModuleState
  } from '@bagel/kit';
  import type { SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
  import CategoryArt from '#lib/components/modules/CategoryArt.svelte';
  import ModuleIndexRow from '#lib/components/modules/ModuleIndexRow.svelte';
  import type { ModulesPageData } from '#lib/wire/modules';

  let data: ModulesPageData = $props();

  const { t } = getI18n();

  // svelte-ignore state_referenced_locally
  let items = $state<ModuleState[]>(hydrateModules(data.modules ?? []));
  const pendingToggles = new Map<string, boolean>();
  reseedOnChange(() => data.modules, (next) => {
    items = reconcileModuleToggles(hydrateModules(next ?? []), untrack(() => items), pendingToggles);
  });

  // svelte-ignore state_referenced_locally
  const initial = readModuleIndexQuery(
    new URLSearchParams(page.url.search),
    [...new Set(items.map((m) => m.def.category))]
  );

  let searchQuery = $state(initial.q);
  let statusFilter = $state<'all' | 'on'>(initial.status === 'on' ? 'on' : 'all');
  const statusOptions = $derived([
    { value: 'all', label: t('modules.filterAll') },
    { value: 'on', label: t('modules.filterOn') }
  ]);
  const seededOn = $derived(new Set((data.modules ?? []).filter((m) => m.enabled).map((m) => m.id)));

  const filtered = $derived(
    filterModuleIndex(items, { q: searchQuery, category: '', status: 'all' }, (def) =>
      [tModuleLabel(t, def), tModuleTagline(t, def), tModuleDescription(t, def)].join('\n')
    ).filter((m) => statusFilter === 'all' || seededOn.has(m.def.id))
  );
  const groups = $derived(groupModulesByCategory(filtered));

  function catLabel(name: string): string {
    const keys = MODULE_CATEGORY_I18N[name];
    return keys ? t(keys.label) : name;
  }

  const groupActive = (modules: ModuleState[]): number => modules.filter((m) => m.enabled).length;

  function clearSearch() {
    searchQuery = '';
    statusFilter = 'all';
  }

  let urlReady = $state(false);
  onMount(() => {
    urlReady = true;
  });
  $effect(() => {
    if (!urlReady) return;
    const url = new URL(page.url.href);
    writeModuleIndexQuery(url, { q: searchQuery, category: '', status: statusFilter });
    const next = url.pathname + url.search;
    if (next !== page.url.pathname + page.url.search) replaceState(url, {});
  });

  let modStatus = $state<Record<string, SaveState>>({});
  const timers = new Map<string, ReturnType<typeof setTimeout>[]>();
  function setStatus(id: string, s: SaveState) {
    for (const tm of timers.get(id) ?? []) clearTimeout(tm);
    timers.delete(id);
    modStatus = { ...modStatus, [id]: s };
  }
  function ackSaved(id: string) {
    setStatus(id, 'saved');
    timers.set(id, [
      setTimeout(() => (modStatus = { ...modStatus, [id]: 'live' }), 2500),
      setTimeout(() => (modStatus = { ...modStatus, [id]: 'idle' }), 7000)
    ]);
  }

  const confirmedToggles = new Map<string, boolean>();
  const latestToggle = new Map<string, number>();
  let toggleSeq = 0;

  function patchRow(id: string, patch: Partial<ModuleState>) {
    items = items.map((x) => (x.def.id === id ? { ...x, ...patch } : x));
  }

  function toggleFailed(m: ModuleState) {
    setStatus(m.def.id, 'error');
    timers.set(m.def.id, [setTimeout(() => (modStatus = { ...modStatus, [m.def.id]: 'idle' }), 4000)]);
    toast('danger', t('modules.couldNotToggle', { label: tModuleLabel(t, m.def) }));
  }

  const toggleSubmit: SubmitFunction = ({ formData, cancel }) => {
    const id = String(formData.get('name') ?? '');
    const m = items.find((x) => x.def.id === id);
    if (!m) return cancel();
    const want = formData.get('is_enabled') === 'on';
    if (!pendingToggles.has(id)) confirmedToggles.set(id, m.enabled);
    const ticket = ++toggleSeq;
    latestToggle.set(id, ticket);
    pendingToggles.set(id, want);
    patchRow(id, { enabled: want });
    setStatus(id, 'saving');
    return async ({ result }) => {
      const payload = actionPayload<ActionOk & { enabled?: boolean; revision?: number }>(result);
      const ok = result.type === 'success' && payload?.ok === true;
      if (ok) confirmedToggles.set(id, payload.enabled ?? want);
      const revision = Math.max(payload?.revision ?? 0, items.find((x) => x.def.id === id)?.revision ?? 0);
      if (latestToggle.get(id) !== ticket) {
        if (ok) patchRow(id, { revision });
        return;
      }
      pendingToggles.delete(id);
      patchRow(id, { enabled: confirmedToggles.get(id) ?? !want, ...(ok ? { revision } : {}) });
      if (ok) ackSaved(id);
      else toggleFailed(m);
    };
  };

  let searchInput = $state<HTMLInputElement | undefined>(undefined);
  function onKey(e: KeyboardEvent) {
    if (e.key === 'Escape' && document.activeElement === searchInput && searchQuery) {
      e.preventDefault();
      searchQuery = '';
      return;
    }
    if (!isShortcut(e)) return;
    if (e.key === '/') {
      e.preventDefault();
      searchInput?.focus();
    }
  }
</script>

<svelte:window onkeydown={onKey} />

<section class="screen active mods" aria-label={t('modules.eyebrow')}>
  <PageHead compact>
    {t('modules.titlePre')}<em>{t('modules.titleEm')}</em>
    {#snippet trailing()}
      <Text as="span" size="sm" tone="muted" aria-live="polite">
        {t('modules.resultCount', { shown: filtered.length, total: items.length })}
      </Text>
    {/snippet}
  </PageHead>

  {#if data.degraded}
    <AlertBanner>{t('modules.degraded')}</AlertBanner>
  {/if}

  <div class="mods__toolbar">
    <div class="mods__find">
      <SearchInput id="module-search" bind:value={searchQuery} bind:element={searchInput} placeholder={t('modules.searchPlaceholder')}
        aria-label={t('modules.searchLabel')} clearLabel={t('modules.searchClear')} autocomplete="off" enterkeyhint="search" fill />
      {#if !searchQuery}<span class="mods__keys" aria-hidden="true"><Kbd>/</Kbd></span>{/if}
    </div>
    <SegmentedControl
      even
      class="bb-tabs--plain"
      options={statusOptions}
      label={t('modules.statusFilterLabel')}
      bind:value={() => statusFilter, (v) => (statusFilter = v === 'on' ? 'on' : 'all')}
    />
  </div>

  {#if groups.length === 0}
    <EmptyState title={t('modules.noMatch')} body={t('modules.noMatchBody')}>
      <Button variant="ghost" onclick={clearSearch}>{t('modules.searchClear')}</Button>
    </EmptyState>
  {:else}
    <div class="mods__groups">
      {#each groups as group (group.name)}
        <section
          class="mods__group"
          id={categoryAnchorId(group.name)}
          tabindex="-1"
          aria-labelledby="family-{categoryAnchorId(group.name)}"
        >
          <header class="mods__lane-head">
            <Heading as="h2" level={4} id="family-{categoryAnchorId(group.name)}">{catLabel(group.name)}</Heading>
            <Text as="span" size="sm" tone="muted">
              {groupActive(group.modules)} / {group.modules.length} {t('modules.statusOn')}
            </Text>
            <div class="mods__art"><CategoryArt category={group.name} /></div>
          </header>
          <div class="mods__rows">
            {#each group.modules as m (m.def.id)}
              <ModuleIndexRow module={m} status={modStatus[m.def.id] ?? 'idle'} {toggleSubmit} />
            {/each}
          </div>
        </section>
      {/each}
    </div>
  {/if}
</section>

<style>
  .mods {
    container-type: inline-size;
    padding-bottom: var(--bb-space-section);
  }

  .mods__toolbar {
    position: sticky;
    top: var(--bb-topbar-height);
    z-index: 5;
    display: grid;
    grid-template-columns: minmax(0, 1fr) 210px;
    align-items: center;
    gap: 16px;
    padding-block: 12px;
    background: rgba(var(--bb-black-rgb), .96);
  }

  .mods__find {
    position: relative;
    min-width: 0;
  }

  .mods__keys {
    position: absolute;
    top: 50%;
    right: 12px;
    transform: translateY(-50%);
    pointer-events: none;
  }

  .mods__groups {
    display: grid;
    gap: clamp(22px, 2.2vw, 36px);
    padding-top: 12px;
  }

  .mods__group {
    display: grid;
    grid-template-columns: minmax(162px, 17%) minmax(0, 1fr);
    align-items: start;
    gap: 24px;
    border-top: 1px solid rgba(var(--bb-white-rgb), .12);
    scroll-margin-top: calc(var(--bb-topbar-height) + 80px);
  }

  .mods__group:focus { outline: none; }
  .mods__group:target .mods__lane-head { --bb-white: var(--bb-tan-pale); }

  .mods__lane-head {
    position: sticky;
    top: calc(var(--bb-topbar-height) + 76px);
    display: grid;
    gap: 4px;
    padding-block: 16px;
    overflow-wrap: anywhere;
    font-variant-numeric: tabular-nums;
  }

  .mods__art { margin-top: 6px; }
  .mods__rows { min-width: 0; display: grid; padding-block: 8px; }
  @container (min-width: 1040px) {
    .mods__rows { grid-template-columns: repeat(2, minmax(0, 1fr)); column-gap: 28px; }
  }
  @container (max-width: 820px) {
    .mods__art {
      grid-area: 1/2/3/3;
      margin: 0;
      width: 148px;
      height: 82px;
      zoom: .66;
    }
    .mods__group { grid-template-columns: minmax(0, 1fr); gap: 0; border: 0; }
    .mods__lane-head {
      position: static;
      grid-template-columns: minmax(0, 1fr) auto;
      align-items: center;
      gap: 0 10px;
      padding-block: 8px 12px;
      border-bottom: 1px solid rgba(var(--bb-white-rgb), .12);
    }
  }

  @container (max-width: 540px) {
    .mods__toolbar { grid-template-columns: minmax(0, 1fr); gap: 8px; padding-block: 8px; }
    .mods__keys { display: none; }
    .mods__group { scroll-margin-top: calc(var(--bb-topbar-height) + 112px); }
  }
</style>
