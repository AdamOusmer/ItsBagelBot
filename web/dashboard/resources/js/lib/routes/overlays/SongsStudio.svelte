<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { untrack, type Snippet } from 'svelte';
  import { goto } from '$app/navigation';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { songsPreviewUrl } from '@bagel/kit/overlays';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import type { SystemSettings } from '#lib/wire/overlays';
  import { songsFields } from './songs-form';
  import { getSongDraft } from './links';
  import { OverlayEditor } from './overlay-editor.svelte';
  import StudioFrame from './StudioFrame.svelte';
  import SongsControls from './SongsControls.svelte';
  import SongsPreview from './SongsPreview.svelte';

  let { songs, previewOrigin, browse = false, children }: {
    songs: SystemSettings;
    previewOrigin: string;
    browse?: boolean;
    children?: Snippet;
  } = $props();

  const { t } = getI18n();
  const draft = getSongDraft();
  const editor = new OverlayEditor({
    settings: () => songs,
    read: () => songs.songs,
    fields: songsFields,
    action: 'savesongs'
  });
  untrack(() => {
    const previous = draft.current;
    if (previous?.id === songs.id && previous.revision === songs.revision) editor.change(previous.config);
    draft.current = undefined;
  });

  const config = $derived(editor.config);
  const previewSrc = $derived(songsPreviewUrl(config, previewOrigin));
  const library = $derived('/overlays/browse/spotify?id=' + songs.id);

  async function changeStyle() {
    if (editor.status === 'saving') return;
    draft.current = { id: songs.id, revision: editor.revision, config };
    await goto(library);
  }
</script>

<StudioFrame page={browse} titleId="songs-title" title={t('overlays.songsTitle')} intro={t('overlays.songsIntro')} {editor} {library}>
  <div class="studio-grid">
    <div class="studio-main">
      <SongsPreview src={previewSrc} {config} label={t('overlays.songsPreviewFrame')} />
      {@render children?.()}
    </div>
    <Scroller class="studio-side" data-lenis-prevent>
      <SongsControls onBrowse={browse ? changeStyle : undefined} {config} {previewOrigin} onChange={editor.change} />
    </Scroller>
  </div>
</StudioFrame>

<style>
  .studio-grid {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--bb-space-6);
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
    .studio-main > :global(.songs-scene) { flex: 1; min-block-size: 0; --scene-min: 0; }
    .studio-grid > :global(.studio-side) { min-block-size: 0; overscroll-behavior: contain; }
    .studio-grid > :global(.studio-side:has([aria-expanded="true"])) { overflow-y: hidden; }
    .studio-main { align-self: start; block-size: min(100%, 48rem); }
  }
</style>
