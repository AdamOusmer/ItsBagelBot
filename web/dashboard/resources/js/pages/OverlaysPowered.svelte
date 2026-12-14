<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import OverlayStudio from '#lib/routes/overlays/OverlayStudio.svelte';
  import PageNotice from '#lib/components/shared/PageNotice.svelte';
  import type { OverlaysPoweredPageData } from '#lib/wire/overlays';

  let data: OverlaysPoweredPageData = $props();
  const { t } = getI18n();
</script>

<svelte:head><title>{t('overlays.poweredTitle')}</title></svelte:head>

{#if data.powered}
  <OverlayStudio page powered settings={data.powered} premium={data.isPremium} previewOrigin={data.previewOrigin} />
{:else}
  <PageNotice tone="warning">{t('overlays.unavailable')}</PageNotice>
{/if}
