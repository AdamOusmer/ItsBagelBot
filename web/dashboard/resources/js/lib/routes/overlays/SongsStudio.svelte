<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { untrack, type Snippet } from 'svelte';
  import { page } from '$app/state';
  import { beforeNavigate, goto, invalidateAll } from '$app/navigation';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { defaultSongsConfig, songsPreviewUrl, type SongsConfig } from '@bagel/kit/overlays';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import type { SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
  import { Autosave } from '#lib/autosave.svelte';
  import type { SystemSettings } from '#lib/wire/overlays';
  import { songsFields } from './songs-form';
  import SongsControls from './SongsControls.svelte';
  import SongsPreview from './SongsPreview.svelte';

  let { songs, previewOrigin, browse = false, saveState = $bindable('idle'), flush = $bindable(), children }: {
    songs: SystemSettings | null;
    previewOrigin: string;
    browse?: boolean;
    saveState?: SaveState;
    flush?: () => Promise<void>;
    children?: Snippet;
  } = $props();

  const { t } = getI18n();

  const loadedConfig = (): SongsConfig => structuredClone(songs?.songs ?? defaultSongsConfig());

  let config = $state(untrack(loadedConfig));

  const autosave = new Autosave({
    action: 'savesongs',
    revision: untrack(() => songs?.revision ?? 0),
    onConflict: async () => {
      await invalidateAll();
      syncSongs();
    },
    text: { failed: () => t('overlays.saveFailed'), conflict: () => t('overlays.conflict') }
  });

  const previewSrc = $derived(songsPreviewUrl(config, previewOrigin));
  const SAVE_PRIORITY: SaveState[] = ['error', 'saving', 'saved'];

  $effect(() => {
    saveState = SAVE_PRIORITY.find((state) => Object.values(autosave.status).includes(state)) ?? 'idle';
  });

  flush = () => autosave.flush();

  function syncSongs() {
    config = loadedConfig();
    autosave.reset(songs?.revision ?? 0);
  }

  $effect(() => {
    void songs;
    untrack(syncSongs);
  });

  function change(next: SongsConfig) {
    config = next;
    autosave.schedule('songs', { ...songsFields(next), id: String(songs?.id ?? 0) });
  }

  async function changeStyle() {
    await autosave.flush();
    if (!songs || autosave.status.songs === 'error') return;
    await goto('/overlays/browse/spotify?id=' + songs.id, { state: { songsLink: page.state?.songsLink } });
  }

  beforeNavigate(() => void autosave.flush());
</script>

<div class="studio-grid">
  <div class="studio-main">
    <SongsPreview src={previewSrc} {config} label={t('overlays.songsPreviewFrame')} />
    {@render children?.()}
  </div>
  <Scroller class="studio-side" data-lenis-prevent>
    <SongsControls onBrowse={browse ? changeStyle : undefined} {config} {previewOrigin} onChange={change} />
  </Scroller>
</div>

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
