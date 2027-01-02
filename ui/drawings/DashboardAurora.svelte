<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import StudioScene from '../svelte/StudioScene.svelte';

  const stars = Array.from({ length: 118 }, (_, i) => ({
    x: (i * 277 + 59) % 1200, y: (i * i * 17 + i * 3 + 29) % 515, r: .55 + (i % 4) * .3
  }));
  let { full = false, still = false }: { full?: boolean; still?: boolean } = $props();
</script>

<div class="sky" class:full aria-hidden="true">
  <div class="lights"><StudioScene auroraOnly {still} /></div>
  <svg class="stars" viewBox="0 0 1200 515" preserveAspectRatio="xMidYMin slice">
    {#each stars as star}
      <circle cx={star.x} cy={star.y} r={star.r} />
    {/each}
  </svg>
</div>

<style>
  .sky {
    position: absolute;
    pointer-events: none;
    overflow: hidden;
    z-index: -1;
    inset: 0;
    mask-image: linear-gradient(black 16%, transparent 96%);
  }
  .sky:not(.full) {
    inset: calc(-1 * var(--bb-topbar-height) - var(--gutter, 28px) - 16px) auto auto 50%;
    width: 100cqw;
    transform: translateX(-50%);
    height: clamp(360px, 56svh, 640px);
  }
  .lights { position: absolute; inset: -10% 17% 0 29%; isolation: isolate; opacity: .76; }
  .full .lights { inset: -8% 21% 18%; }
  .stars { position: absolute; inset: 0; width: 100%; height: 100%; fill: var(--bb-tan-light); opacity: .4; }
</style>
