<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import PageNotice from '#lib/components/shared/PageNotice.svelte';
  import OverlayList from '#lib/routes/overlays/hub/OverlayList.svelte';
  import type { OverlaysHubPageData } from '#lib/wire/overlays';

  let data: OverlaysHubPageData = $props();
  const { t } = getI18n();
</script>

<svelte:head><title>{t('nav.overlays')}</title></svelte:head>

{#if data.readOnly}
  <PageNotice tone="info" role="note">{t('overlays.readOnly')}</PageNotice>
{:else if !data.overlays}
  <PageNotice tone="warning">{t('overlays.unavailable')}</PageNotice>
{:else}
  <OverlayList premium={data.isPremium} overlays={data.overlays} previewOrigin={data.previewOrigin} />
{/if}
