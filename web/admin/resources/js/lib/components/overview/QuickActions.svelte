<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import Cluster from '@bagel/ui/svelte/Cluster.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';

  let { canNotify }: { canNotify: boolean } = $props();

  const { t } = getI18n();

  let q = $state('');
</script>

<div class="toolbar">
  <Cluster as="form" gap={2} method="GET" action="/users" aria-label={t('admin.overview.quickTitle')}>
    <div class="lookup">
      <SearchInput fill bind:value={q} placeholder={t('admin.overview.quickLookupPlaceholder')}
        aria-label={t('admin.overview.quickLookupPlaceholder')} />
    </div>
    <input type="hidden" name="q" value={q} />
    <Button variant="secondary" type="submit">{t('admin.overview.quickLookupCta')}</Button>
    <ButtonLink variant="ghost" href="/users">{t('admin.overview.allUsers')}</ButtonLink>
    {#if canNotify}
      <ButtonLink variant="ghost" href="/notifications">
        <Icon name="bell" /> {t('admin.overview.quickNotifications')}
      </ButtonLink>
    {/if}
  </Cluster>
</div>

<style>
  .toolbar { margin-block-end: var(--overview-gap); }
  .lookup { flex: 1 1 16rem; min-inline-size: 0; }
  @media (max-width: 600px) {
    .lookup { flex-basis: 60%; }
  }
</style>
