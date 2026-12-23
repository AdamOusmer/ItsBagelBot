<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import ManagementRow from '@bagel/ui/svelte/ManagementRow.svelte';
  import ProgressBar from '@bagel/ui/svelte/ProgressBar.svelte';
  import Skeleton from '@bagel/ui/svelte/Skeleton.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { DeployRunsResult } from '#lib/deploys/types';
  import StatePill from '#lib/components/StatePill.svelte';
  import { KIND_KEY, RUN_STATE_KEY, STAGE_KEY, currentStageId, runFraction, runName, runPill } from './view';

  let { result }: { result: Promise<DeployRunsResult> } = $props();
  const { t } = getI18n();

  let loaded = $state.raw<DeployRunsResult | null>(null);
  let pending = $state(true);

  $effect(() => {
    let current = true;
    void result.then(
      (value) => { if (current) { loaded = value; pending = false; } },
      () => { if (current) { loaded = null; pending = false; } }
    );
    return () => { current = false; };
  });

  const active = $derived(loaded?.active);
  const title = $derived(active ? [t(KIND_KEY[active.kind]), runName(active)].filter(Boolean).join(' ') : '');
</script>

{#if pending}
  <Skeleton variant="block" height="3.5rem" />
{:else if active}
  <section aria-labelledby="active-run-title">
    <CardHead variant="list" headingLevel={2} headingId="active-run-title" title={t('admin.deploys.runningNow')} />
    <DeckList plain>
      <ManagementRow
        href={`/deploys/${encodeURIComponent(active.id)}`}
        {title}
        meta={t(STAGE_KEY[currentStageId(active)])}
      >
        {#snippet marks()}
          <StatePill tone={runPill(active.state)}>{t(RUN_STATE_KEY[active.state])}</StatePill>
        {/snippet}
        {#snippet below()}
          <ProgressBar value={runFraction(active)} size="sm" tone="success" label={t('admin.deploys.overall')} />
        {/snippet}
      </ManagementRow>
    </DeckList>
  </section>
{/if}
