<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { untrack } from 'svelte';
  import type { SongStyle } from '@bagel/kit/overlays';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';

  let { src, style, upNext, label }: { src: string; style: SongStyle; upNext: boolean; label: string } = $props();

  type Area = { x: number; y: number; w: number; h: number };

  const AREAS: Record<SongStyle, { shown: Area; hidden: Area }> = {
    glass: { shown: { x: 24, y: 680, w: 488, h: 376 }, hidden: { x: 24, y: 680, w: 488, h: 376 } },
    deck: { shown: { x: 24, y: 690, w: 512, h: 366 }, hidden: { x: 24, y: 812, w: 512, h: 244 } },
    strip: { shown: { x: 24, y: 912, w: 1872, h: 144 }, hidden: { x: 24, y: 912, w: 808, h: 144 } }
  };
  const MAX_SCALE = 1.5;
  const STRIP_MIN_SCALE = 0.75;

  let width = $state(0);
  let height = $state(0);
  let loaded = $state(false);
  let frame = $state<HTMLIFrameElement>();
  const initialSrc = untrack(() => src);

  const area = $derived(AREAS[style][upNext ? 'shown' : 'hidden']);
  const scale = $derived(Math.max(Math.min(width / area.w, height / area.h, MAX_SCALE), style === 'strip' ? STRIP_MIN_SCALE : 0));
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
    const songs = { style, up_next: upNext };
    if (loaded) frame?.contentWindow?.postMessage({ type: 'songs-config', songs }, new URL(initialSrc).origin);
  });
</script>

<Card as="section" class="songs-scene" aria-labelledby="songs-preview">
  <div class="scene-frame">
    <Heading level={6} as="h2" id="songs-preview">
      <bb-fit><span data-fit="">{label}</span></bb-fit>
    </Heading>
    <div class="stage bb-scroll" bind:clientWidth={width} bind:clientHeight={height}>
      <div class="track" style:inline-size="{trackWidth}px">
        <iframe bind:this={frame} class="frame" class:ready title={label} src={initialSrc} loading="lazy"
          referrerpolicy="no-referrer" sandbox="allow-scripts allow-same-origin" tabindex="-1"
          style:transform="translate({left}px, {top}px) scale({scale})"></iframe>
      </div>
    </div>
  </div>
</Card>

<style>
  :global(.songs-scene) { display: flex; flex-direction: column; }
  .scene-frame {
    display: grid;
    flex: 1;
    grid-template-rows: 1.5rem minmax(18rem, 1fr);
    gap: var(--bb-space-3);
    min-block-size: 0;
  }
  .stage {
    position: relative;
    min-block-size: 0;
    overflow-x: auto;
    overflow-y: hidden;
    border-radius: var(--bb-radius-sm);
    background: var(--bb-inset-bg);
  }
  .track {
    position: relative;
    block-size: 100%;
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
