<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { Snippet } from 'svelte';

  let { states }: { states: { on: boolean; content: Snippet }[] } = $props();
</script>

<div class="line" aria-live="polite">
  {#each states as state, i (i)}
    <span class="fade" class:on={state.on}>{@render state.content()}</span>
  {/each}
</div>

<style>
  .line { display: grid; min-height: 24px; }
  .fade { grid-area: 1 / 1; display: flex; align-items: center; justify-content: center; gap: 8px; opacity: 0; visibility: hidden; transition: opacity var(--bb-dur-fast) ease, visibility var(--bb-dur-fast); }
  .fade.on { opacity: 1; visibility: visible; }
  @media (prefers-reduced-motion: reduce) {
    .fade { transition: none; }
  }
</style>
