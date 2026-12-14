<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { untrack } from 'svelte';
  import type { StudioConfig } from './links';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import PreviewStage from './PreviewStage.svelte';

  let { src, config, label }: { src: string; config: StudioConfig; label: string } = $props();

  let loaded = $state('');
  let frame = $state<HTMLIFrameElement>();
  const initialSrc = untrack(() => src);
  const url = $derived('directions' in config ? src : initialSrc);
  const id = $derived('directions' in config ? 'powered-preview' : 'songs-preview');

  $effect(() => {
    if ('directions' in config || loaded !== url) return;
    const songs = $state.snapshot(config);
    frame?.contentWindow?.postMessage({ type: 'songs-config', songs }, new URL(url).origin);
  });
</script>

<Card as="section" class="studio-scene" aria-labelledby={id}>
  <PreviewStage {id} {label} sourceHeight={config.style === 'stripwide' ? 96 : 1080} pan>
    <iframe bind:this={frame} class="frame" class:ready={loaded === url} onload={() => loaded = url} title={label} src={url} loading="lazy"
      referrerpolicy="no-referrer" sandbox="allow-scripts allow-same-origin" tabindex="-1"></iframe>
  </PreviewStage>
</Card>

<style>
  :global(.studio-scene) { display: flex; flex-direction: column; }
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
