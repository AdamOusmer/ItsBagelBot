<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import StatRow, { type Stat } from '@bagel/ui/svelte/StatRow.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { DeployPlanResult, DeployRunSummary, DeployRunsResult } from '#lib/deploys/types';
  import { localDates } from '#lib/local-dates';
  import { KIND_KEY, RUN_STATE_KEY, STAGE_KEY, currentStageId, runName, shortSha } from './view';

  let { planned, runs }: { planned: Promise<DeployPlanResult>; runs: Promise<DeployRunsResult> } = $props();
  const { t, locale } = getI18n();
  const { ago } = localDates(locale);

  let plan = $state.raw<{ value: DeployPlanResult; unreachable: boolean }>();
  let runResult = $state.raw<DeployRunsResult>();

  $effect(() => {
    let current = true;
    planned.then(
      (value) => current && (plan = { value, unreachable: false }),
      () => current && (plan = { value: { plan: null, planError: null }, unreachable: true })
    );
    return () => { current = false; };
  });

  $effect(() => {
    let current = true;
    runs.then(
      (value) => current && (runResult = value),
      () => current && (runResult = { runs: [], active: null, runsError: null })
    );
    return () => { current = false; };
  });

  const unknownLabel = $derived(t('admin.deploys.unknown'));

  function lastDelta(last: DeployRunSummary): string {
    return [t(KIND_KEY[last.kind]), t(RUN_STATE_KEY[last.state]), ago(last.updated_at)].filter(Boolean).join(' · ');
  }

  const planAlert = $derived.by(() => {
    if (!plan) return '';
    if (plan.unreachable) return t('admin.deploys.planUnavailable');
    return plan.value.planError ? t('admin.deploys.planError', { error: plan.value.planError }) : '';
  });

  const liveStat = $derived.by<Stat>(() => {
    const label = t('admin.deploys.statusLive');
    if (!plan) return { label, value: undefined, note: '' };
    const live = plan.value.plan?.live_version;
    return { label, value: live ?? unknownLabel, note: live ? shortSha(plan.value.plan?.live_sha) : '' };
  });

  const clusterStat = $derived.by<Stat>(() => {
    const label = t('admin.deploys.statusCluster');
    if (!runResult || !plan) return { label, value: undefined, note: '' };
    if (runResult.active) {
      return { label, value: t('admin.deploys.rolling'), note: t(STAGE_KEY[currentStageId(runResult.active)]) };
    }
    if (!plan.value.plan) return { label, value: unknownLabel, note: '' };
    const inSync = plan.value.plan.in_sync;
    return {
      label,
      value: t(inSync ? 'admin.deploys.inSync' : 'admin.deploys.drifted'),
      note: t(inSync ? 'admin.deploys.syncedDelta' : 'admin.deploys.behindDelta')
    };
  });

  const lastRunStat = $derived.by<Stat>(() => {
    const label = t('admin.deploys.statusLastRun');
    const result = runResult;
    if (!result) return { label, value: undefined, note: '' };
    if (result.runsError) return { label, value: unknownLabel, note: '' };
    const last = result.runs.find((run) => run.id !== result.active?.id);
    if (!last) return { label, value: t('admin.deploys.none'), note: '' };
    return { label, value: runName(last) || t(KIND_KEY[last.kind]), note: lastDelta(last), href: `/deploys/${encodeURIComponent(last.id)}` };
  });

  const stats = $derived([liveStat, clusterStat, lastRunStat]);
</script>

<div class="status">
  <StatRow even {stats} />
  {#if planAlert}<AlertBanner tone="danger">{planAlert}</AlertBanner>{/if}
</div>

<style>
  .status {
    display: grid;
    gap: var(--bb-space-3);
  }
</style>
