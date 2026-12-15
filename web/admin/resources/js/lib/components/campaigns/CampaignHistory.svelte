<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconTile from '@bagel/ui/svelte/IconTile.svelte';
  import SkeletonStack from '@bagel/ui/svelte/SkeletonStack.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Badge from '@bagel/ui/svelte/Badge.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import ManagementRow from '@bagel/ui/svelte/ManagementRow.svelte';
  import { giveawayDate } from '#lib/giveaway-workflow';
  import { CAMPAIGN_STATUS, dispatchedCount } from '#lib/campaign-workflow';
  import { applyStreamed } from '#lib/streamed-load';
  import type { CampaignWire } from '#lib/wire/campaigns';

  type History = { campaigns: CampaignWire[]; degraded: boolean };
  let { history }: { history: Promise<History> } = $props();

  const { locale, t } = getI18n();
  const number = new Intl.NumberFormat(locale);
  const formatter = new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeZone: 'UTC' });

  let result = $state.raw<History>();

  $effect(() => applyStreamed(history, (value) => { result = value; }));

  function meta(campaign: CampaignWire): string {
    return t('admin.campaigns.listMeta', {
      date: giveawayDate(campaign.created_at, formatter, t),
      sent: number.format(dispatchedCount(campaign.sends ?? {}))
    });
  }
</script>

<DeckList plain as="section">
  <CardHead variant="list" headingLevel={2} title={t('admin.campaigns.history')} count={result && !result.degraded ? result.campaigns.length : undefined} />
  <div class="history-body" aria-busy={!result}>
    {#if !result}
      <SkeletonStack rows={3} height="3.25rem" />
    {:else if result.degraded}
      <div class="history-error"><AlertBanner tone="danger" flush>{t('admin.campaigns.degraded')}</AlertBanner></div>
    {:else if result.campaigns.length === 0}
      <EmptyState title={t('admin.campaigns.empty')} />
    {:else}
      <ul class="bb-list">
        {#each result.campaigns as campaign (campaign.id)}
          <ManagementRow as="li" href={`/campaigns/${campaign.id}`} title={campaign.name} meta={meta(campaign)}>
            {#snippet leading()}
              <IconTile size="sm"><Icon name="bell" size={16} /></IconTile>
            {/snippet}
            {#snippet marks()}
              <span class="campaign-status">
                <Badge shape="status" tone={CAMPAIGN_STATUS[campaign.status].tone}><bb-fit><span data-fit>{t(CAMPAIGN_STATUS[campaign.status].label)}</span></bb-fit></Badge>
              </span>
            {/snippet}
          </ManagementRow>
        {/each}
      </ul>
    {/if}
  </div>
</DeckList>

<style>
  .history-body {
    min-block-size: 12rem;
  }

  .history-error {
    padding: var(--bb-space-3) var(--bb-space-4);
  }

  .campaign-status {
    display: inline-grid;
    inline-size: 6.5rem;
  }
</style>
