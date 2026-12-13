<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { untrack } from 'svelte';
  import type { SongStyle, SongsConfig } from '@bagel/kit/overlays';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import PreviewStage from './PreviewStage.svelte';

  let { src, config, label }: { src: string; config: SongsConfig; label: string } = $props();

  type Area = { x: number; y: number; w: number; h: number };

  const AREAS: Record<SongStyle, { shown: Area; hidden: Area }> = {
    glass: { shown: { x: 24, y: 680, w: 488, h: 376 }, hidden: { x: 24, y: 680, w: 488, h: 376 } },
    deck: { shown: { x: 24, y: 690, w: 512, h: 366 }, hidden: { x: 24, y: 812, w: 512, h: 244 } },
    pulse: { shown: { x: 24, y: 680, w: 772, h: 376 }, hidden: { x: 24, y: 832, w: 772, h: 224 } },
    poster: { shown: { x: 24, y: 548, w: 744, h: 508 }, hidden: { x: 24, y: 548, w: 352, h: 508 } },
    strip: { shown: { x: 24, y: 912, w: 1872, h: 144 }, hidden: { x: 24, y: 912, w: 808, h: 144 } }
  };
  const MAX_SCALE = 1.5;
  const STRIP_MIN_SCALE = 0.75;

  let width = $state(0);
  let height = $state(0);
  let loaded = $state(false);
  let frame = $state<HTMLIFrameElement>();
  const initialSrc = untrack(() => src);

  const area = $derived(AREAS[config.style][config.up_next ? 'shown' : 'hidden']);
  const scale = $derived(Math.max(Math.min(width / area.w, height / area.h, MAX_SCALE), config.style === 'strip' ? STRIP_MIN_SCALE : 0));
  const trackWidth = $derived(Math.max(width, area.w * scale));
  const left = $derived((trackWidth - area.w * scale) / 2 - area.x * scale);
  const top = $derived((height - area.h * scale) / 2 - area.y * scale);
  const ready = $derived(width > 0 && loaded);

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
  <PreviewStage id="songs-preview" {label} bind:width bind:height pan>
    <div class="track" style:inline-size="{trackWidth}px">
      <iframe bind:this={frame} class="frame" class:ready title={label} src={initialSrc} loading="lazy"
        referrerpolicy="no-referrer" sandbox="allow-scripts allow-same-origin" tabindex="-1"
        style:transform="translate({left}px, {top}px) scale({scale})"></iframe>
    </div>
  </PreviewStage>
</Card>

<style>
  :global(.songs-scene) { display: flex; flex-direction: column; }
  .track {
    position: relative;
    block-size: 100%;
    overflow: clip;
  }
  .frame {
    position: absolute;
    inset-block-start: 0;
    inset-inline-start: 0;
    inline-size: 1920px;
    block-size: 1080px;
    border: 0;
    color-scheme: light;
    pointer-events: none;
    transform-origin: 0 0;
    opacity: 0;
  }
  .frame.ready { opacity: 1; }
  @media (prefers-reduced-motion: no-preference) {
    .frame { transition: opacity var(--bb-dur-base) var(--bb-ease-out-expo), transform var(--bb-dur-slow) var(--bb-ease-out-expo); }
  }
</style>
