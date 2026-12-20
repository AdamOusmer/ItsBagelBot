<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import OverlayStudio from '#lib/routes/overlays/OverlayStudio.svelte';
  import PageNotice from '#lib/components/shared/PageNotice.svelte';
  import type { SystemSettings } from '#lib/wire/overlays';

  let data: { mcsr: SystemSettings | null; previewOrigin: string } = $props();
  const { t } = getI18n();
</script>

<svelte:head><title>MCSR Ranked</title></svelte:head>

{#if data.mcsr}
  <OverlayStudio page ranked settings={data.mcsr} previewOrigin={data.previewOrigin} />
{:else}
  <PageNotice tone="warning">{t('overlays.unavailable')}</PageNotice>
{/if}
