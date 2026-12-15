<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { untrack } from 'svelte';
  import { goto } from '$app/navigation';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import type { SystemSettings } from '#lib/wire/overlays';
  import { songsFields } from './songs-form';
  import { poweredFields } from './powered-form';
  import { getOverlayDraft, matchingDraft, type StudioConfig } from './links';
  import { OverlayEditor } from './overlay-editor.svelte';
  import StyleGallery from './StyleGallery.svelte';
  import PoweredControls from './PoweredControls.svelte';
  import SystemLink from './SystemLink.svelte';
  import StudioFrame from './StudioFrame.svelte';
  import SongsControls from './SongsControls.svelte';
  import StudioPreview from './StudioPreview.svelte';

  let { settings, previewOrigin, powered = false, premium = false, page = false }: {
    settings: SystemSettings;
    previewOrigin: string;
    powered?: boolean;
    premium?: boolean;
    page?: boolean;
  } = $props();

  const { t } = getI18n();
  const draft = getOverlayDraft();
  const editor = new OverlayEditor<StudioConfig>({
    settings: () => settings,
    read: () => powered ? settings.config : settings.songs,
    fields: config => 'directions' in config ? poweredFields(config) : songsFields(config),
    action: untrack(() => powered ? 'save' : 'savesongs')
  });
  untrack(() => {
    const previous = matchingDraft(draft.current, settings);
    if (previous) editor.change(previous);
    draft.current = undefined;
  });

  const config = $derived(editor.config);
  let compared = $state.raw<StudioConfig>();
  const comparing = $derived(compared === config && editor.dirty);
  const preview = $derived(comparing ? editor.saved : config);
  const height = $derived(config.style === 'stripwide' ? 96 : 1080);
  const library = $derived('/overlays/browse/' + (powered ? 'support' : 'spotify') + '?id=' + settings.id);

  async function changeStyle() {
    if (editor.status === 'saving') return;
    draft.current = { id: settings.id, revision: editor.revision, config };
    await goto(library);
  }
</script>

{#snippet tools()}
  <StyleGallery onBrowse={page ? changeStyle : undefined} {config} {premium} {previewOrigin} onPick={editor.change} />
  <Button size="sm" variant="ghost" disabled={!editor.dirty} pressed={comparing}
    onclick={() => compared = comparing ? undefined : config}>{t('overlays.studio.compare')}</Button>
  {#if page}
    <SystemLink id={settings.id} sourceHeight={height} lockRotation={editor.dirty || editor.status === 'saving'} />
  {/if}
{/snippet}

<StudioFrame {page} titleId={powered ? 'powered-title' : 'songs-title'}
  title={t(powered ? 'overlays.poweredTitle' : 'overlays.songsTitle')}
  {tools} {editor} {library}>
  <div class="studio-grid">
    <div class="studio-main">
      <StudioPreview config={preview} {premium} {previewOrigin} {comparing} label={t(powered ? 'overlays.previewFrame' : 'overlays.songsPreviewFrame')} />
    </div>
    <Scroller class="studio-side" data-lenis-prevent>
      {#if 'directions' in config}
        <Stack gap={5}><PoweredControls {config} onChange={editor.change} /></Stack>
      {:else}
        <SongsControls {config} onChange={editor.change} />
      {/if}
    </Scroller>
  </div>
</StudioFrame>

<style>
  .studio-grid {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--bb-space-4);
  }
  .studio-main {
    display: flex;
    --scene-min: clamp(10rem, 25dvh, 18rem);
    flex-direction: column;
    gap: var(--bb-space-4);
    min-inline-size: 0;
  }
  .studio-grid > :global(.studio-side) { min-inline-size: 0; }
  @media (min-width: 1024px) {
    .studio-grid {
      flex: 1;
      min-block-size: 0;
      grid-template-rows: minmax(0, 1fr);
      grid-template-columns: minmax(0, 2fr) minmax(22rem, 1fr);
    }
    .studio-main > :global(.studio-scene) { flex: 1; min-block-size: 0; --scene-min: 0; }
    .studio-grid > :global(.studio-side) { min-block-size: 0; overscroll-behavior: contain; }
    .studio-grid > :global(.studio-side:has([aria-expanded="true"])) { overflow-y: hidden; }
    .studio-main { min-block-size: 0; }
  }
</style>
