<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import ManagementRow from '@bagel/ui/svelte/ManagementRow.svelte';
  import SkeletonStack from '@bagel/ui/svelte/SkeletonStack.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { DeployRunSummary, DeployRunsResult } from '#lib/deploys/types';
  import FilterTabs from '#lib/components/FilterTabs.svelte';
  import StatePill from '#lib/components/StatePill.svelte';
  import { localDates } from '#lib/local-dates';
  import { KIND_KEY, RUN_STATE_KEY, STAGE_KEY, isTerminal, runName, runPill } from './view';

  let { result }: { result: Promise<DeployRunsResult> } = $props();
  const { locale, t } = getI18n();
  const { moment } = localDates(locale);
  const numbers = new Intl.NumberFormat(locale);
  const empty: DeployRunSummary[] = [];
  let filter = $state('all');
  let loaded = $state.raw<DeployRunsResult | null>(null);
  let pending = $state(true);

  $effect(() => {
    let current = true;

    function settle(value: DeployRunsResult | null) {
      if (!current) return;
      loaded = value;
      pending = false;
    }

    pending = true;
    void result.then(settle, () => settle(null));
    return () => {
      current = false;
    };
  });

  const filters = $derived(options(loaded?.runs ?? empty, !loaded || Boolean(loaded.runsError)));

  function options(runs: DeployRunSummary[], pending: boolean) {
    const finished = runs.filter((run) => isTerminal(run.state)).length;
    const labels = [
      { value: 'all', label: t('admin.deploys.filterAll'), count: runs.length },
      { value: 'active', label: t('admin.deploys.filterActive'), count: runs.length - finished },
      { value: 'finished', label: t('admin.deploys.filterFinished'), count: finished }
    ];
    return labels.map((option) => ({ ...option, count: pending ? '–' : numbers.format(option.count) }));
  }

  function matches(run: DeployRunSummary): boolean {
    return filter === 'all' || isTerminal(run.state) === (filter === 'finished');
  }

  function rowMeta(run: DeployRunSummary): string {
    const stage = run.current_stage ? t(STAGE_KEY[run.current_stage]) : '';
    return [t(KIND_KEY[run.kind]), stage, `@${run.actor.login}`, moment(run.created_at)].filter(Boolean).join(' · ');
  }
</script>

{#snippet history(runs: DeployRunSummary[])}
  {@const rows = runs.filter(matches)}
  {#if rows.length}
    <DeckList plain>
      <ul class="bb-list">
        {#each rows as run (run.id)}
          <li>
            <ManagementRow
              href={`/deploys/${encodeURIComponent(run.id)}`}
              title={runName(run) || run.id}
              meta={rowMeta(run)}
            >
              {#snippet marks()}
                <StatePill tone={runPill(run.state)}>{t(RUN_STATE_KEY[run.state])}</StatePill>
              {/snippet}
            </ManagementRow>
          </li>
        {/each}
      </ul>
    </DeckList>
  {:else if runs.length}
    <EmptyState title={t('admin.deploys.filterEmpty')} />
  {:else}
    <EmptyState title={t('admin.deploys.historyEmpty')} body={t('admin.deploys.historyEmptyBody')} />
  {/if}
{/snippet}

<Stack gap={3} as="section" aria-labelledby="run-history-title">
  <CardHead variant="list" headingLevel={2} headingId="run-history-title" title={t('admin.deploys.history')} count={loaded?.runs.length} />
  <FilterTabs options={filters} bind:value={filter} label={t('admin.deploys.filterLabel')} countWidth="5ch" />
  {#if loaded?.runsError}
    <AlertBanner tone="danger">{t('admin.deploys.historyError', { error: loaded.runsError })}</AlertBanner>
  {:else if loaded}
    {@render history(loaded.runs)}
  {:else if pending}
    <SkeletonStack rows={4} height="3.25rem" />
  {:else}
    <AlertBanner tone="danger">{t('admin.deploys.historyUnavailable')}</AlertBanner>
  {/if}
</Stack>
