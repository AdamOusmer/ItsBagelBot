<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { paint, pen } from './style';
  import Bolota from '../svelte/Bolota.svelte';
  import { attentive, curious, excited, happy, proud, smug, wink } from '@luzir/bolota/expression';
  import type { Expression } from '@luzir/bolota';
  import type { ComponentProps } from 'svelte';

  let { category }: { category: string } = $props();
  const actors: Record<string, { name: string; tone: ComponentProps<typeof Bolota>['palette']; expression: Expression }> = {
    Moderation: { name: 'shield', tone: 'green', expression: attentive },
    Chat: { name: 'echo', tone: 'tan', expression: happy },
    Channel: { name: 'atlas', tone: 'pale', expression: curious },
    Points: { name: 'token', tone: 'tan', expression: smug },
    Play: { name: 'play', tone: 'green', expression: excited },
    Gear: { name: 'melody', tone: 'pale', expression: wink },
    Email: { name: 'letter', tone: 'green', expression: curious },
    Stats: { name: 'loyalty', tone: 'green', expression: proud }
  };
  const actor = $derived(actors[category] ?? actors.Chat);
</script>

<div class="scene" aria-hidden="true">
  <svg viewBox="0 0 148 82" class="drawing" fill="none" stroke-linecap="round" stroke-linejoin="round">
    <ellipse cx="70" cy="72" rx="58" ry="5" fill={paint.shadow} />
    <path d="M6 70h122m7 0h7M15 65l-4-4m8 4-1-8m97 8 4-8m1 8 6-3" stroke={paint.sage} stroke-width={pen.outline} />
    <path d="M23 19q1 6 6 7-5 1-6 7-1-6-6-7 5-1 6-7M127 35q1 4 4 5-3 1-4 5-1-4-4-5 3-1 4-5" fill={paint.sand}/>
    <circle cx="76" cy="9" r="1.6" fill={paint.jade}/>
    <circle cx="11" cy="44" r="1.4" fill={paint.linen}/>
    {#if category === 'Moderation'}
      <g transform="rotate(9 93 44)">
        <path d="M91 13q10 7 24 8v17q0 18-24 29-24-11-24-29V21q14-1 24-8Z" fill={paint.umber} stroke={paint.sand} stroke-width={pen.rim}/>
        <path d="M91 19q9 6 18 7v12q0 13-18 23Z" fill={paint.sand} opacity=".22"/>
        <path d="m81 39 7 7 13-15" stroke={paint.cream} stroke-width={pen.bold}/>
      </g>
    {:else if category === 'Chat'}
      <g transform="rotate(6 94 34)">
        <path d="M80 9h26q13 0 13 13v10q0 12-13 12H91l-13 10V44q-12-1-12-13v-9Q66 9 80 9Z" fill={paint.sea}/>
        <path d="M80 27h.1m11.9 0h.1m11.9 0h.1" stroke={paint.deep} stroke-width={pen.band}/>
      </g>
    {:else if category === 'Email'}
      <g transform="rotate(8 95 38)">
        <rect x="65" y="15" width="56" height="40" rx="5" fill={paint.sand}/>
        <path d="m68 18 22 19q3 3 6 0l22-19" stroke={paint.bronze} stroke-width={pen.outline}/>
        <circle cx="93" cy="37" r="7" fill={paint.leaf}/>
        <path d="m93 33 3 4-3 4-3-4Z" fill={paint.cream}/>
      </g>
    {:else if category === 'Channel'}
      <g stroke={paint.sea} stroke-width={pen.accent}>
        <path d="M92 29 78 69m14-40 14 40m-23-10h18M79 17q-9 12 0 24m26-24q9 12 0 24M71 10q-15 18 0 38m42-38q15 18 0 38"/>
        <circle cx="92" cy="29" r="6" fill={paint.linen} stroke="none"/>
      </g>
    {:else if category === 'Points'}
      <path d="M74 48h33m-33 8h33m-33 8h33" stroke={paint.ochre} stroke-width={pen.stripe}/>
      <circle cx="96" cy="30" r="20" fill={paint.sand} stroke={paint.cream} stroke-width={pen.outline}/>
      <path d="m96 17 8 13-8 13-8-13Z" fill={paint.wood}/>
    {:else if category === 'Play'}
      <g transform="rotate(10 93 42)">
        <path d="M81 22q-9-2-12 9L63 53q-1 12 10 8l11-10h16l11 10q11 4 10-8l-6-22q-3-11-12-9Z" fill={paint.linen}/>
        <path d="M76 37h12m-6-6v12m20-4h.1m6-6h.1" stroke={paint.umber} stroke-width={pen.heavy}/>
      </g>
    {:else if category === 'Gear'}
      <path d="M80 54V22l30-8v30M81 30l29-8" stroke={paint.sea} stroke-width={pen.heavy}/>
      <g fill={paint.sea}><ellipse cx="73" cy="55" rx="9" ry="7"/><ellipse cx="103" cy="46" rx="9" ry="7"/></g>
    {:else}
      <path d="M73 65V47m18 18V35m18 30V20" stroke={paint.sand} stroke-width={pen.bar}/>
      <path d="m65 33 22-17 8 6 17-16m-10 0h10v10" stroke={paint.sea} stroke-width={pen.accent}/>
    {/if}
  </svg>
  <div class="actor">
    <Bolota name={actor.name} size={72} palette={actor.tone} staticExpression={actor.expression} plate={false} cycle={false}/>
  </div>
</div>

<style>
  .scene { position:relative; width:148px; height:82px; pointer-events:none; }
  .drawing { width:100%; height:100%; }
  .actor { position:absolute; left:12px; bottom:0; transform:rotate(-9deg); }
</style>
