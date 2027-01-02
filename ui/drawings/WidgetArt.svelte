<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { paint, pen } from './style';
  import Bolota from '../svelte/Bolota.svelte';
  import { happy, proud } from '@luzir/bolota/expression';

  let { music, ranked = false, pet = false, logo }: { music: boolean; ranked?: boolean; pet?: boolean; logo?: string } = $props();
  const levels = [4, 9, 16, 7, 24, 13, 33, 20, 12, 39, 29, 52, 27, 38, 19, 60, 46, 72, 26, 55, 30];
</script>

<div class="illustration" aria-hidden="true">
  {#if ranked}
    <img class="capture" src={new URL('./chalice.webp', import.meta.url).href} width="1080" height="600" alt="" />
  {:else if pet}
    <img class="capture cutout" src={new URL('./pets.webp', import.meta.url).href} width="1080" height="600" alt="" />
  {:else}
    {#if music}
      <svg class="trail" viewBox="0 0 520 180" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round">
        {#each levels as level, i}
          <path d={`M${12 + i * 9} 94v${level / 2}v-${level} M${508 - i * 9} 94v${level * .36}v-${level * .72}`} stroke-width={pen.accent} opacity={.06 + i * .012}/>
        {/each}
      </svg>
    {/if}
    <svg class="art" viewBox="0 0 150 110" fill="none" stroke-linecap="round" aria-hidden="true">
    <ellipse cx="74" cy="98" rx="62" ry="5" fill={paint.shadow}/>
    {#if music}
      <circle cx="94" cy="61" r="37" fill={paint.deep} stroke={paint.sage} stroke-width={pen.outline}/>
      {#each [21,25,30,33] as r}
        <circle cx="94" cy="61" {r} stroke={paint.fern}/>
      {/each}
      <path d="M94 61 79 28q14-7 28-1zm0 0 28 23-15 10z" fill={paint.mist} opacity=".13"/>
      <circle cx="94" cy="61" r="14" fill={paint.wheat}/>
      <circle cx="94" cy="61" r="4" fill={paint.charcoal}/>
      <path d="M30 31V13L48 8v18m87 14V23l10 5" stroke={paint.foam} stroke-width={pen.accent}/>
      <g fill={paint.foam}><ellipse cx="25" cy="31" rx="6" ry="4"/><ellipse cx="43" cy="26" rx="6" ry="4"/><ellipse cx="130" cy="40" rx="6" ry="4"/></g>
      <foreignObject x="-2" y="21" width="94" height="94" transform="rotate(-10 45 68)">
        <div><Bolota name="vinyl" palette="green" size={94} staticExpression={happy} plate={false} cycle={false}/></div>
      </foreignObject>
    {:else}
      <path d="M83 94 92 12" stroke={paint.sand} stroke-width={pen.heavy}/>
      <path d="M92 15q18-9 32 1l20 4-13 16 8 17q-13 0-23-6-10-6-28 0z" fill={paint.sun}/>
      {#if logo}<image href={logo} x="98" y="17" width="24" height="24"/>{/if}
      <path d="M19 17q1 10 9 11-8 1-9 11-1-10-9-11 8-1 9-11m103 49q1 8 8 9-7 1-8 9-1-8-8-9 7-1 8-9" fill={paint.sun}/>
      <foreignObject x="3" y="14" width="101" height="101" transform="rotate(6 54 64)">
        <div><Bolota name="pilot" palette="tan" size={101} staticExpression={proud} plate={false} cycle={false}/></div>
      </foreignObject>
    {/if}
  </svg>
  {/if}
</div>

<style>
  .illustration {
    grid-column: 1 / -1;
    position: relative;
    display: grid;
    place-items: center;
    height: clamp(160px, 17cqw, 222px);
  }
  .capture {
    display: block;
    width: auto;
    max-width: 100%;
    max-height: 100%;
    height: auto;
    position: absolute;
    border-radius: var(--bb-radius-md);
    mask-image: linear-gradient(black 82%, transparent);
  }
  .cutout { mask-image: none; }
  .art { width: clamp(144px, 15cqw, 184px); position: relative; }
  .trail { color: var(--bb-green-glow); position: absolute; width: 100%; max-height: 100%; }
  @container (max-width: 50rem) {
    .illustration { width: clamp(76px, 21cqw, 142px); height: auto; flex: none; }
    .capture { position: static; width: 100%; border-radius: var(--bb-radius-sm); }
    .art { width: 100%; }
    .trail { display: none; }
  }
</style>
