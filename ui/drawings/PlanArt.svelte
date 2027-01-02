<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { paint, pen } from './style';
  import { planScene } from './plans';
  import Drawing from './Drawing.svelte';
  import Bolota from '../svelte/Bolota.svelte';
  import { attentive, happy, proud } from '@luzir/bolota/expression';

  let { scene }: { scene: 'free' | 'premium' | 'feature' | 'vip' | 'gift' } = $props();
</script>

{#snippet star(x: number, y: number, scale = 1, color = paint.linen)}
  <path transform="translate({x} {y}) scale({scale})" fill={color} d="M0-11Q1-1 9 0 1 1 0 11-1 1-9 0-1-1 0-11Z"/>
{/snippet}

{#snippet hill()}
  <ellipse cx="145" cy="132" rx="111" ry="8" fill={paint.shadow}/>
  <path d="M20 129h15m8 0h178m9 0h25M54 122l-5-7m11 7 1-11m161 9 5-9m2 11 7-4" stroke={paint.sage} stroke-width={pen.rim}/>
  <path d="M36 126q-17-11-19-26 18 3 19 26m4-1q-6-28 4-36 10 19-4 36m201-1q2-20 20-23-4 15-20 23" fill={paint.leaf}/>
{/snippet}

{#if scene === 'free' || scene === 'premium'}
  <Drawing art={planScene[scene]} style="display:block;width:100%;height:auto;max-height:var(--art-limit, none);pointer-events:none" />
{:else}
<svg class="drawing" aria-hidden="true" viewBox="0 0 280 148" fill="none" stroke-linecap="round" stroke-linejoin="round">
  {#if scene === 'feature'}
    <ellipse cx="142" cy="127" rx="128" ry="11" fill={paint.black} opacity=".24"/>
    <circle cx="211" cy="49" r="45" fill={paint.sand} opacity=".13"/>
    <path d="M15 127c-8-2-12-8-11-15 8 2 12 8 11 15z" fill={paint.jade}/>
    <path d="M15 127c-1-8 3-14 10-17 2 8-2 14-10 17z" fill={paint.leaf}/>
    <path d="M108 111C136 105 148 80 184 50l9 18c-30 20-50 43-85 43z" fill={paint.ochre}/>
    <path d="M112 108c28-5 42-27 73-52l5 10c-27 19-47 40-78 42z" fill={paint.honey}/>
    <path d="M126 102c22-9 36-25 60-43l2 4c-23 17-39 32-62 39z" fill={paint.glow}/>
    <rect x="164" y="86" width="35" height="25" rx="10" fill={paint.slate}/>
    <rect x="205" y="88" width="35" height="24" rx="10" fill={paint.slate}/>
    <foreignObject x="20" y="29" width="108" height="108">
      <div><Bolota name="moon" palette="tan" size={108} staticExpression={proud} plate={false} cycle={false} /></div>
    </foreignObject>
    <path d="M229 115l-4 14 14-7z" fill={paint.steel}/>
    <rect x="224" y="98" width="38" height="25" rx="10" fill={paint.steel}/>
    <circle cx="234" cy="110.5" r="2.6" fill={paint.cloud}/>
    <circle cx="243" cy="110.5" r="2.6" fill={paint.cloud}/>
    <circle cx="252" cy="110.5" r="2.6" fill={paint.cloud}/>
    <path d="M190 115l-4 14 14-7z" fill={paint.storm}/>
    <rect x="185" y="99" width="38" height="24" rx="10" fill={paint.storm}/>
    <circle cx="195" cy="111" r="2.6" fill={paint.ice}/>
    <circle cx="204" cy="111" r="2.6" fill={paint.ice}/>
    <circle cx="213" cy="111" r="2.6" fill={paint.ice}/>
    <path d="M151 115l-4 14 14-7z" fill={paint.silver}/>
    <rect x="146" y="97" width="38" height="26" rx="10" fill={paint.silver}/>
    <path d="M155 101h13" fill="none" stroke={paint.cloud} stroke-width={pen.outline} stroke-linecap="round"/>
    <circle cx="156" cy="111" r="2.8" fill={paint.snow}/>
    <circle cx="165" cy="111" r="2.8" fill={paint.snow}/>
    <circle cx="174" cy="111" r="2.8" fill={paint.snow}/>
    <path d="M148 45l18-5M138 60l15-5" fill="none" stroke={paint.sun} stroke-width={pen.heavy} stroke-linecap="round"/>
    <g transform="rotate(-12 212 44)">
    <rect x="183" y="27" width="66" height="44" rx="15" fill={paint.bronze}/>
    <path d="M185 54l-10 22 26-11z" fill={paint.honey}/>
    <rect x="179" y="22" width="66" height="44" rx="15" fill={paint.honey}/>
    <path d="M194 25h31" fill="none" stroke={paint.glow} stroke-width={pen.rim} stroke-linecap="round"/>
    <rect x="186" y="29" width="52" height="30" rx="10" fill={paint.sun}/>
    <path d="M215 26l-17 21h11l-4 16 20-23h-12z" fill={paint.bronze}/>
    </g>
    <path d="M261 78l8 12-17-5z" fill={paint.jade}/>
    <rect x="239" y="64" width="33" height="23" rx="10" fill={paint.jade}/>
    <rect x="237" y="61" width="33" height="23" rx="10" fill={paint.foam}/>
    <path d="M246 72.5l5 5 10-10" fill="none" stroke={paint.leaf} stroke-width={pen.heavy} stroke-linecap="round" stroke-linejoin="round"/>
    <path d="M269 128c-6-2-8-6-7-12 6 2 8 6 7 12z" fill={paint.leaf}/>
    <path d="M269 128c0-6 3-11 9-12 0 6-3 11-9 12z" fill={paint.jade}/>
    <path d="M264 21l2 7 7 2-7 2-2 7-2-7-7-2 7-2z" fill={paint.glow}/>
    <path d="M136 22l1.5 4.5 4.5 1.5-4.5 1.5-1.5 4.5-1.5-4.5-4.5-1.5 4.5-1.5z" fill={paint.honey}/>
  {:else if scene === 'vip'}
    <ellipse cx="142" cy="127" rx="128" ry="11" fill={paint.black} opacity=".24"/>
    <circle cx="193" cy="70" r="58" fill={paint.silver} opacity=".14"/>
    <path d="M15 127c-8-2-12-8-11-15 8 2 12 8 11 15z" fill={paint.silver}/>
    <path d="M15 127c-1-8 3-14 10-17 2 8-2 14-10 17z" fill={paint.steel}/>
    <path d="M96 130c24-7 46-9 68-9h54c1 6-7 10-22 11-38 3-72 3-100-2z" fill={paint.slate}/>
    <path d="M160 123V62c0-24 16-39 38-39s38 15 38 39v61z" fill={paint.steel}/>
    <path d="M154 123V62c0-24 16-40 38-40s38 16 38 40v61z" fill={paint.silver}/>
    <path d="M158 116V63c0-18 10-31 25-35" fill="none" stroke={paint.ice} stroke-width={pen.rim} stroke-linecap="round"/>
    <path d="M163 123V63c0-19 12-32 29-32s29 13 29 32v60z" fill={paint.sun}/>
    <path d="M171 123V67c0-14 8-25 21-27h6v83z" fill={paint.glow}/>
    <path d="M163 123h35l-13 8c-23 2-45 1-63-1z" fill={paint.sun} opacity=".42"/>
    <path d="M221 123V63c0-16-9-28-23-31v96z" fill={paint.ice}/>
    <path d="M216 117V66c0-10-5-19-12-23v78z" fill={paint.snow}/>
    <path d="M216 88v29l-12 4V90z" fill={paint.cloud}/>
    <circle cx="203" cy="84" r="3.5" fill={paint.slate}/>
    <path d="M174 31c-8 0-12-4-12-11 8 0 12 4 12 11zM174 20c-6-3-8-8-5-14 6 3 8 8 5 14z" fill={paint.ice}/>
    <path d="M210 31c8 0 12-4 12-11-8 0-12 4-12 11zM210 20c6-3 8-8 5-14-6 3-8 8-5 14z" fill={paint.cloud}/>
    <circle cx="193.5" cy="23.5" r="15" fill={paint.slate}/>
    <circle cx="192" cy="21.5" r="15" fill={paint.snow}/>
    <circle cx="192" cy="21.5" r="11.5" fill={paint.silver}/>
    <path d="M192 12.5l2.3 5.9 6.3.4-4.9 4 1.6 6.1-5.3-3.4-5.3 3.4 1.6-6.1-4.9-4 6.3-.4z" fill={paint.glow}/>
    <foreignObject x="20" y="29" width="108" height="108">
      <div><Bolota name="moonbeam" palette={ { head: paint.snow, eye: paint.ink } } size={108} staticExpression={attentive} plate={false} cycle={false} /></div>
    </foreignObject>
    <ellipse cx="251" cy="124" rx="13" ry="4.5" fill={paint.steel}/>
    <ellipse cx="251" cy="122" rx="11" ry="3.5" fill={paint.ice}/>
    <rect x="248" y="78" width="6" height="44" rx="2" fill={paint.silver}/>
    <rect x="248" y="78" width="3" height="44" rx="1.5" fill={paint.snow}/>
    <path d="M249 86c-3 20-10 34-27 37" fill="none" stroke={paint.charcoal} stroke-width={pen.stem} stroke-linecap="round"/>
    <path d="M249 86c-3 20-10 34-27 37" fill="none" stroke={paint.jade} stroke-width={pen.band} stroke-linecap="round"/>
    <circle cx="219" cy="124" r="4" fill="none" stroke={paint.snow} stroke-width={pen.rim}/>
    <rect x="245" y="82" width="12" height="5" rx="2" fill={paint.ice}/>
    <circle cx="251" cy="74" r="7" fill={paint.ice}/>
    <circle cx="249" cy="72" r="2.5" fill={paint.white}/>
    <g transform="rotate(9 135 104)">
    <g transform="translate(2.5 1.5)">
    <circle cx="135" cy="82" r="9.5" fill="none" stroke={paint.steel} stroke-width={pen.ring}/>
    <path d="M132 92h6v17h9v5h-4v3h4v5h-9v3h-6z" fill={paint.steel}/>
    </g>
    <circle cx="135" cy="82" r="9.5" fill="none" stroke={paint.snow} stroke-width={pen.ring}/>
    <path d="M132 92h6v17h9v5h-4v3h4v5h-9v3h-6z" fill={paint.snow}/>
    <rect x="129" y="92" width="12" height="5" rx="2" fill={paint.cloud}/>
    <path d="M127 79c1-3 3-5 6-6" fill="none" stroke={paint.white} stroke-width={pen.outline} stroke-linecap="round"/>
    </g>
    <path d="M269 128c-6-2-8-6-7-12 6 2 8 6 7 12z" fill={paint.leaf}/>
    <path d="M269 128c0-6 3-11 9-12 0 6-3 11-9 12z" fill={paint.jade}/>
    <path d="M257 33l2 7 7 2-7 2-2 7-2-7-7-2 7-2z" fill={paint.glow}/>
    <path d="M135 28l1.5 4.5 4.5 1.5-4.5 1.5-1.5 4.5-1.5-4.5-4.5-1.5 4.5-1.5z" fill={paint.snow}/>
  {:else}
    {@render hill()}
    <g transform="rotate(-12 81 69)">
      <rect x="43" y="40" width="76" height="48" rx="6" fill={paint.sand}/>
      <path d="m47 44 34 26 34-26" stroke={paint.wood} stroke-width={pen.outline}/>
      <circle cx="81" cy="68" r="9" fill={paint.leaf}/>
      {@render star(81,68,.52)}
    </g>
    <foreignObject x="76" y="14" width="130" height="130" transform="rotate(-8 141 79)">
      <div><Bolota name="bow" palette="pale" size={130} staticExpression={happy} plate={false} cycle={false} /></div>
    </foreignObject>
    <g transform="translate(30 0)">
      <rect x="139" y="83" width="76" height="45" rx="6" fill={paint.sage}/>
      <path d="M139 89h76v8l-76 6Z" fill={paint.leaf}/>
      <rect x="134" y="73" width="86" height="17" rx="5" fill={paint.sea}/>
      <path d="M171 90h13v38h-13Z" fill={paint.sand}/>
      <path d="M169 73h17v17h-17Z" fill={paint.sun}/>
      <path d="M177 71q-28-4-24-18c4-15 22 6 24 18m2 0q4-30 20-23c11 8-6 23-20 23" stroke={paint.wheat} stroke-width={pen.band}/>
    </g>
    {@render star(79,16,.7)}
    {@render star(248,39,.95)}
    <path d="m29 76 5 8m62-61 12 5m151 42-4 8m-49-47 6-8" stroke={paint.sea} stroke-width={pen.heavy}/>
  {/if}
</svg>
{/if}

<style>
  .drawing { display: block; width: 100%; height: auto; max-height: var(--art-limit, none); pointer-events: none; }
</style>
