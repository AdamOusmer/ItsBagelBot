<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import VisuallyHidden from '@bagel/ui/svelte/VisuallyHidden.svelte';
	import '@bagel/ui/styles/elements/typography.css';
  import { enhance, type SubmitFunction } from '$app/forms';
  import '@bagel/ui/styles/elements/row-body.css';
  import '@bagel/ui/styles/elements/swatch.css';
  import ManagementRow from '@bagel/ui/svelte/ManagementRow.svelte';
  import Switch from '@bagel/ui/svelte/Switch.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import { getI18n, type ChannelPointReward } from '@bagel/kit';
  import RowDeleteButton from '#lib/components/shared/RowDeleteButton.svelte';

  const { t } = getI18n();

  let {
    reward,
    index = undefined as number | undefined,
    expanded = false,
    onExpand,
    onDelete,
    pending = false,
    toggleSubmit
  }: {
    reward: ChannelPointReward;
    index?: number;
    expanded?: boolean;
    onExpand: () => void;
    onDelete: () => void;
    pending?: boolean;
    toggleSubmit: SubmitFunction;
  } = $props();

  const r = $derived(reward);
  const idx = $derived(index !== undefined ? String(index).padStart(2, '0') : '');
</script>

<ManagementRow as="li" selected={expanded} {expanded} controls="reward-editor" onSelect={onExpand}>
  {#snippet primary()}
    <span class="prow bb-row-body bb-row-body--stack" style:--row-stack-gap="6px">
      {#if idx}<span class="bb-row-body__idx" aria-hidden="true">{idx}</span>{/if}
      <span class="reward">
        <span class="reward-name">
          <span class="bb-swatch bb-swatch--sm" style="--sw: {r.backgroundColor || '#9147ff'}" aria-hidden="true"></span>
          <span class="bb-row-body__name bb-row-body__name--display">{r.title}</span>
        </span>
        <span class="tags">
          {#if r.maxPerStreamEnabled && r.maxPerStream === 1}
            <Tag tone="bare">{t('channelpoints.chipOnce')}</Tag>
          {:else if r.maxPerStreamEnabled}
            <Tag tone="bare">{t('channelpoints.chipPerStream', { n: r.maxPerStream })}</Tag>
          {/if}
          {#if r.maxPerUserPerStreamEnabled}<Tag tone="bare">{t('channelpoints.chipPerUser', { n: r.maxPerUserPerStream })}</Tag>{/if}
          {#if r.globalCooldownEnabled}<Tag tone="bare">{t('channelpoints.chipCooldown', { n: r.globalCooldownSeconds })}</Tag>{/if}
          {#if r.isUserInputRequired}<Tag tone="bare">{t('channelpoints.chipInput')}</Tag>{/if}
          {#if r.onRedeem === 'cancel'}<Tag tone="bare">{t('channelpoints.chipRefund')}</Tag>{/if}
          {#if r.counter}<Tag tone="bare">{t('channelpoints.chipCounterName', { name: r.counter })}</Tag>{/if}
          {#if r.points > 0}<Tag tone="bare">{t('channelpoints.chipPointsAward', { n: r.points })}</Tag>{/if}
        </span>
      </span>
      <span class="resp">
        {#if r.action === 'chat'}
          {r.message || '{user} redeemed {reward}!'}
        {:else}
          <span class="silent">{t('channelpoints.chipSilent')}</span>
        {/if}
      </span>
      <span class="bb-row-body__meta meta">
        <span class="bb-row-body__val bb-row-body__val--xs"><VisuallyHidden>{t('channelpoints.fieldCost')}: </VisuallyHidden>{r.cost.toLocaleString()}</span>
        <Tag tone={r.isEnabled ? 'live' : 'quiet'} mark={r.isEnabled ? 'solid' : 'hollow'}>
          {r.isEnabled ? t('channelpoints.stateVisible') : t('channelpoints.stateHidden')}
        </Tag>
      </span>
    </span>
  {/snippet}
  {#snippet actions()}
    <form method="POST" action="?/visibility" use:enhance={toggleSubmit}>
      <input type="hidden" name="id" value={r.id} />
      <input type="hidden" name="is_enabled" value={String(!r.isEnabled)} />
      <Switch disabled={pending} type="submit" checked={r.isEnabled} label={t('channelpoints.toggleAria', { name: r.title })} />
    </form>
    <RowDeleteButton label={t('channelpoints.deleteAria', { name: r.title })} onclick={onDelete} />
  {/snippet}
</ManagementRow>

<style>
  .prow { --row-cols: 28px minmax(150px, 1fr) minmax(0, 1.6fr) auto; }

  .reward { display: flex; flex-direction: column; gap: 4px; min-width: 0; }
  .reward-name { display: inline-flex; align-items: center; gap: 8px; min-width: 0; }

  .tags { display: flex; gap: 8px; min-width: 0; min-block-size: 12px; overflow: hidden; white-space: nowrap; }
  .resp {
    font-family: var(--bb-font-body);
    font-size: var(--bb-text-sm);
    color: var(--bb-muted);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    min-width: 0;
  }
  .silent { opacity: 0.6; font-style: italic; }

  .meta { flex-direction: column; align-items: flex-end; gap: 4px; }

  @media (max-width: 760px) {
    .resp {
      white-space: normal;
      display: -webkit-box;
      -webkit-line-clamp: 2;
      line-clamp: 2;
      -webkit-box-orient: vertical;
    }
    .meta { flex-direction: row; align-items: center; gap: 12px; }
  }
</style>
