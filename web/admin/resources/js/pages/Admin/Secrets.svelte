<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import { invalidate } from '$app/navigation';
  import { getI18n } from '@bagel/kit/i18n/context';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import ManagementRow from '@bagel/ui/svelte/ManagementRow.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import Skeleton from '@bagel/ui/svelte/Skeleton.svelte';
  import { allows } from '#lib/access';
  import FilterTabs from '#lib/components/FilterTabs.svelte';
  import CredentialDialog from '#lib/components/secrets/CredentialDialog.svelte';
  import SecretGenerator from '#lib/components/secrets/SecretGenerator.svelte';
  import ServiceRow from '#lib/components/secrets/ServiceRow.svelte';
  import type { SecretVerb } from '#lib/components/secrets/secret-dialogs';
  import { deferred } from '@bagel/kit/inertia';
  import type { DbCredentialStatus } from '#lib/wire/secrets';
  import { applyStreamed } from '#lib/streamed-load';

  let data = $props();

  const { locale, t } = getI18n();
  const numberFormat = new Intl.NumberFormat(locale);
  const canManage = $derived(allows(data.role, 'secrets.manage'));

  const STATUS_LABELS = {
    all: 'admin.secrets.filterAll',
    readable: 'admin.secrets.filterReadable',
    unavailable: 'admin.secrets.filterUnavailable'
  } as const;
  type StatusFilter = keyof typeof STATUS_LABELS;
  const statusFilters = Object.keys(STATUS_LABELS) as StatusFilter[];

  let statuses = $state.raw<DbCredentialStatus[] | null>();
  let statusFilter = $state<StatusFilter>('all');
  let pending = $state.raw<{ verb: SecretVerb; service: DbCredentialStatus } | null>(null);
  let generatorOpen = $state(false);
  let refreshing = $state(false);

  $effect(() => {
    applyStreamed(deferred(data.statuses), (value) => {
      statuses = value;
      refreshing = false;
    });
  });

  const groups = $derived({
    all: statuses,
    readable: statuses?.filter((service) => service.canReadDoppler),
    unavailable: statuses?.filter((service) => !service.canReadDoppler)
  });
  const services = $derived(groups[statusFilter]);
  const counts = $derived({
    all: statuses?.length ?? data.serviceCount,
    readable: groups.readable?.length,
    unavailable: groups.unavailable?.length
  });
  const filterOptions = $derived(statusFilters.map((value) => {
    const count = counts[value];
    return { value, label: t(STATUS_LABELS[value]), count: count === undefined ? '' : numberFormat.format(count) };
  }));

  async function refresh() {
    if (refreshing) return;
    refreshing = true;
    await invalidate('admin:secrets');
  }
</script>

<section class="screen active">
  <PageHead compact description={t('admin.secrets.description')}>
    {t('admin.secrets.titlePre')}<em>{t('admin.secrets.titleEm')}</em>
    {#snippet trailing()}
      <Button variant="secondary" onclick={() => (generatorOpen = true)}>
        <Icon name="lock" size={16} />
        {t('admin.secrets.genTitle')}
      </Button>
    {/snippet}
  </PageHead>

  <FilterTabs
    options={filterOptions}
    bind:value={() => statusFilter, (value) => (statusFilter = value as StatusFilter)}
    label={t('admin.secrets.filterLabel')}
    countWidth="2ch"
  />

  <DeckList plain style="margin-block-start: var(--bb-space-4)" aria-busy={statuses === undefined || refreshing}>
    {#if statuses === undefined}
      <ul class="bb-list" aria-hidden="true">
        {#each Array(data.serviceCount) as _, index (index)}
          <li>
            <ManagementRow selectable={false}>
              {#snippet primary()}
                <div class="row-skeleton">
                  <div class="row-skeleton-text">
                    <Skeleton width="min(16ch, 90%)" height="20px" variant="block" />
                    <Skeleton width="min(20ch, 70%)" height="16px" variant="block" />
                  </div>
                  <Skeleton width="4.5rem" variant="pill" />
                </div>
              {/snippet}
            </ManagementRow>
          </li>
        {/each}
      </ul>
    {:else if statuses === null}
      <AlertBanner>
        {t('admin.secrets.statusFailed')}
        {#snippet actions()}
          <Button variant="ghost" onclick={refresh} busy={refreshing}>{t('common.retry')}</Button>
        {/snippet}
      </AlertBanner>
    {:else if services?.length}
      <ul class="bb-list">
        {#each services as service (service.id)}
          <ServiceRow {service} {canManage} {refreshing} onAction={(verb) => (pending = { verb, service })} />
        {/each}
      </ul>
    {:else}
      <EmptyState
        title={t('admin.secrets.empty')}
        body={statusFilter === 'all' ? undefined : t('admin.secrets.emptyFilter')}
        role="status"
      />
    {/if}
  </DeckList>
</section>

{#if pending}
  <CredentialDialog
    service={pending.service}
    verb={pending.verb}
    onClose={() => (pending = null)}
    onSaved={refresh}
  />
{/if}

{#if generatorOpen}
  <SecretGenerator onClose={() => (generatorOpen = false)} />
{/if}

<style>
  .row-skeleton {
    display: flex;
    align-items: center;
    gap: var(--bb-space-3);
  }

  .row-skeleton-text {
    display: grid;
    gap: 2px;
    flex: 1;
    min-inline-size: 0;
  }
</style>
