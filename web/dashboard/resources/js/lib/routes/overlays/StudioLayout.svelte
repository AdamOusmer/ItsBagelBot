<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import type { Snippet } from 'svelte';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';

  let { preview, children, scrollExpanded = false }: { preview: Snippet; children: Snippet; scrollExpanded?: boolean } = $props();
</script>

<div class="studio-grid" class:scrollExpanded>
  <div class="studio-main">{@render preview()}</div>
  <Scroller class="studio-side" data-lenis-prevent>{@render children()}</Scroller>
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
    .studio-main > :global(.studio-scene) { flex: 1; min-block-size: 0; --scene-min: 0; }
    .studio-grid > :global(.studio-side) { min-block-size: 0; overscroll-behavior: contain; }
    .studio-grid:not(.scrollExpanded) > :global(.studio-side:has([aria-expanded="true"])) { overflow-y: hidden; }
    .studio-main { align-self: start; block-size: min(100%, 48rem); }
  }
</style>
