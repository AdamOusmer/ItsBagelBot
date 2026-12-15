<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { Snippet } from 'svelte';

  let { children, active = false }: { children: Snippet; active?: boolean } = $props();
</script>

<svg class="drawing" class:active viewBox="0 0 184 156" preserveAspectRatio="xMidYMax meet" aria-hidden="true">
  <foreignObject width="184" height="156">
    <div>{@render children()}</div>
  </foreignObject>
</svg>

<style>
  .drawing { display: block; width: 100%; height: 100%; transform-origin: 50% 100%; }
  @media (prefers-reduced-motion: no-preference) {
    .drawing { transition: transform var(--bb-dur-base) var(--bb-ease-out-expo); }
    .active { transform: translateY(-4px) rotate(-3deg); }
  }
</style>
