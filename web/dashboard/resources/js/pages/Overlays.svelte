<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import Chip from '@bagel/ui/svelte/Chip.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import WidgetStudio from '#lib/routes/overlays/WidgetStudio.svelte';
  import OverlayStudio from '#lib/routes/overlays/OverlayStudio.svelte';
  import PageNotice from '#lib/components/shared/PageNotice.svelte';
  import OverlayList from '#lib/routes/overlays/OverlayList.svelte';
  import type { OverlaysPageData } from '#lib/wire/overlays';

  let data: OverlaysPageData = $props();
  const { t } = getI18n();
</script>

<svelte:head><title>{t('nav.overlays')}</title></svelte:head>

<section class="screen active overlays">
  <PageHead>
    <span class="page-title">
      <bb-fit class="page-title-copy"><span data-fit="">{t('nav.overlays')}</span></bb-fit>
      <Chip as="span" pressed>{t('modules.betaChip')}</Chip>
    </span>
  </PageHead>
  {#if data.readOnly}
    <PageNotice tone="info" role="note">{t('overlays.readOnly')}</PageNotice>
  {:else if !data.overlays}
    <PageNotice tone="warning">{t('overlays.unavailable')}</PageNotice>
  {:else}
    <OverlayList overlays={data.overlays} />
    {#each data.overlays as item (item.id)}
      {#if item.widget}<WidgetStudio settings={item} widget={item.widget} />{/if}
    {/each}
    {#if data.powered}
      <OverlayStudio powered settings={data.powered} premium={data.isPremium} previewOrigin={data.previewOrigin} />
    {/if}
    {#if data.songs}
      <OverlayStudio settings={data.songs} previewOrigin={data.previewOrigin} />
    {/if}
  {/if}
</section>

<style>
  .page-title { display: flex; align-items: center; gap: var(--bb-space-3); white-space: nowrap; }
  .page-title-copy { min-inline-size: 0; }
</style>
