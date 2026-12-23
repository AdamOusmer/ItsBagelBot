<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { IngressCapacity, ShardSnapshot, TrialSocket } from '@bagel/kit';
  import type { TrialSnapshot } from '#lib/wire/trials';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { RATE_AVG_SECONDS } from '@bagel/kit/rates';
  import type { StatusTone } from '@bagel/kit/status-tone';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import SkeletonStack from '@bagel/ui/svelte/SkeletonStack.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import { eventsPerSecond } from '#lib/throughput';
  import TrialSocketRow from './TrialSocketRow.svelte';
  import { trialSocketGroups } from './shard-topology';
  import { podIndex, rateLabel } from './shard-state';

  let { snapshot, capacity, trials, nodes, loading, stale }: {
    snapshot: ShardSnapshot | null;
    capacity: IngressCapacity | null;
    trials: TrialSnapshot | null;
    nodes: string[];
    loading: boolean;
    stale: boolean;
  } = $props();

  const { t } = getI18n();
  const SOCKET_LABEL = {
    connected: 'admin.shards.trialSocketConnected',
    connecting: 'admin.shards.trialSocketConnecting',
    idle: 'admin.shards.trialSocketIdle'
  } as const satisfies Record<TrialSocket['state'], string>;
  const SOCKET_TONE = {
    connected: 'success',
    connecting: 'warning',
    idle: 'neutral'
  } as const satisfies Record<TrialSocket['state'], StatusTone>;
  const groups = $derived(trialSocketGroups(snapshot?.trial_sockets, trials?.trials));

  function rate(load?: number): number {
    return eventsPerSecond(load, capacity?.load_window_seconds ?? RATE_AVG_SECONDS);
  }

  function socketMeta(count: number, pod: string): string {
    const channels = t(count === 1 ? 'admin.shards.trialSocketMetaOne' : 'admin.shards.trialSocketMeta', { count });
    return pod ? `${pod} · ${channels}` : channels;
  }
</script>

<section aria-busy={loading}>
  <CardHead variant="list" headingLevel={2} title={t('admin.shards.trialConnections')} count={trials ? groups.length : undefined}>
    {#snippet actions()}
      {#if trials && stale}<Tag tone="warning" contain>{t('admin.shards.stale')}</Tag>{/if}
    {/snippet}
  </CardHead>
  {#if loading}
    <DeckList plain><SkeletonStack rows={2} height="3.25rem" /></DeckList>
  {:else if trials === null}
    <EmptyState title={t('admin.shards.trialUnavailable')} />
  {:else if !groups.length}
    <EmptyState title={t('admin.shards.trialEmpty')} />
  {:else}
    <DeckList plain>
      <ul class="bb-list" aria-label={t('admin.shards.trialConnections')}>
        {#each groups as group (group.slot)}
          <li>
            <TrialSocketRow
              title={t('admin.shards.trialSocket', { id: group.slot })}
              meta={socketMeta(group.channels, podIndex(nodes, group.socket?.node))}
              tone={group.socket ? SOCKET_TONE[group.socket.state] : 'neutral'}
              stateLabel={group.socket ? t(SOCKET_LABEL[group.socket.state]) : t(snapshot ? 'admin.shards.trialSocketUnowned' : 'admin.shards.stateUnknown')}
              rateText={`${rateLabel(rate(group.socket?.load))} ${t('admin.shards.eps')}`}
            />
          </li>
        {/each}
      </ul>
    </DeckList>
  {/if}
</section>
