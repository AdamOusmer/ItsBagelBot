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
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import ListToolbar from '#lib/components/shared/ListToolbar.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import {
    getI18n,
    filterModuleIndex,
    groupModulesByCategory,
    parseStatusFilter,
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
  import CategoryArt from '@bagel/ui/drawings/CategoryArt.svelte';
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

  let category = $state(initial.category);
  const categories = $derived([
    { value: '', label: t('modules.allModules'), triggerLabel: t('modules.categories') },
    ...groupModulesByCategory(items).map(group => ({ value: group.name, label: catLabel(group.name) }))
  ]);
  let searchQuery = $state(initial.q);
  let statusFilter = $state(initial.status);
  const statusOptions = $derived([
    { value: 'all', label: t('modules.filterAll') },
    { value: 'on', label: t('modules.stateEnabled') },
    { value: 'off', label: t('modules.stateDisabled') }
  ]);

  const filtered = $derived(
    filterModuleIndex(items, { q: searchQuery, category, status: statusFilter }, (def) =>
      [tModuleLabel(t, def), tModuleTagline(t, def), tModuleDescription(t, def)].join('\n')
    )
  );
  const groups = $derived(groupModulesByCategory(filtered));

  function catLabel(name: string): string {
    const keys = MODULE_CATEGORY_I18N[name];
    return keys ? t(keys.label) : name;
  }

  function clearSearch() {
    category = '';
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
    writeModuleIndexQuery(url, { q: searchQuery, category, status: statusFilter });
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
    const searching = document.activeElement === searchInput && searchQuery;
    if (e.key === 'Escape' && searching) {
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
      <span class="mods__count" class:filtered={!!category || !!searchQuery || statusFilter !== 'all'}>
        <Text as="span" size="sm" tone="muted" aria-live="polite">
          {t('modules.resultCount', { shown: filtered.length, total: items.length })}
        </Text>
      </span>
    {/snippet}
  </PageHead>

  {#if data.degraded}
    <AlertBanner>{t('modules.degraded')}</AlertBanner>
  {/if}

  <div class="mods__toolbar">
    <ListToolbar>
      {#snippet searchField()}
        <div class="mods__find">
          <SearchInput id="module-search" bind:value={searchQuery} bind:element={searchInput} placeholder={t('modules.searchPlaceholder')}
            aria-label={t('modules.searchLabel')} clearLabel={t('modules.searchClear')} autocomplete="off" enterkeyhint="search" fill />
          {#if !searchQuery}<span class="mods__keys" aria-hidden="true"><Kbd>/</Kbd></span>{/if}
        </div>
      {/snippet}
      {#snippet filters()}
        <Select fill label={t('modules.categoriesAria')} options={categories} bind:value={category} />
        <SegmentedControl even plain options={statusOptions} label={t('modules.statusFilterLabel')}
          bind:value={() => statusFilter, (v) => (statusFilter = parseStatusFilter(v))} />
      {/snippet}
    </ListToolbar>
  </div>

  {#if groups.length === 0}
    <EmptyState title={t('modules.noMatch')} body={t('modules.noMatchBody')}>
      <Button variant="ghost" onclick={clearSearch}>{t('modules.searchClear')}</Button>
    </EmptyState>
  {:else}
    <DeckList plain>
      {#each groups as group (group.name)}
        <section
          class="mods__group"
          id={categoryAnchorId(group.name)}
          tabindex="-1"
          aria-labelledby="family-{categoryAnchorId(group.name)}"
        >
          <header class="mods__category">
            <CardHead variant="list" headingLevel={2} headingId="family-{categoryAnchorId(group.name)}"
              title={catLabel(group.name)} count={group.modules.length} />
            <div class="mods__art" aria-hidden="true"><CategoryArt category={group.name} /></div>
          </header>
          <div class="mods__rows">
            {#each group.modules as m (m.def.id)}
              <ModuleIndexRow module={m} status={modStatus[m.def.id] ?? 'idle'} {toggleSubmit} />
            {/each}
          </div>
        </section>
      {/each}
    </DeckList>
  {/if}
</section>

<style>
  .mods {
    container-type: inline-size;
    padding-bottom: var(--bb-space-section);
  }

  .mods__count {
    opacity: 0;
    font-variant-numeric: tabular-nums;
    transition: opacity var(--bb-dur-fast) ease;
  }
  .mods__count.filtered { opacity: 1; }

  .mods__toolbar {
    --list-filter-columns: minmax(0, 2fr) minmax(0, 3fr);
    --tab-columns: .65fr 1fr 1.1fr;
    position: sticky;
    top: var(--bb-topbar-height);
    z-index: 5;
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

  .mods__group {
    --card-heading-size: var(--bb-text-lg);
    --bb-control-on: #50766c;
    --bb-control-on-hover: #5a8176;
    scroll-margin-top: calc(var(--bb-topbar-height) + 76px);
  }
  .mods__group + .mods__group { margin-top: var(--bb-space-8); }
  .mods__group:focus { outline: none; }
  .mods__art {
    width: fit-content;
    zoom: 1.25;
    position: relative;
    isolation: isolate;
  }
  .mods__art::before {
    content: "";
    position: absolute;
    inset: -12% -6%;
    z-index: -1;
    pointer-events: none;
    background:
      radial-gradient(35% 45% at 35% 55%, rgba(var(--bb-green-glow-rgb), .1), transparent 100%),
      radial-gradient(32% 45% at 68% 45%, rgba(var(--bb-tan-rgb), .08), transparent 100%);
  }

  @container (min-width: 721px) {
    .mods__group {
      display: grid;
      grid-template-columns: max(190px, 20%) minmax(0, 1fr);
      --deck-first-divider: 0;
      background: linear-gradient(90deg, rgba(var(--bb-white-rgb), .14), rgba(var(--bb-white-rgb), .08) 62%, transparent)
        left top / 100% 1px no-repeat;
      align-items: start;
      gap: var(--bb-space-5);
    }

    .mods__category {
      position: sticky;
      top: calc(var(--bb-topbar-height) + 76px);
      padding-top: var(--bb-space-4);
      overflow-wrap: anywhere;
    }
  }

  @container (max-width: 720px) {
    .mods__keys { display: none; }
    .mods__group + .mods__group { margin-top: var(--bb-space-7); }
    .mods__group { scroll-margin-top: calc(var(--bb-topbar-height) + 124px); }
    .mods__category {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: var(--bb-space-2);
      margin-bottom: var(--bb-space-3);
      overflow-wrap: anywhere;
    }
    .mods__art { zoom: 1; }
  }

  @container (max-width: 340px) {
    .mods__art { zoom: .85; }
  }

  @container (max-width: 400px) {
    .mods__toolbar { --list-filter-columns: minmax(0, 1fr); }
    .mods__group { scroll-margin-top: calc(var(--bb-topbar-height) + 172px); }
    .mods__count {
      position: absolute;
      width: 1px;
      height: 1px;
      overflow: hidden;
      clip-path: inset(50%);
    }
  }

</style>
