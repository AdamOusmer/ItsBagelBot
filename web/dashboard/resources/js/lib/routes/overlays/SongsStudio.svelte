<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { untrack, type Snippet } from 'svelte';
  import { beforeNavigate, invalidateAll } from '$app/navigation';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { defaultSongsConfig, songsPreviewUrl, type SongsConfig } from '@bagel/kit/overlays';
  import type { SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
  import { Autosave } from '#lib/autosave.svelte';
  import type { SystemSettings } from '#lib/wire/overlays';
  import { songsFields } from './songs-form';
  import SongsControls from './SongsControls.svelte';
  import SongsGallery from './SongsGallery.svelte';
  import SongsPreview from './SongsPreview.svelte';

  let { songs, previewOrigin, saveState = $bindable('idle'), flush = $bindable(), children }: {
    songs: SystemSettings | null;
    previewOrigin: string;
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

  beforeNavigate(() => void autosave.flush());
</script>

<div class="studio-grid">
  <div class="studio-main">
    <SongsPreview src={previewSrc} {config} label={t('overlays.songsPreviewFrame')} />
    <SongsGallery value={config.style} onPick={(style) => change({ ...config, style })} />
  </div>
  <div class="studio-side">
    <SongsControls {config} onChange={change} />
    {@render children?.()}
  </div>
</div>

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
  .studio-side { display: flex; flex-direction: column; gap: var(--bb-space-4); }
  @media (min-width: 1024px) {
    .studio-grid {
      flex: 1;
      min-block-size: 0;
      grid-template-columns: minmax(0, 2fr) minmax(20rem, 1fr);
    }
    .studio-main { min-block-size: 0; }
    .studio-main > :global(.songs-scene) { flex: 1; min-block-size: 22rem; }
    .studio-side > :global(.dock):last-of-type { flex: 1; }
  }
</style>
