<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import { invalidate } from '$app/navigation';
  import { getI18n } from '@bagel/kit/i18n/context';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import Grid from '@bagel/ui/svelte/Grid.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import Skeleton from '@bagel/ui/svelte/Skeleton.svelte';
  import { allows } from '#lib/access';
  import FilterTabs from '#lib/components/FilterTabs.svelte';
  import CredentialDialog from '#lib/components/secrets/CredentialDialog.svelte';
  import SecretGenerator from '#lib/components/secrets/SecretGenerator.svelte';
  import ServiceCard from '#lib/components/secrets/ServiceCard.svelte';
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
  </PageHead>

  <div class="inventory-tools">
    <FilterTabs
      options={filterOptions}
      bind:value={() => statusFilter, (value) => (statusFilter = value as StatusFilter)}
      label={t('admin.secrets.filterLabel')}
      countWidth="2ch"
    />
    <Button variant="secondary" onclick={() => (generatorOpen = true)} block>
      <Icon name="lock" size={16} />
      <bb-fit>{t('admin.secrets.genTitle')}</bb-fit>
    </Button>
  </div>

  <div class="service-inventory" aria-busy={statuses === undefined || refreshing}>
    {#if statuses === undefined}
      <Grid min="19rem">
        {#each Array(data.serviceCount) as _, i (i)}
          <div class="service-slot" aria-hidden="true">
            <Skeleton variant="block" height="100%" />
          </div>
        {/each}
      </Grid>
    {:else if statuses === null}
      <AlertBanner>
        {t('admin.secrets.statusFailed')}
        {#snippet actions()}
          <Button variant="ghost" onclick={refresh} busy={refreshing}>{t('common.retry')}</Button>
        {/snippet}
      </AlertBanner>
    {:else if services?.length}
      <Grid min="19rem">
        {#each services as service (service.id)}
          <div class="service-slot">
            <ServiceCard {service} {canManage} {refreshing} onAction={(verb) => (pending = { verb, service })} />
          </div>
        {/each}
      </Grid>
    {:else}
      <EmptyState
        title={t('admin.secrets.empty')}
        body={statusFilter === 'all' ? undefined : t('admin.secrets.emptyFilter')}
        role="status"
      />
    {/if}
  </div>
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
  .inventory-tools {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 13rem;
    align-items: center;
    gap: var(--bb-space-3);
    margin-block-end: var(--bb-space-4);
  }

  @media (max-width: 800px) {
    .inventory-tools { grid-template-columns: minmax(0, 1fr); }
  }

  .service-inventory {
    --service-height: 13.5rem;
  }

  .service-slot {
    min-block-size: var(--service-height);
    min-inline-size: 0;
  }
</style>
