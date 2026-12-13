<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { untrack } from 'svelte';
  import type { SongsConfig } from '@bagel/kit/overlays';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import PreviewStage from './PreviewStage.svelte';

  let { src, config, label }: { src: string; config: SongsConfig; label: string } = $props();

  let loaded = $state(false);
  let frame = $state<HTMLIFrameElement>();
  const initialSrc = untrack(() => src + '&studio=1');

  $effect(() => {
    const el = frame;
    if (!el) return;
    const onLoad = () => (loaded = true);
    el.addEventListener('load', onLoad);
    el.src = initialSrc;
    return () => el.removeEventListener('load', onLoad);
  });

  $effect(() => {
    const songs = $state.snapshot(config);
    if (loaded) frame?.contentWindow?.postMessage({ type: 'songs-config', songs }, new URL(initialSrc).origin);
  });
</script>

<Card as="section" class="songs-scene" aria-labelledby="songs-preview">
  <PreviewStage id="songs-preview" {label} sourceHeight={config.style === 'stripwide' ? 96 : 1080} pan>
    <iframe bind:this={frame} class="frame" class:ready={loaded} title={label} src={initialSrc} loading="lazy"
      referrerpolicy="no-referrer" sandbox="allow-scripts allow-same-origin" tabindex="-1"></iframe>
  </PreviewStage>
</Card>

<style>
  :global(.songs-scene) { display: flex; flex-direction: column; }
  .frame {
    position: absolute;
    inset-block-start: 0;
    inset-inline-start: 0;
    inline-size: 100%;
    block-size: 100%;
    border: 0;
    color-scheme: light;
    pointer-events: none;
    opacity: 0;
  }
  .frame.ready { opacity: 1; }
  @media (prefers-reduced-motion: no-preference) {
    .frame { transition: opacity var(--bb-dur-base) var(--bb-ease-out-expo); }
  }
</style>
