<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { getAbortSignal } from 'svelte';
  import { applyAction, enhance, type SubmitFunction } from '$app/forms';
  import { invalidate } from '$app/navigation';
  import { page } from '$app/state';
  import { actionPayload, adminToastFailure } from '@bagel/kit';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { livePoll } from '@bagel/kit/live-poll';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import SkeletonStack from '@bagel/ui/svelte/SkeletonStack.svelte';
  import StatRow, { type Stat } from '@bagel/ui/svelte/StatRow.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import FilterTabs from '#lib/components/FilterTabs.svelte';
  import TrialAddDialog from '#lib/components/trials/TrialAddDialog.svelte';
  import TrialRow from '#lib/components/trials/TrialRow.svelte';
  import { deferred } from '@bagel/kit/inertia';
  import { applyStreamed } from '#lib/streamed-load';
  import type { TrialChannel, TrialSnapshot } from '#lib/wire/trials';

  const SNAPSHOT_URL = '/trials/snapshot';
  const REFRESH_MS = 5000;
  const FILTER_LABELS = {
    all: 'admin.trials.filterAll',
    current: 'admin.trials.filterCurrent',
    history: 'admin.trials.history'
  } as const;
  const EMPTY_LABELS = {
    all: 'admin.trials.empty',
    current: 'admin.trials.emptyCurrent',
    history: 'admin.trials.emptyHistory'
  } as const;
  type TrialFilter = keyof typeof FILTER_LABELS;
  type TrialActionResult = Parameters<typeof applyAction>[0];

  let data: { snapshot?: TrialSnapshot | null } = $props();
  const form = $derived(page.form as { error?: string; notice?: string } | null);
  const { locale, t } = getI18n();
  const number = new Intl.NumberFormat(locale);
  const failed = adminToastFailure(toast);
  let snapshot = $state.raw<TrialSnapshot>();
  let settledLoad = $state.raw<Promise<TrialSnapshot | null>>();
  let degraded = $state(false);
  let busy = $state(false);
  let filter = $state<TrialFilter>('all');
  let addOpen = $state(false);
  let openId = $state<string | null>(null);
  let results: HTMLDivElement;

  const initialRead = $derived(deferred(data.snapshot));
  const awaiting = $derived(settledLoad !== initialRead);
  const locked = $derived(awaiting || busy || degraded);
  const trials = $derived([...(snapshot?.trials ?? [])].sort((a, b) => a.broadcaster_id.localeCompare(b.broadcaster_id)));
  const current = $derived(trials.filter(isCurrent));
  const history = $derived(trials.filter((trial) => !isCurrent(trial)));
  const groups = $derived({ all: [...current, ...history], current, history });
  const activeCount = $derived(snapshot?.active_count ?? current.length);
  const maxChannels = $derived(snapshot?.max_channels ?? 30);
  const atCapacity = $derived(activeCount >= maxChannels);
  const receivingCount = $derived(current.filter((trial) => trial.enabled && trial.state === 'receiving').length);
  const options = $derived((Object.keys(FILTER_LABELS) as TrialFilter[]).map((value) => ({
    value,
    label: t(FILTER_LABELS[value]),
    count: snapshot ? number.format(groups[value].length) : '–'
  })));
  const stats = $derived<Stat[]>([
    {
      label: t('admin.trials.statSlots'),
      value: snapshot ? `${number.format(activeCount)}/${number.format(maxChannels)}` : undefined,
      tone: atCapacity ? 'warning' : undefined
    },
    {
      label: t('admin.trials.statReceiving'),
      value: snapshot ? number.format(receivingCount) : undefined
    },
    {
      label: t('admin.trials.statHistory'),
      value: snapshot ? number.format(history.length) : undefined
    }
  ]);

  $effect(() => {
    const pending = initialRead;
    applyStreamed(pending.catch(() => null), (next) => {
      applySnapshot(next);
      settledLoad = pending;
    });
  });

  $effect(() => {
    if (awaiting || busy) return;
    const signal = getAbortSignal();
    return livePoll(() => refresh(signal), {
      firstDelayMs: REFRESH_MS,
      delayMs: () => REFRESH_MS,
      hiddenDelayMs: 60_000,
      timeoutMs: Number.POSITIVE_INFINITY,
      refreshOnVisible: true
    });
  });

  function isCurrent(trial: TrialChannel): boolean {
    return trial.state !== 'removed' && trial.state !== 'promoted';
  }

  function applySnapshot(next: TrialSnapshot | null) {
    degraded = next === null;
    if (next) snapshot = next;
  }

  async function refresh(signal: AbortSignal): Promise<boolean> {
    if (document.hidden) return false;
    try {
      const response = await fetch(SNAPSHOT_URL, { signal, cache: 'no-store' });
      if (!response.ok) throw new Error('Trial snapshot unavailable');
      const body = (await response.json()) as { snapshot: TrialSnapshot };
      if (!signal.aborted) applySnapshot(body.snapshot);
    } catch {
      if (!signal.aborted) applySnapshot(null);
    }
    return false;
  }

  type ActionSubmission = Pick<Parameters<SubmitFunction>[0], 'action' | 'formElement' | 'submitter'>;

  async function finishAction(result: TrialActionResult, { action, formElement, submitter }: ActionSubmission) {
    if (result.type === 'redirect') return applyAction(result);

    const payload = actionPayload<{ ok?: boolean; notice?: string; error?: string }>(result);
    if (!payload?.ok) return failed(payload, t('admin.trials.action.unavailable'));

    formElement.reset();
    const adding = action.searchParams.has('/add');
    if (adding) addOpen = false;
    if (adding && filter === 'history') filter = 'current';
    if (action.searchParams.has('/remove') && submitter === document.activeElement) {
      results?.focus({ preventScroll: true });
    }
    if (payload.notice) toast('success', payload.notice);
    await invalidate(SNAPSHOT_URL).catch(() => applySnapshot(null));
  }

  const submit: SubmitFunction = ({ cancel, action, formElement, submitter }) => {
    const addingAtCapacity = action.searchParams.has('/add') && atCapacity;
    if (locked || addingAtCapacity) return cancel();
    busy = true;
    return async ({ result }) => {
      try {
        await finishAction(result, { action, formElement, submitter });
      } finally {
        busy = false;
      }
    };
  };

  function toggleRow(id: string) {
    openId = openId === id ? null : id;
  }
</script>

<section class="screen active trials">
  <PageHead compact description={t('admin.trials.description')}>
    {t('admin.trials.titlePre')}<em>{t('admin.trials.titleEm')}</em>
    {#snippet trailing()}
      <Button variant="primary" onclick={() => (addOpen = true)}>{t('admin.trials.add')}</Button>
    {/snippet}
  </PageHead>

  <StatRow even {stats} />

  {#if degraded}
    <AlertBanner flush>{t('admin.trials.degraded')}</AlertBanner>
  {/if}

  <FilterTabs
    label={t('admin.trials.filterLabel')}
    aria-controls="trial-results"
    {options}
    value={filter}
    onValueChange={(value) => (filter = value as TrialFilter)}
    countWidth="5ch"
  />

  {#if form?.error}<AlertBanner>{form.error}</AlertBanner>{/if}
  {#if form?.notice}<AlertBanner tone="success" role="status">{form.notice}</AlertBanner>{/if}

  <div
    id="trial-results"
    class="trial-results"
    role="region"
    aria-label={t('admin.trials.titlePre') + t('admin.trials.titleEm')}
    aria-busy={awaiting || busy}
    tabindex="-1"
    bind:this={results}
  >
    {#if !snapshot && !degraded}
      <DeckList plain><SkeletonStack rows={4} height="3.25rem" /></DeckList>
    {:else if groups[filter].length}
      <DeckList plain>
        <ul class="bb-list" aria-label={t(FILTER_LABELS[filter])}>
          {#each groups[filter] as trial (trial.broadcaster_id)}
            <li>
              <TrialRow
                {trial}
                {locked}
                {submit}
                current={isCurrent(trial)}
                expanded={openId === trial.broadcaster_id}
                onToggle={() => toggleRow(trial.broadcaster_id)}
              />
            </li>
          {/each}
        </ul>
      </DeckList>
    {:else if snapshot}
      <EmptyState title={t(EMPTY_LABELS[filter])} />
    {/if}
  </div>
</section>

<TrialAddDialog bind:open={addOpen} {busy} {atCapacity} {submit} />

<style>
  .trial-results {
    margin-block-start: var(--bb-space-3);
  }

  .trial-results:focus-visible {
    outline: 2px solid var(--bb-focus);
    outline-offset: var(--bb-space-1);
  }
</style>
