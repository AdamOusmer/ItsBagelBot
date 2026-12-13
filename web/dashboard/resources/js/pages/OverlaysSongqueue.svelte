<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { page } from '$app/state';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
  import PageNotice from '#lib/components/shared/PageNotice.svelte';
  import SongsStudio from '#lib/routes/overlays/SongsStudio.svelte';
  import StudioFrame from '#lib/routes/overlays/StudioFrame.svelte';
  import SystemLink from '#lib/routes/overlays/SystemLink.svelte';
  import type { OverlaysSongqueuePageData } from '#lib/wire/overlays';

  let data: OverlaysSongqueuePageData = $props();
  const { t } = getI18n();

  let saveState = $state<SaveState>('idle');
</script>

<svelte:head><title>{t('overlays.songsTitle')}</title></svelte:head>

<StudioFrame page titleId="songs-title" title={t('overlays.songsTitle')} intro={t('overlays.songsIntro')} {saveState}>
  {#if data.songs}
    <SongsStudio browse songs={data.songs} previewOrigin={data.previewOrigin} bind:saveState>
      <SystemLink id={data.songs.id} initial={page.state?.songsLink ?? ''} />
    </SongsStudio>
  {:else}
    <PageNotice tone="warning">{t('overlays.unavailable')}</PageNotice>
  {/if}
</StudioFrame>
