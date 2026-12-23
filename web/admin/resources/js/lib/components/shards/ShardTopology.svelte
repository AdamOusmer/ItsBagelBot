<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { IngressCapacity, Shard, ShardSnapshot } from '@bagel/kit';
  import type { TrialSnapshot } from '#lib/wire/trials';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { RATE_AVG_SECONDS, RATE_NOW_SECONDS } from '@bagel/kit/rates';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import SkeletonStack from '@bagel/ui/svelte/SkeletonStack.svelte';
  import { eventsPerSecond, utilizationPct } from '#lib/throughput';
  import ShardRow from './ShardRow.svelte';
  import TrialTopology from './TrialTopology.svelte';
  import { podIndex } from './shard-state';

  let {
    snapshot,
    capacity,
    trials,
    showProduction,
    showTrials,
    fleetLoading = false,
    trialsLoading = false,
    trialsStale = false
  }: {
    snapshot: ShardSnapshot | null;
    capacity: IngressCapacity | null;
    trials: TrialSnapshot | null;
    showProduction: boolean;
    showTrials: boolean;
    fleetLoading?: boolean;
    trialsLoading?: boolean;
    trialsStale?: boolean;
  } = $props();

  const { t } = getI18n();
  const nodes = $derived(snapshot?.nodes ?? []);
  const inventoryUnavailable = $derived(snapshot?.inventory === 'unavailable');

  function unhealthyFirst(a: Shard, b: Shard): number {
    const rankA = a.state === 'connected' ? 1 : 0;
    const rankB = b.state === 'connected' ? 1 : 0;
    return rankA !== rankB ? rankA - rankB : a.shard_id - b.shard_id;
  }

  const shards = $derived([...(snapshot?.shards ?? [])].sort(unhealthyFirst));
  let openId = $state<number | null>(null);

  function toggle(id: number) {
    openId = openId === id ? null : id;
  }

  function rate(load?: number): number {
    return eventsPerSecond(load, capacity?.load_window_seconds ?? RATE_AVG_SECONDS);
  }

  function burstRate(load?: number): number {
    return eventsPerSecond(load, capacity?.burst_window_seconds ?? RATE_NOW_SECONDS);
  }
</script>

{#if showProduction}
  <section aria-busy={fleetLoading}>
    <CardHead variant="list" headingLevel={2} title={t('admin.shards.production')}
      count={!fleetLoading && snapshot && !inventoryUnavailable ? shards.length : undefined} />
    {#if fleetLoading}
      <DeckList plain><SkeletonStack rows={4} height="3.25rem" /></DeckList>
    {:else if inventoryUnavailable}
      <EmptyState title={t('admin.shards.inventoryUnavailable')} body={t('admin.shards.inventoryEmpty')} />
    {:else if capacity && shards.length}
      <DeckList plain>
        <ul class="bb-list" aria-label={t('admin.shards.listLabel')}>
          {#each shards as shard (shard.shard_id)}
            {@const shardRate = rate(shard.load)}
            <li>
              <ShardRow
                {shard}
                pod={podIndex(nodes, shard.node)}
                expanded={openId === shard.shard_id}
                onToggle={() => toggle(shard.shard_id)}
                eps={shardRate}
                burstEps={burstRate(shard.burst_load)}
                utilization={utilizationPct(shardRate, capacity.websocket_rated_eps)}
                ratedEps={capacity.websocket_rated_eps}
                targetUtilization={capacity.target_utilization_pct}
              />
            </li>
          {/each}
        </ul>
      </DeckList>
    {:else}
      <EmptyState
        title={t(snapshot ? 'admin.shards.empty' : 'admin.shards.throughputUnavailable')}
        body={snapshot ? t('admin.shards.emptyBody') : undefined}
      />
    {/if}
  </section>
{/if}

{#if showTrials}
  <TrialTopology {snapshot} {capacity} {trials} {nodes} loading={trialsLoading} stale={trialsStale} />
{/if}
