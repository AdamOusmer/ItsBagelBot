<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { Snippet } from 'svelte';
  import Panorama from '@bagel/ui/drawings/Panorama.svelte';
  import type { Landscape } from '@bagel/ui/drawings/panoramas.ts';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';

  let { scene, description, children }: { scene: Landscape; description: string; children: Snippet } = $props();
</script>

<div class="heading">
  <Panorama {scene} />
  <div class="copy">
    <PageHead compact {description} style="margin-bottom: 0">{@render children()}</PageHead>
  </div>
</div>

<style>
  .heading {
    position: relative;
    isolation: isolate;
    display: grid;
    align-items: center;
    min-block-size: clamp(10rem, 15cqw, 12rem);
    margin-block-end: var(--bb-space-4);
  }
  .copy { inline-size: min(61%, 36rem); overflow-wrap: anywhere; }
  @container (max-width: 36rem) {
    .heading { padding-block: var(--bb-space-3); min-block-size: 11rem; }
    .copy { inline-size: 66%; }
  }
</style>
