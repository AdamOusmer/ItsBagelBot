<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { previewFrame } from '#lib/preview-frame';
  import { studioPreviewUrl, type PreviewConfig } from './links';
  import PetStill from './PetStill.svelte';
  import { petIn } from './pet';

  let { config, previewOrigin, premium = false, name, mode = 'tile' }: {
    config: PreviewConfig;
    previewOrigin: string;
    premium?: boolean;
    name: string;
    mode?: 'tile' | 'landscape' | 'still' | 'live';
  } = $props();

  const url = $derived(studioPreviewUrl(config, previewOrigin, premium));
  const pet = $derived(petIn(config));
</script>

<span class={['stage', mode]} aria-hidden="true">
  {#if mode === 'live'}
    <iframe class="frame" title={name} tabindex="-1" sandbox="allow-scripts allow-same-origin"
      referrerpolicy="no-referrer" src={url}></iframe>
  {:else if pet}
    <PetStill {pet} {previewOrigin} />
  {:else}
    <iframe class="frame" title={name} tabindex="-1" sandbox="allow-scripts allow-same-origin"
      referrerpolicy="no-referrer" use:previewFrame={mode === 'still' ? url + '&catalog=1' : url}></iframe>
  {/if}
</span>

<style>
  .stage {
    position: relative;
    display: block;
    inline-size: 100%;
    aspect-ratio: 16 / 9;
    max-block-size: 21rem;
    overflow: hidden;
    pointer-events: none;
    background:
      radial-gradient(ellipse at 4% 0%, var(--bb-glow-tan), transparent 68%),
      radial-gradient(ellipse at 97% 100%, var(--bb-glow-green), transparent 72%), var(--bb-bg-0);
  }
  .live {
    aspect-ratio: auto;
    max-block-size: none;
    block-size: min(58dvh, 46vw);
    min-block-size: 11rem;
    border-radius: var(--bb-radius-md);
  }
  .frame { position: absolute; inset: 0; inline-size: 100%; block-size: 100%; border: 0; color-scheme: light; }
  .landscape { position: absolute; inset: 0; max-block-size: none; background: transparent; }
  .tile { border-radius: var(--bb-radius-md); }
  .still { border-radius: var(--bb-radius-xs); }
</style>
