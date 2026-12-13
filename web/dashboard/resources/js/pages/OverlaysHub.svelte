<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import Chip from '@bagel/ui/svelte/Chip.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import PageNotice from '#lib/components/shared/PageNotice.svelte';
  import OverlayList from '#lib/routes/overlays/hub/OverlayList.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import type { OverlaysHubPageData } from '#lib/wire/overlays';

  let data: OverlaysHubPageData = $props();
  const { t } = getI18n();

  const canCreate = $derived(!data.readOnly && !!data.overlays);
</script>

<svelte:head><title>{t('nav.overlays')}</title></svelte:head>

<section data-lenis-prevent-wheel class="screen active overlays">
  <PageHead class="main-head">
    <span class="page-title">
      <bb-fit class="page-title-copy"><span data-fit="">{t('nav.overlays')}</span></bb-fit>
      <Chip as="span" pressed>{t('modules.betaChip')}</Chip>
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
  <div class="intro bb-fit-box">
    <Text as="p" size="sm" tone="muted"><bb-fit mode="block">{t('overlays.subtitle')}</bb-fit></Text>
  </div>
  {#if data.readOnly}
    <PageNotice tone="info" role="note">{t('overlays.readOnly')}</PageNotice>
  {:else if !data.overlays}
    <PageNotice tone="warning">{t('overlays.unavailable')}</PageNotice>
  {:else}
    <OverlayList overlays={data.overlays} previewOrigin={data.previewOrigin} />
  {/if}
</section>

<style>
  .page-title { display: flex; align-items: center; gap: var(--bb-space-3); white-space: nowrap; }
  .page-title-copy { min-inline-size: 0; }
  .overlays :global(.main-head) { margin-block-end: var(--bb-space-1); }
  .head-actions { display: flex; align-items: center; gap: var(--bb-space-3); }
  .head-actions.hidden { opacity: 0; visibility: hidden; }
  .intro {
    block-size: 1.5rem;
    min-inline-size: 0;
    margin-block-end: var(--bb-space-5);
    align-content: center;
    white-space: nowrap;
  }
  @media (max-width: 640px) {
    .head-actions { flex-wrap: wrap; gap: var(--bb-space-2); }
    .intro { block-size: 3em; line-height: 1.5; white-space: normal; align-content: start; }
  }
</style>
