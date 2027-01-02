<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { paint, pen } from './style';
  import Bolota from '../svelte/Bolota.svelte';
  import { happy } from '@luzir/bolota/expression';
</script>

<div class="record" aria-hidden="true">
  <svg viewBox="0 0 184 156" fill="none" stroke-linecap="round" stroke-linejoin="round">
    <ellipse cx="88" cy="144" rx="79" ry="7" fill={paint.shadow}/>
    <g transform="rotate(-7 90 80)">
      <rect x="18" y="27" width="140" height="112" rx="14" fill={paint.wood}/>
      <rect x="18" y="21" width="140" height="112" rx="14" fill={paint.sand}/>
      <rect x="20" y="23" width="136" height="108" rx="12" stroke={paint.linen}/>
      <circle cx="77" cy="78" r="49" fill={paint.bark}/>
      <circle cx="77" cy="76" r="48" fill={paint.charcoal}/>
      {#each [27,30,33,37,40,43,45] as r}
        <circle cx="77" cy="76" {r} stroke={paint.graphite} stroke-width={pen.hairline}/>
      {/each}
      <path d="M77 76 36 54Q45 35 66 31ZM77 76l40 25q-11 16-30 21Z" fill={paint.white} opacity=".095"/>
      <circle cx="77" cy="76" r="24" fill={paint.leaf}/>
      <circle cx="77" cy="76" r="21" stroke={paint.jade}/>
      <circle cx="137" cy="44" r="12" fill={paint.bronze}/>
      <circle cx="137" cy="44" r="9" fill={paint.graphite}/>
      <path d="m137 44-1 44-20 18" stroke={paint.bark} stroke-width={pen.ring}/>
      <path d="m137 43-2 42-20 18" stroke={paint.cream} stroke-width={pen.heavy}/>
      <path d="m118 100-9 8" stroke={paint.jade} stroke-width={pen.cable}/>
      <circle cx="139" cy="116" r="6" fill={paint.graphite}/>
      <circle cx="139" cy="115" r="4" fill={paint.jade}/>
    </g>
    <path d="M14 11q0 7 7 8-7 1-7 8-1-7-8-8 7-1 8-8M171 101q0 6 6 7-6 1-6 7-1-6-7-7 6-1 7-7" fill={paint.linen}/>
    <path d="M164 28V9l14-4v17" stroke={paint.sea} stroke-width={pen.accent}/>
    <g fill={paint.sea}><ellipse cx="160" cy="28" rx="5.5" ry="4"/><ellipse cx="174" cy="22" rx="5.5" ry="4"/></g>
  </svg>
  <span class="label"><Bolota name="vinyl" size={52} palette="pale" staticExpression={happy} plate={false} cycle={false} /></span>
</div>

<style>
  .record { position: relative; width: 184px; height: 156px; pointer-events: none; }
  .label { position: absolute; left: 51px; top: 52px; transform: rotate(-7deg); }
</style>
