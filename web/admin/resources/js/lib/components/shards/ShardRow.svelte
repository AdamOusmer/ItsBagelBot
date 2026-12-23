<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { Shard } from '@bagel/kit';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import ManagementRow from '@bagel/ui/svelte/ManagementRow.svelte';
  import StatusDot from '@bagel/ui/svelte/StatusDot.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import LoadMeter from './LoadMeter.svelte';
  import { rateLabel, shardBadge } from './shard-state';

  let { shard, pod, expanded, onToggle, eps, burstEps, utilization, ratedEps, targetUtilization }: {
    shard: Shard;
    pod: string;
    expanded: boolean;
    onToggle: () => void;
    eps: number;
    burstEps: number;
    utilization: number;
    ratedEps: number;
    targetUtilization: number;
  } = $props();

  const { t } = getI18n();
  const badge = $derived(shardBadge(shard));
  const stateLabel = $derived(t(badge.label));
  const meta = $derived(t('admin.shards.rowMeta', { host: shard.host || t('admin.shards.unknownHost'), pod: pod || '-' }));
  const detail = $derived(t('admin.shards.rowDetail', {
    bound: t(shard.bound ? 'admin.shards.bound' : 'admin.shards.unbound'),
    attempts: String(shard.attempts ?? 0)
  }));
  const capacity = $derived(t('admin.shards.socketCapacity', { eps: rateLabel(eps), capacity: rateLabel(ratedEps) }));
  const target = $derived(t('admin.shards.targetLoad', { pct: String(targetUtilization) }));
</script>

{#snippet detailBody()}
  <div class="detail">
    <LoadMeter {eps} {burstEps} {utilization} {targetUtilization} showTarget />
    <div class="detail-limits">
      <Text as="div" size="xs" tone="muted">{capacity}</Text>
      <Text as="div" size="xs" tone="muted" style="text-align: end">{target}</Text>
    </div>
    <Text as="div" size="xs" tone="muted">{detail}</Text>
    {#if shard.handshake_in_flight}
      <Text as="div" size="xs" tone="accent">{t('admin.shards.handshaking')}</Text>
    {/if}
  </div>
{/snippet}

<ManagementRow
  selected={expanded}
  {expanded}
  onSelect={onToggle}
  title={t('admin.shards.rowId', { id: String(shard.shard_id) })}
  {meta}
  below={expanded ? detailBody : undefined}
>
  {#snippet marks()}
    <span class="marks">
      <StatusDot tone={badge.tone} flat />
      <Text as="span" size="xs" tone={badge.tone === 'neutral' ? 'muted' : badge.tone}>
        <bb-fit><span data-fit>{stateLabel}</span></bb-fit>
      </Text>
      <Text as="span" size="xs" mono tone="muted">{rateLabel(eps)} {t('admin.shards.eps')}</Text>
      <span class="chevron" class:open={expanded} aria-hidden="true"><Icon name="chevron" size={14} /></span>
    </span>
  {/snippet}
</ManagementRow>

<style>
  .marks {
    display: flex;
    align-items: center;
    gap: var(--bb-space-2);
  }

  .chevron {
    display: inline-flex;
    color: var(--bb-muted);
    transition: transform var(--bb-dur-fast) ease;
  }

  .chevron.open {
    transform: rotate(180deg);
  }

  .detail {
    display: grid;
    gap: var(--bb-space-2);
    padding-block-start: var(--bb-space-1);
    max-inline-size: 28rem;
  }

  .detail-limits {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    gap: var(--bb-space-2);
  }

  @media (prefers-reduced-motion: reduce) {
    .chevron { transition: none; }
  }
</style>
