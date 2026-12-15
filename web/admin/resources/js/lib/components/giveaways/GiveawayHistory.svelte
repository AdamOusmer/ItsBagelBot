<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Cluster from '@bagel/ui/svelte/Cluster.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconTile from '@bagel/ui/svelte/IconTile.svelte';
  import SkeletonStack from '@bagel/ui/svelte/SkeletonStack.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import ManagementRow from '@bagel/ui/svelte/ManagementRow.svelte';
  import Badge from '@bagel/ui/svelte/Badge.svelte';
  import FilterTabs from '#lib/components/FilterTabs.svelte';
  import { applyStreamed } from '#lib/streamed-load';
  import { CAMPAIGN_STATUS, campaignCounts, giveawayDate, giveawayPrize, type CampaignFilter } from '#lib/giveaway-workflow';
  import type { GiveawayWire } from '#lib/wire/giveaways';

  type History = { giveaways: GiveawayWire[]; degraded: boolean };
  let { history }: { history: Promise<History> } = $props();

  const { locale, t } = getI18n();
  const number = new Intl.NumberFormat(locale);
  const formatter = new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeZone: 'UTC' });
  const statuses = Object.keys(CAMPAIGN_STATUS) as CampaignFilter[];

  let result = $state.raw<History>();
  let filter = $state<CampaignFilter>('all');
  const giveaways = $derived(result?.giveaways ?? []);
  const counts = $derived(campaignCounts(giveaways));
  const filtersDisabled = $derived(!result || result.degraded);
  const filterOptions = $derived(statuses.map((value) => ({
    value,
    label: t(CAMPAIGN_STATUS[value].label),
    count: filtersDisabled ? '' : number.format(counts[value])
  })));
  const visible = $derived(filter === 'all' ? giveaways : giveaways.filter((giveaway) => giveaway.status === filter));

  $effect(() => applyStreamed(history, (value) => { result = value; }));
</script>

<Cluster gap={3}>
  <div class="filters">
    <FilterTabs
      options={filterOptions}
      bind:value={() => filter, (value) => (filter = value as CampaignFilter)}
      label={t('admin.giveaways.state')}
      disabled={filtersDisabled}
      countWidth="3ch"
    />
  </div>
  <ButtonLink href="#giveaway-draft" style="inline-size: min(100%, 13rem)">
    <Icon name="plus" size={16} />
    <bb-fit><span data-fit>{t('admin.giveaways.create')}</span></bb-fit>
  </ButtonLink>
</Cluster>

<DeckList plain as="section">
  <CardHead variant="list" headingLevel={2} title={t('admin.giveaways.history')} count={result && !result.degraded ? visible.length : undefined} />
  <div class="history-body" aria-busy={!result}>
    {#if !result}
      <SkeletonStack rows={4} height="3.25rem" />
    {:else if result.degraded}
      <div class="history-error"><AlertBanner tone="danger" flush>{t('admin.giveaways.degraded')}</AlertBanner></div>
    {:else if visible.length === 0}
      <EmptyState title={t(giveaways.length ? 'admin.giveaways.noMatches' : 'admin.giveaways.empty')} />
    {:else}
      {#key filter}
        <ul class="bb-list">
          {#each visible as giveaway (giveaway.id)}
            <ManagementRow
              as="li"
              href={`/giveaways/${encodeURIComponent(giveaway.id)}`}
              title={giveaway.title}
              meta={`${giveawayPrize(giveaway, number, t)} · ${giveawayDate(giveaway.createdAt, formatter, t)}`}
            >
              {#snippet leading()}
                <IconTile size="sm"><Icon name="coins" size={16} /></IconTile>
              {/snippet}
              {#snippet marks()}
                <span class="campaign-status">
                  <Badge shape="status" tone={CAMPAIGN_STATUS[giveaway.status].tone}><bb-fit><span data-fit>{t(CAMPAIGN_STATUS[giveaway.status].label)}</span></bb-fit></Badge>
                </span>
              {/snippet}
            </ManagementRow>
          {/each}
        </ul>
      {/key}
    {/if}
  </div>
</DeckList>

<style>
  .filters { flex: 1 1 30rem; min-inline-size: 0; }

  .history-body {
    min-block-size: 16rem;
  }

  .history-error {
    padding: var(--bb-space-3) var(--bb-space-4);
  }

  .campaign-status {
    display: inline-grid;
    inline-size: 6rem;
  }
</style>
