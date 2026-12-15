<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Divider from '@bagel/ui/svelte/Divider.svelte';
  import Grid from '@bagel/ui/svelte/Grid.svelte';
  import Skeleton from '@bagel/ui/svelte/Skeleton.svelte';
  import OverviewGrid from '@bagel/ui/svelte/OverviewGrid.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import DashboardSunset from '@bagel/ui/drawings/DashboardSunset.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import OverviewMetrics from '#lib/components/overview/OverviewMetrics.svelte';
  import GiveawayAlerts from '#lib/components/overview/GiveawayAlerts.svelte';
  import EnrollmentPanel from '#lib/components/overview/EnrollmentPanel.svelte';
  import FleetPanel from '#lib/components/overview/FleetPanel.svelte';
  import HealthPanel from '#lib/components/overview/HealthPanel.svelte';
  import FeedPanel from '#lib/components/overview/FeedPanel.svelte';
  import AuditPeek from '#lib/components/overview/AuditPeek.svelte';
  import QuickActions from '#lib/components/overview/QuickActions.svelte';
  import BotCard from '#lib/components/overview/BotCard.svelte';

  import { deferred } from '@bagel/kit/inertia';

  let data = $props();

  const { t } = getI18n();
</script>

<section class="screen active overview">
  <div class="welcome">
    <DashboardSunset />
    <div class="title">
      <PageHead compact title={t('adminNav.overview')} description={t('admin.overview.description')} style="margin-bottom: 0" />
    </div>
  </div>
  <QuickActions canNotify={data.canNotify} />

  <OverviewMetrics accounts={deferred(data.accountStats)} live={deferred(data.liveCount)} health={deferred(data.health)} />

  <OverviewGrid style="--ov-gap: var(--overview-gap)">
    {#snippet main()}
      <EnrollmentPanel enrollment={deferred(data.enrollment)} days={data.days} />
      <Divider flush />
      <div class="slot">
        {#await deferred(data.fleet)}
          <Skeleton variant="block" height="13rem" />
        {:then p}
          <FleetPanel snapshot={p.value} ok={p.ok} trialRead={deferred(data.trials)} showTrials={data.canViewTrials} />
        {/await}
      </div>
    {/snippet}

    {#snippet side()}
      <div class="slot">
        {#await deferred(data.health)}
          <Skeleton variant="block" height="13rem" />
        {:then p}
          <HealthPanel probes={p.value} ok={p.ok} />
        {/await}
      </div>

      {#if data.canReadAudit}
        <Divider flush />
        <div class="slot">
          {#await deferred(data.audit)}
            <Skeleton variant="block" height="13rem" />
          {:then p}
            <AuditPeek entries={p.value} ok={p.ok} />
          {/await}
        </div>
      {/if}

      <Divider flush />
      <div class="slot">
        {#await deferred(data.feed)}
          <Skeleton variant="block" height="13rem" />
        {:then p}
          <FeedPanel board={p.value} ok={p.ok} />
        {/await}
      </div>
    {/snippet}
  </OverviewGrid>

  {#if data.canViewGiveaways || data.canLinkBot}
    <Divider flush />
    <div class="tools">
      <Grid min="24rem">
        {#if data.canViewGiveaways}
          <div class="slot">
            {#await deferred(data.giveawayAlerts)}
              <Skeleton variant="block" height="13rem" />
            {:then p}
              <GiveawayAlerts alerts={p.value} ok={p.ok} />
            {/await}
          </div>
        {/if}

        {#if data.canLinkBot}
          <div class="slot bot-slot">
            {#await deferred(data.bot)}
              <Skeleton variant="block" height="13rem" />
            {:then p}
              <BotCard present={p.value} botLink={data.botLink} />
            {/await}
          </div>
        {/if}
      </Grid>
    </div>
  {/if}

</section>

<style>
  .welcome {
    position: relative;
    isolation: isolate;
    display: flex;
    align-items: center;
    min-height: clamp(182px, 20vh, 220px);
    --sunset-cast-top: 60%;
  }
  .title { width: 55%; overflow-wrap: anywhere; }
  @media (max-width: 760px) {
    .welcome { --sunset-cast-top: 55%; min-height: 184px; align-items: flex-start; padding-top: 8px; }
    .title { width: 48%; }
  }

  .overview {
    --overview-gap: clamp(var(--bb-space-4), 2vw, var(--bb-space-6));
  }

  .slot {
    min-inline-size: 0;
    display: grid;
    grid-template: minmax(0, 1fr) / minmax(0, 1fr);
  }

  .tools {
    margin-block: var(--overview-gap);
  }

  .bot-slot {
    container-type: inline-size;
  }
</style>
