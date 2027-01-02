<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { onMount } from 'svelte';
  import { prefersReducedMotion } from '@bagel/ui/lib/motion-query';

  let {
    label,
    oncomplete
  }: {
    label: string;
    oncomplete: () => void;
  } = $props();

  type Phase = 'drawing' | 'done' | 'leaving';
  const DRAW_MS = 880;
  let phase = $state<Phase>('drawing');

  onMount(() => {
    if (prefersReducedMotion()) {
      phase = 'done';
      const finish = setTimeout(oncomplete, 900);
      return () => clearTimeout(finish);
    }
    const drawn = setTimeout(() => (phase = 'done'), DRAW_MS);
    const leave = setTimeout(() => (phase = 'leaving'), 2000);
    const finish = setTimeout(oncomplete, 2520);
    return () => {
      clearTimeout(drawn);
      clearTimeout(leave);
      clearTimeout(finish);
    };
  });
</script>

<div class="completion" class:done={phase === 'done'} class:leaving={phase === 'leaving'}>
  <div class="moment" role="status" aria-live="polite" aria-atomic="true">
    <div class="stage" aria-hidden="true">
      <span class="ripple"></span>
      <svg class="ring" viewBox="0 0 100 100" fill="none">
        <circle class="track" cx="50" cy="50" r="48" />
        <circle class="progress" cx="50" cy="50" r="48" pathLength="100" />
        <path class="check" d="m36 51 10 10 19-22" pathLength="100" />
      </svg>
    </div>
    <span class="label">{phase === 'drawing' ? '' : label}</span>
  </div>
</div>

<style>
  .completion {
    --stage: min(156px, 36vw, 30svh);
    position: fixed;
    inset: 0;
    z-index: var(--bb-z-overlay);
    display: grid;
    place-items: center;
    overflow: hidden;
    isolation: isolate;
    transition: opacity var(--bb-dur-slow) var(--bb-ease-out-expo);
  }

  .completion.leaving { opacity: 0; }

  .moment {
    position: relative;
    display: grid;
    place-items: center;
    width: var(--stage);
    height: var(--stage);
  }

  .stage {
    position: absolute;
    inset: 0;
    transition: transform var(--bb-dur-slow) var(--bb-ease-out-expo);
  }

  .leaving .stage { transform: scale(1.12); }

  .ripple {
    position: absolute;
    inset: 0;
    border-radius: var(--bb-radius-pill);
    box-shadow: 0 0 0 1px var(--bb-green-glow);
    opacity: 0;
  }
  .done .ripple { animation: ripple calc(var(--bb-dur-slow) * 2) var(--bb-ease-out-expo) both; }

  .ring {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
  }

  .track,
  .progress { transform: rotate(-90deg); transform-origin: 50px 50px; }

  .track,
  .progress,
  .check {
    stroke-linecap: round;
    stroke-linejoin: round;
  }

  .track { stroke: var(--bb-border-strong); stroke-width: .3; }

  .progress {
    stroke: var(--bb-green-glow);
    stroke-width: .9;
    stroke-dasharray: 100;
    stroke-dashoffset: 100;
    animation: draw-circle calc(var(--bb-dur-slow) * 1.5) var(--bb-ease-out-expo) forwards;
  }

  .check {
    stroke: var(--bb-white);
    stroke-width: 1.8;
    stroke-dasharray: 100;
    stroke-dashoffset: 100;
    opacity: 0;
  }

  .done .check,
  .leaving .check {
    opacity: 1;
    animation: draw-circle var(--bb-dur-slow) var(--bb-ease-out-expo) forwards;
  }

  .label {
    position: absolute;
    top: calc(100% + var(--bb-space-4));
    left: 50%;
    width: max-content;
    max-width: min(80vw, 320px);
    text-align: center;
    overflow-wrap: anywhere;
    font: 600 clamp(18px, 3vw, 25px)/1.15 var(--bb-font-display);
    color: var(--bb-white);
    opacity: 0;
    letter-spacing: .12em;
    filter: blur(4px);
    transform: translate(-50%, 25px);
    transition:
      opacity var(--bb-dur-base) ease,
      letter-spacing var(--bb-dur-slow) var(--bb-ease-out-expo),
      transform var(--bb-dur-slow) var(--bb-ease-out-expo),
      filter var(--bb-dur-base) ease;
  }
  .done .label,
  .leaving .label { opacity: 1; letter-spacing: 0; filter: none; transform: translate(-50%, 0); }

  @keyframes draw-circle { to { stroke-dashoffset: 0; } }
  @keyframes ripple {
    0% { opacity: .7; transform: scale(1); }
    100% { opacity: 0; transform: scale(1.6); }
  }

  @media (prefers-reduced-motion: reduce) {
    .completion,
    .stage,
    .label { transition: none; }
    .progress,
    .done .check,
    .leaving .check,
    .done .ripple { animation: none; }
    .ripple { display: none; }
    .progress,
    .check { stroke-dashoffset: 0; }
    .done .label { opacity: 1; letter-spacing: 0; filter: none; transform: translate(-50%, 0); }
  }
</style>
