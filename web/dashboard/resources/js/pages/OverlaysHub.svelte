<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import BetaLabel from '#lib/components/shared/BetaLabel.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import PageNotice from '#lib/components/shared/PageNotice.svelte';
  import OverlayList from '#lib/routes/overlays/hub/OverlayList.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import type { OverlaysHubPageData } from '#lib/wire/overlays';

  let data: OverlaysHubPageData = $props();
  const { t } = getI18n();

  const canCreate = $derived(!data.readOnly && !!data.overlays);
</script>

<svelte:head><title>{t('nav.overlays')}</title></svelte:head>

<section class="screen active overlays">
  <PageHead description={t('overlays.subtitle')}>
    <span class="page-title">
      <bb-fit class="page-title-copy"><span data-fit="">{t('overlays.yours')}</span></bb-fit>
      <BetaLabel />
    </span>
    {#snippet trailing()}
      <div class="head-actions" class:hidden={!canCreate} inert={!canCreate}>
        <ButtonLink href="/overlays/browse">
          <Icon name="modules" size={16} />
          <bb-fit><span data-fit="">{t('overlays.songBrowse')}</span></bb-fit>
        </ButtonLink>
      </div>
    {/snippet}
  </PageHead>
  {#if data.readOnly}
    <PageNotice tone="info" role="note">{t('overlays.readOnly')}</PageNotice>
  {:else if !data.overlays}
    <PageNotice tone="warning">{t('overlays.unavailable')}</PageNotice>
  {:else}
    <OverlayList premium={data.isPremium} overlays={data.overlays} previewOrigin={data.previewOrigin} />
  {/if}
</section>

<style>
  .page-title { display: flex; align-items: center; gap: var(--bb-space-3); white-space: nowrap; }
  .page-title-copy { min-inline-size: 0; }
  .head-actions { display: flex; align-items: center; gap: var(--bb-space-3); }
  .head-actions.hidden { opacity: 0; visibility: hidden; }
</style>
