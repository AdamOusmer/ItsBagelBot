<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { attentive, curious, happy } from '@luzir/bolota/expression';
  import Bolota from '../svelte/Bolota.svelte';
  import Drawing from './Drawing.svelte';
  import type { StreamScene } from './stream';

  let { art }: { art: StreamScene } = $props();
  const expressions = { attentive, curious, happy };
</script>

<div class="scene" aria-hidden="true">
  <Drawing art={art.back} />
  {#each art.cast as actor}
    <div class="character" style:width={actor.size + '%'} style:left={actor.x + '%'} style:top={actor.y + '%'}>
      <Bolota name={actor.name} size={actor.size} palette={actor.tone} staticExpression={expressions[actor.pose]}
        viewBox="0 0 100 100" plate={false} cycle={false} />
    </div>
  {/each}
  {#if art.front}<Drawing art={art.front} />{/if}
</div>

<style>
  .scene { position: relative; aspect-ratio: 1; pointer-events: none; }
  .scene > :global(svg) { position: absolute; inset: 0; width: 100%; overflow: visible; }
  .character { position: absolute; filter: drop-shadow(0 2px 2px color-mix(in srgb, var(--bb-black) 27%, transparent)); }
  .character :global(svg) { width: 100%; height: auto; scale: .9; }
</style>
