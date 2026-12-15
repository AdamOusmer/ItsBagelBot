<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Bolota from '@bagel/ui/svelte/Bolota.svelte';
  import { curious } from '@luzir/bolota/expression';

  const strip = 'M17 92C17 119 165 135 167 87';
</script>

<div class="lights" aria-hidden="true">
  <svg class="back" viewBox="0 0 184 156" fill="none" stroke-linecap="round">
    <ellipse cx="91" cy="135" rx="75" ry="6" fill="#101013" />
    <path d="M17 92C17 70 53 72 78 73M167 87C168 67 138 64 117 64" stroke="#427b70" stroke-width="10" />
    <path d="M29 51l-10-6m22-6-5-10" stroke="var(--bb-green-glow)" stroke-width="4" />
    <path d="M143 20q1 12 11 13-10 1-11 13-1-12-11-13 10-1 11-13" fill="var(--bb-tan-light)" />
  </svg>
  <span class="friend"><Bolota name="oven_fresh" size={134} palette="green" staticExpression={curious} plate={false} cycle={false} /></span>
  <svg class="front" viewBox="0 0 184 156" fill="none" stroke-linecap="round">
    <defs>
      <linearGradient id="govee-strip">
        <stop stop-color="var(--bb-green-glow)" />
        <stop offset=".44" stop-color="#9bd9c5" />
        <stop offset=".78" stop-color="var(--bb-tan)" />
        <stop offset="1" stop-color="var(--bb-tan-deep)" />
      </linearGradient>
    </defs>
    <path d={strip} transform="translate(0 3)" stroke="#162c2b" stroke-width="12" />
    <path d={strip} stroke="url(#govee-strip)" stroke-width="11" />
    <path d={strip} pathLength="130" stroke="var(--bb-tan-pale)" stroke-dasharray="3 7" stroke-width="4" />
  </svg>
</div>

<style>
  .lights { position: relative; width: 184px; height: 156px; pointer-events: none; }
  .back, .front { position: absolute; inset: 0; width: 100%; }
  .friend { position: absolute; top: 9px; left: 25px; rotate: -6deg; }
</style>
