<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { page } from '$app/state';
  import { getI18n } from '@bagel/kit/i18n/context';
  import PageNotice from '#lib/components/shared/PageNotice.svelte';
  import { createPoweredEditor } from '#lib/routes/overlays/powered-editor.svelte';
  import PoweredControls from '#lib/routes/overlays/PoweredControls.svelte';
  import PoweredPreview from '#lib/routes/overlays/PoweredPreview.svelte';
  import StudioFrame from '#lib/routes/overlays/StudioFrame.svelte';
  import SystemLink from '#lib/routes/overlays/SystemLink.svelte';
  import type { OverlaysPoweredPageData } from '#lib/wire/overlays';

  let data: OverlaysPoweredPageData = $props();
  const { t } = getI18n();

  const powered = createPoweredEditor(() => data);
</script>

<svelte:head><title>{t('overlays.poweredTitle')}</title></svelte:head>

<StudioFrame page titleId="powered-title" title={t('overlays.poweredTitle')} intro={t('overlays.poweredIntro')} saveState={powered.saveState}>
  {#if data.powered}
    <div class="studio-grid">
      <div class="studio-main">
        <PoweredPreview src={powered.previewSrc} />
      </div>
      <div class="studio-side">
        <PoweredControls config={powered.config} onChange={powered.change} />
        <SystemLink id={data.powered.id} initial={page.state?.poweredLink ?? ''} />
      </div>
    </div>
  {:else}
    <PageNotice tone="warning">{t('overlays.unavailable')}</PageNotice>
  {/if}
</StudioFrame>

<style>
  .studio-grid {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--bb-space-4);
  }
  .studio-main {
    display: flex;
    flex-direction: column;
    gap: var(--bb-space-4);
    min-inline-size: 0;
  }
  .studio-side { display: grid; gap: var(--bb-space-4); align-content: start; }
  @media (min-width: 1024px) {
    .studio-grid {
      flex: 1;
      min-block-size: 0;
      grid-template-columns: minmax(0, 2fr) minmax(20rem, 1fr);
    }
    .studio-main { min-block-size: 0; }
    .studio-main > :global(.scene) { flex: 1; min-block-size: 0; }
  }
</style>
