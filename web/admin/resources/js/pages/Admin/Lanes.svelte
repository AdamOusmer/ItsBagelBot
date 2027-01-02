<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { invalidate } from '$app/navigation';
  import { getAbortSignal } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { livePoll } from '@bagel/kit/live-poll';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import StatRow, { type Stat } from '@bagel/ui/svelte/StatRow.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import { allows, type AdminRole } from '#lib/access';
  import { deferred } from '@bagel/kit/inertia';
  import LaneToolbar from '#lib/components/lanes/LaneToolbar.svelte';
  import LaneWorkspace from '#lib/components/lanes/LaneWorkspace.svelte';
  import {
    filterLanes,
    type PipelineStageFilter,
    type PipelineTrafficFilter
  } from '#lib/components/lanes/lane-pipeline';
  import { laneKey, renameLane } from '#lib/components/lanes/lane-view';
  import type { LaneCategory, LanesResult } from '#lib/wire/lanes';

  let data: { lanes?: LanesResult; role: AdminRole } = $props();

  const { t, locale } = getI18n();
  const nf = new Intl.NumberFormat(locale);
  const POLL_MS = 5_000;
  const HIDDEN_POLL_MS = 60_000;
  const canMutate = $derived(allows(data.role, 'lanes.mutate'));

  let result = $state.raw<LanesResult | null>(null);
  let delayed = $state(false);
  let search = $state('');
  let stage = $state<PipelineStageFilter>('all');
  let traffic = $state<PipelineTrafficFilter>('all');
  let category = $state<LaneCategory | 'all'>('all');
  const filtered = $derived(filterLanes(result?.lanes ?? [], { query: search, category, stage, traffic }));

  const ready = $derived(result !== null && (!result.degraded || result.lanes.length > 0));
  const stats = $derived<Stat[]>([
    { label: t('admin.lanes.statLanes'), value: ready ? nf.format(result?.lanes.length ?? 0) : undefined },
    {
      label: t('admin.lanes.statOrphans'),
      value: ready ? nf.format((result?.lanes ?? []).filter((lane) => lane.orphan).length) : undefined
    },
    {
      label: t('admin.lanes.statPending'),
      value: ready ? nf.format((result?.lanes ?? []).reduce((sum, lane) => sum + lane.pending, 0)) : undefined
    }
  ]);

  const initialRead = $derived(deferred(data.lanes));
  $effect(() => {
    const signal = getAbortSignal();
    const pending = initialRead;
    let stop: (() => void) | undefined;
    void pending.catch(() => ({ lanes: [], degraded: true, notice: '' })).then((snapshot) => {
      if (signal.aborted) return;
      accept(snapshot);
      stop = livePoll(() => pollLanes(signal), {
        firstDelayMs: POLL_MS,
        delayMs: () => POLL_MS,
        hiddenDelayMs: HIDDEN_POLL_MS,
        timeoutMs: Number.POSITIVE_INFINITY,
        refreshOnVisible: true
      });
    });
    return () => stop?.();
  });

  function accept(snapshot: LanesResult) {
    delayed = snapshot.degraded;
    if (!snapshot.degraded || snapshot.lanes.length || !result) result = snapshot;
  }

  function showUnavailable() {
    delayed = true;
    result ??= { lanes: [], degraded: true, notice: '' };
  }

  async function pollLanes(signal: AbortSignal): Promise<boolean> {
    if (document.hidden || signal.aborted) return false;
    try {
      const response = await fetch('/lanes/data', { signal });
      if (!response.ok) throw new Error(String(response.status));
      const snapshot: LanesResult = await response.json();
      if (!signal.aborted) accept(snapshot);
    } catch {
      if (!signal.aborted) showUnavailable();
    }
    return false;
  }

  function onRename(key: string, alias: string) {
    if (!result) return;
    const lanes = result.lanes.map((lane) => laneKey(lane) === key ? renameLane(lane, alias) : lane);
    result = { ...result, lanes };
  }

  function refresh() {
    void invalidate('admin:lanes').catch(showUnavailable);
  }
</script>

<section class="screen active">
  <PageHead compact description={t('admin.lanes.description')}>
    <bb-fit><span data-fit>{t('admin.lanes.titlePre')}<em>{t('admin.lanes.titleEm')}</em></span></bb-fit>
  </PageHead>

  <StatRow even {stats}>
    {#snippet trailing()}
      <div class="lane-live" class:visible={result !== null} aria-hidden={result === null}>
        <Tag tone={delayed ? 'warning' : 'live'} bare status style="display: flex;">
          <bb-fit><span data-fit>{t(delayed ? 'admin.lanes.delayed' : 'admin.lanes.live')}</span></bb-fit>
        </Tag>
        <Button variant="ghost" onclick={refresh} disabled={result === null} --btn-w="7rem">
          <bb-fit><span data-fit>{t('admin.lanes.refresh')}</span></bb-fit>
        </Button>
      </div>
    {/snippet}
  </StatRow>

  <LaneToolbar {filtered} {ready} bind:search bind:stage bind:traffic bind:category />

  <LaneWorkspace {result} rows={filtered.rows} {canMutate} {onRename} onRefresh={refresh} />
</section>

<style>
  .lane-live {
    display: flex;
    align-items: center;
    gap: var(--bb-space-3);
    opacity: 0;
    transition: opacity var(--bb-dur-base) var(--bb-ease-out-expo);
  }

  .lane-live.visible {
    opacity: 1;
  }
</style>
