<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import PetStudio from '#lib/routes/overlays/PetStudio.svelte';
  import PageNotice from '#lib/components/shared/PageNotice.svelte';
  import type { OverlaysPetPageData } from '#lib/wire/overlays';

  let data: OverlaysPetPageData = $props();
  const { t } = getI18n();
</script>

<svelte:head><title>{t('overlays.pet.title')}</title></svelte:head>

{#if data.pet}
  <PetStudio settings={data.pet} previewOrigin={data.previewOrigin} extensionId={data.extensionId} />
{:else}
  <PageNotice tone="warning">{t('overlays.unavailable')}</PageNotice>
{/if}
