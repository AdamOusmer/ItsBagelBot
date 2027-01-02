<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { untrack } from 'svelte';
  import { livePoll } from '@bagel/kit/live-poll';
  import ListToolbar from '@bagel/ui/svelte/ListToolbar.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import DeckLayout from '@bagel/ui/svelte/DeckLayout.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import InspectorSurface from '@bagel/ui/svelte/InspectorSurface.svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import SkeletonStack from '@bagel/ui/svelte/SkeletonStack.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { AuditEntry, AuditPageResult } from '#lib/wire/audit';
  import { deferred } from '@bagel/kit/inertia';
  import FilterTabs from '#lib/components/FilterTabs.svelte';
  import AuditRow from'#lib/components/audit/AuditRow.svelte';
  import AuditDetail from '#lib/components/audit/AuditDetail.svelte';
  import { auditCsv } from '#lib/components/audit/csv';
  import { applyStreamed } from '#lib/streamed-load';
  import { localDates } from '#lib/local-dates';
  import { downloadCsv } from '@bagel/ui/lib/csv';
  import {
    AUDIT_KINDS,
    KIND_LABEL,
    auditActionLabel,
    auditKind,
    auditKindCounts,
    type AuditFilter
  } from '#lib/components/audit/audit-kinds';

  let data = $props();

  const { locale, t } = getI18n();
  const { day } = localDates(locale);

  const submittedSearch = $derived(data.search);
  let search = $state(untrack(() => submittedSearch));
  let kind = $state<AuditFilter>('all');
  let selectedId = $state<number | null>(null);

  $effect(() => {
    search = submittedSearch;
    closeInspector();
  });

  type AuditResult = Pick<AuditPageResult, 'entries' | 'page' | 'has_more' | 'error'>;
  type SearchRead = { base: Promise<AuditPageResult>; term: string; result: Promise<AuditResult> };
  type Trail = {
    firstPage: Promise<AuditResult>;
    entries: AuditEntry[];
    page: number;
    hasMore: boolean;
    busy: boolean;
    error: string;
  };

  let localSearch = $state.raw<SearchRead>();
  let trail = $state.raw<Trail>();
  let resolved = $state.raw<{ source: Promise<AuditResult>; value: AuditResult }>();
  const dataFirstPage = $derived(deferred<AuditPageResult>(data.firstPage));
  const searchRead = $derived(localSearch?.base === dataFirstPage ? localSearch : undefined);
  const firstPage = $derived(searchRead?.result ?? dataFirstPage);
  const first = $derived(resolved?.source === firstPage ? resolved.value : undefined);
  const term = $derived(searchRead?.term ?? data.search);
  const more = $derived(trail?.firstPage === firstPage ? trail : undefined);
  const loaded = $derived(first ? [...first.entries, ...(more?.entries ?? [])] : []);
  const rows = $derived(kind === 'all' ? loaded : loaded.filter((entry) => auditKind(entry.action) === kind));
  const days = $derived([...Map.groupBy(rows, (entry) => day(entry.created_at))]);
  const counts = $derived(auditKindCounts(loaded));
  const kindOptions = $derived([
    { value: 'all', label: t(KIND_LABEL.all), count: first && loaded.length },
    ...AUDIT_KINDS.filter((value) => value !== 'other' || counts.has(value)).map((value) => ({
      value,
      label: t(KIND_LABEL[value]),
      count: first && (counts.get(value) ?? 0)
    }))
  ]);
  const selected = $derived(rows.find((entry) => entry.id === selectedId));
  const page = $derived(more?.page ?? first?.page);
  const hasMore = $derived(more?.hasMore ?? first?.has_more);
  const issue = $derived(more?.error || first?.error);
  const atCap = $derived(page === data.maxPages && !issue);

  $effect(() => {
    const source = firstPage;
    applyStreamed(source, (value) => { resolved = { source, value }; });
  });

  function loadSearch(value: string) {
    const q = value.trim();
    const searchPage = searchRead ? 1 : data.page;
    if (q === term && searchPage === 1) return;
    closeInspector();
    localSearch = { base: dataFirstPage, term: q, result: fetchPage(1, q) };
  }

  async function fetchPage(page: number, q: string): Promise<AuditResult> {
    try {
      const query = new URLSearchParams({ page: String(page), q });
      const response = await fetch('/audit/data?' + query);
      if (!response.ok) throw new Error(String(response.status));
      return await response.json();
    } catch (error) {
      return {
        entries: [],
        page,
        has_more: false,
        error: error instanceof Error ? error.message : String(error)
      };
    }
  }

  $effect(() => {
    const source = firstPage;
    const query = term;
    let stopped = false;
    const stop = livePoll(async () => {
      if (document.hidden || !first || more || selectedId !== null) return false;
      const value = await fetchPage(first.page, query);
      if (!stopped && !value.error && !more && selectedId === null && source === firstPage) {
        resolved = { source, value };
      }
      return false;
    }, { firstDelayMs: 15_000, delayMs: () => 15_000, timeoutMs: Infinity, refreshOnVisible: true });
    return () => { stopped = true; stop(); };
  });

  async function loadMore(page: number, loaded: AuditEntry[]) {
    if (more?.busy) return;
    const current = more ?? {
      firstPage,
      entries: [],
      page,
      hasMore: true
    };
    trail = { ...current, busy: true, error: '' };
    const next = await fetchPage(page + 1, term);
    if (current.firstPage !== firstPage) return;
    const seen = new Set(loaded.map((entry) => entry.id));
    const settled = next.error ? current : {
      firstPage,
      entries: [...current.entries, ...next.entries.filter((entry) => !seen.has(entry.id))],
      page: next.page,
      hasMore: next.has_more
    };
    trail = { ...settled, busy: false, error: next.error ?? '' };
  }

  function closeInspector() {
    selectedId = null;
  }

  function openEntry(entry: AuditEntry) {
    selectedId = selectedId === entry.id ? null : entry.id;
  }

  function exportCsv() {
    downloadCsv(['audit', kind, term].filter(Boolean).join('-') + '.csv', auditCsv(rows));
  }
</script>

<section class="screen active">
  <PageHead compact description={t('admin.audit.description')}>
    {t('admin.audit.titlePre')}<em>{t('admin.audit.titleEm')}</em>
    {#snippet trailing()}
      <Button variant="secondary" onclick={exportCsv} disabled={rows.length === 0}>{t('admin.audit.exportCsv')}</Button>
    {/snippet}
  </PageHead>

  <ListToolbar>
    {#snippet searchField()}
      <SearchInput
        fill
        bind:value={search}
        placeholder={t('admin.audit.searchPlaceholder')}
        clearLabel={t('common.searchClear')}
        aria-label={t('admin.audit.searchPlaceholder')}
        debounceMs={350}
        onValueChange={loadSearch}
      />
    {/snippet}
    <FilterTabs
      options={kindOptions}
      bind:value={kind}
      onValueChange={closeInspector}
      label={t('admin.audit.kindFilter')}
      countWidth="3ch"
    />
  </ListToolbar>

  {#if issue}
    <AlertBanner>{t('admin.audit.unreachable', { error: issue })}</AlertBanner>
  {/if}

  <DeckLayout easeOpen inspecting={selected !== undefined} width="380px">
    <DeckList plain>
      {#if !first}
        <SkeletonStack rows={10} height="3.25rem" />
      {:else if rows.length}
        <div class="days" role="group" aria-label={t('admin.audit.listLabel')}>
          {#each days as [label, entries] (label)}
            <section>
              <CardHead variant="list" headingLevel={2} title={label} count={entries.length} />
              <ul class="bb-list">
                {#each entries as entry (entry.id)}
                  <li>
                    <AuditRow
                      {entry}
                      selected={selectedId === entry.id}
                      controls="audit-inspector"
                      onselect={() => openEntry(entry)}
                    />
                  </li>
                {/each}
              </ul>
            </section>
          {/each}
        </div>
      {:else if loaded.length}
        <EmptyState title={t('admin.audit.emptyKind')} body={t('admin.audit.emptyKindBody')} />
      {:else if term && !issue}
        <EmptyState title={t('admin.audit.emptyMatch')} body={t('admin.audit.emptyMatchBody')} />
      {:else if !issue}
        <EmptyState title={t('admin.audit.empty')} />
      {/if}

      <div class="page-controls">
        <div class="page-control" class:visible={hasMore} inert={!hasMore} aria-hidden={!hasMore}>
          <Button
            variant="ghost"
            busy={more?.busy}
            onclick={() => page !== undefined && loadMore(page, loaded)}
          >
            {t('admin.audit.loadMore')}
          </Button>
        </div>
        <div class="page-control" class:visible={atCap} inert={!atCap} aria-hidden={!atCap}>
          <Text size="xs" tone="muted">{t('admin.audit.pageCap', { max: String(data.maxPages) })}</Text>
        </div>
      </div>
    </DeckList>

    {#if selected}
      <InspectorSurface
        open
        title={auditActionLabel(selected.action, t)}
        controls="audit-inspector"
        closeLabel={t('admin.close')}
        onClose={closeInspector}
      >
        <AuditDetail entry={selected} />
      </InspectorSurface>
    {/if}
  </DeckLayout>
</section>

<style>
  .days {
    display: grid;
    gap: var(--bb-space-6);
    min-inline-size: 0;
  }

  .days > section { min-inline-size: 0; }

  .page-controls {
    display: grid;
    place-items: center;
    padding: var(--bb-space-4);
    text-align: center;
  }

  .page-control {
    grid-area: 1 / 1;
    opacity: 0;
    transition: opacity var(--bb-dur-base);
  }

  .page-control.visible {
    opacity: 1;
  }
</style>
