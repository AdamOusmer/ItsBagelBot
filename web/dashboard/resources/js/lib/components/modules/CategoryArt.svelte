<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Bolota from '@bagel/ui/svelte/Bolota.svelte';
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
    <ellipse cx="70" cy="72" rx="58" ry="5" fill="#101013" />
    <path d="M6 70h122m7 0h7M15 65l-4-4m8 4-1-8m97 8 4-8m1 8 6-3" stroke="#559483" stroke-width="2" />
    <path d="M23 19q1 6 6 7-5 1-6 7-1-6-6-7 5-1 6-7M127 35q1 4 4 5-3 1-4 5-1-4-4-5 3-1 4-5" fill="#d8bf91"/>
    <circle cx="76" cy="9" r="1.6" fill="#62a593"/>
    <circle cx="11" cy="44" r="1.4" fill="#eadbbd"/>
    {#if category === 'Moderation'}
      <g transform="rotate(9 93 44)">
        <path d="M91 13q10 7 24 8v17q0 18-24 29-24-11-24-29V21q14-1 24-8Z" fill="#38352f" stroke="#d8bf91" stroke-width="2.5"/>
        <path d="M91 19q9 6 18 7v12q0 13-18 23Z" fill="#d8bf91" opacity=".22"/>
        <path d="m81 39 7 7 13-15" stroke="#f6efe1" stroke-width="3.5"/>
      </g>
    {:else if category === 'Chat'}
      <g transform="rotate(6 94 34)">
        <path d="M80 9h26q13 0 13 13v10q0 12-13 12H91l-13 10V44q-12-1-12-13v-9Q66 9 80 9Z" fill="#77b7a5"/>
        <path d="M80 27h.1m11.9 0h.1m11.9 0h.1" stroke="#1f3430" stroke-width="5"/>
      </g>
    {:else if category === 'Email'}
      <g transform="rotate(8 95 38)">
        <rect x="65" y="15" width="56" height="40" rx="5" fill="#d8bf91"/>
        <path d="m68 18 22 19q3 3 6 0l22-19" stroke="#8f7a58" stroke-width="2"/>
        <circle cx="93" cy="37" r="7" fill="#38675b"/>
        <path d="m93 33 3 4-3 4-3-4Z" fill="#f6efe1"/>
      </g>
    {:else if category === 'Channel'}
      <g stroke="#80bbaa" stroke-width="3">
        <path d="M92 29 78 69m14-40 14 40m-23-10h18M79 17q-9 12 0 24m26-24q9 12 0 24M71 10q-15 18 0 38m42-38q15 18 0 38"/>
        <circle cx="92" cy="29" r="6" fill="#eadbbd" stroke="none"/>
      </g>
    {:else if category === 'Points'}
      <path d="M74 48h33m-33 8h33m-33 8h33" stroke="#b18e53" stroke-width="7"/>
      <circle cx="96" cy="30" r="20" fill="#d8bf91" stroke="#f6efe1" stroke-width="2"/>
      <path d="m96 17 8 13-8 13-8-13Z" fill="#84683d"/>
    {:else if category === 'Play'}
      <g transform="rotate(10 93 42)">
        <path d="M81 22q-9-2-12 9L63 53q-1 12 10 8l11-10h16l11 10q11 4 10-8l-6-22q-3-11-12-9Z" fill="#eadbbd"/>
        <path d="M76 37h12m-6-6v12m20-4h.1m6-6h.1" stroke="#302e2a" stroke-width="4"/>
      </g>
    {:else if category === 'Gear'}
      <path d="M80 54V22l30-8v30M81 30l29-8" stroke="#71b9a5" stroke-width="4"/>
      <g fill="#71b9a5"><ellipse cx="73" cy="55" rx="9" ry="7"/><ellipse cx="103" cy="46" rx="9" ry="7"/></g>
    {:else}
      <path d="M73 65V47m18 18V35m18 30V20" stroke="#d8bf91" stroke-width="11"/>
      <path d="m65 33 22-17 8 6 17-16m-10 0h10v10" stroke="#83bead" stroke-width="3"/>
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
