<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import '@bagel/ui/styles/elements/row-body.css';
  import '@bagel/ui/styles/elements/swatch.css';
  import ManagementRow from '@bagel/ui/svelte/ManagementRow.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { getI18n } from '@bagel/kit';
  import RowDeleteButton from '#lib/components/shared/RowDeleteButton.svelte';

  const { t } = getI18n();

  let {
    label,
    reward,
    bound,
    swatch,
    controls,
    expanded = false,
    onExpand,
    onDelete
  }: {
    label: string;
    reward: { title: string; cost: number; color: string } | null;
    bound: boolean;
    swatch: string;
    controls: string;
    expanded?: boolean;
    onExpand: () => void;
    onDelete: () => void;
  } = $props();
</script>

<ManagementRow
  label={expanded ? t('spotify.reward.closeEditor') : undefined}
  selected={expanded}
  {expanded}
  {controls}
  onSelect={onExpand}
>
  {#snippet primary()}
    <span class="bb-row-body bb-row-body--device">
      <span class="bb-row-body__lead">
        <span class="bb-swatch" style="--sw: {reward?.color || swatch}" aria-hidden="true"></span>
        <span class="bb-row-body__stack">
          <span class="bb-row-body__name bb-row-body__name--display" class:bb-row-body__name--muted={!bound}>{label}</span>
          <Text as="span" size="xs" mono tone="muted">{t('spotify.reward.rowHint')}</Text>
        </span>
      </span>
      <span class="bb-row-body__stack bb-row-body__status">
        {#if bound && reward}
          <Text as="span" size="sm" truncate>{reward.title || label}</Text>
          {#if reward.cost}<Text as="span" size="xs" mono tone="accent">{t('spotify.reward.costPts', { n: reward.cost.toLocaleString() })}</Text>{/if}
        {:else}
          <span class="unset-tag"><Tag tone="quiet" mark="hollow">{t('spotify.reward.notSetUp')}</Tag></span>
        {/if}
      </span>
      <span class="bb-row-body__chev" class:is-open={expanded} aria-hidden="true"><Icon name="chevron" size={13} /></span>
    </span>
  {/snippet}
  {#snippet actions()}
    {#if bound}
      <RowDeleteButton label={reward?.title ? t('spotify.reward.removeAria', { name: reward.title }) : t('spotify.delete.reward')} onclick={onDelete} />
    {/if}
  {/snippet}
</ManagementRow>

<style>
  .unset-tag { align-self: flex-start; }
</style>
