<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import OverlayStudio from '#lib/routes/overlays/OverlayStudio.svelte';
  import PageNotice from '#lib/components/shared/PageNotice.svelte';
  import type { OverlaysSongqueuePageData } from '#lib/wire/overlays';

  let data: OverlaysSongqueuePageData = $props();
  const { t } = getI18n();
</script>

<svelte:head><title>{t('overlays.songsTitle')}</title></svelte:head>

{#if data.songs}
  <OverlayStudio page settings={data.songs} previewOrigin={data.previewOrigin} />
{:else}
  <PageNotice tone="warning">{t('overlays.unavailable')}</PageNotice>
{/if}
