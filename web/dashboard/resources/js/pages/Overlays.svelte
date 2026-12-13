<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import Chip from '@bagel/ui/svelte/Chip.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import type { SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
  import PageNotice from '#lib/components/shared/PageNotice.svelte';
  import { createPoweredEditor } from '#lib/routes/overlays/powered-editor.svelte';
  import OverlayList from '#lib/routes/overlays/OverlayList.svelte';
  import PoweredControls from '#lib/routes/overlays/PoweredControls.svelte';
  import PoweredPreview from '#lib/routes/overlays/PoweredPreview.svelte';
  import SongsStudio from '#lib/routes/overlays/SongsStudio.svelte';
  import StudioFrame from '#lib/routes/overlays/StudioFrame.svelte';
  import type { OverlaysPageData } from '#lib/wire/overlays';

  let data: OverlaysPageData = $props();
  const { t } = getI18n();

  const powered = createPoweredEditor(() => data);
  let songsSaveState = $state<SaveState>('idle');
  let flushSongs = $state<() => Promise<void>>();

  async function flushAll() {
    await powered.flush();
    await flushSongs?.();
  }
</script>

<svelte:head><title>{t('nav.overlays')}</title></svelte:head>

<section data-lenis-prevent-wheel class="screen active overlays">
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
    <OverlayList overlays={data.overlays} beforeChange={flushAll} />
    {#if data.powered}
      <StudioFrame titleId="powered-title" title={t('overlays.poweredTitle')} intro={t('overlays.poweredIntro')} saveState={powered.saveState}>
        <div class="studio-grid">
          <div class="studio-main">
            <PoweredPreview src={powered.previewSrc} />
          </div>
          <div class="studio-side">
            <PoweredControls config={powered.config} onChange={powered.change} />
          </div>
        </div>
      </StudioFrame>
    {/if}
    {#if data.songs}
      <StudioFrame titleId="songs-title" title={t('overlays.songsTitle')} intro={t('overlays.songsIntro')} saveState={songsSaveState}>
        <SongsStudio songs={data.songs} previewOrigin={data.previewOrigin} bind:saveState={songsSaveState} bind:flush={flushSongs} />
      </StudioFrame>
    {/if}
  {/if}
</section>

<style>
  .page-title { display: flex; align-items: center; gap: var(--bb-space-3); white-space: nowrap; }
  .page-title-copy { min-inline-size: 0; }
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
  .studio-side {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--bb-space-4);
  }
  @media (min-width: 1024px) {
    .studio-grid {
      flex: 1;
      min-block-size: 0;
      grid-template-columns: minmax(0, 2fr) minmax(20rem, 1fr);
    }
    .studio-main { min-block-size: 0; }
    .studio-main > :global(.scene) { flex: 1; min-block-size: 0; }
    .studio-side { display: flex; flex-direction: column; }
    .studio-side > :global(.dock) { display: flex; flex: 1; flex-direction: column; }
  }
  @media (max-width: 640px) {
    .studio-side { grid-template-columns: minmax(0, 1fr); }
  }
</style>
