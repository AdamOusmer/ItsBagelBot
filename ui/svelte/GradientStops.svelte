<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { keyValue, pointerValue } from '../lib/slider';
  import '../styles/elements/gradient-stops.css';

  type Stop = { position: number; color: string };
  let { stops, selected, label, addLabel, onSelect, onMove, onAdd }: {
    stops: Stop[];
    selected: number;
    label: string;
    addLabel: string;
    onSelect: (index: number) => void;
    onMove: (index: number, position: number) => void;
    onAdd: (position?: number) => void;
  } = $props();

  let rail: HTMLDivElement;
  const colors = $derived(stops.length < 2 ? 'transparent, transparent' : stops.map(stop => stop.color + ' ' + stop.position + '%').join(', '));
  function range(i: number) {
    return { min: (stops[i - 1]?.position ?? -1) + 1, max: (stops[i + 1]?.position ?? 101) - 1, step: 1 };
  }
  function keydown(event: KeyboardEvent, i: number) {
    const next = keyValue(event.key, stops[i]!.position, range(i));
    if (next == null) return;
    event.preventDefault();
    onMove(i, next);
  }
  function grab(event: PointerEvent & { currentTarget: HTMLElement }, i: number) {
    if (event.button !== 0) return;
    event.currentTarget.setPointerCapture(event.pointerId);
    event.currentTarget.focus({ preventScroll: true });
    onSelect(i);
  }
</script>

<div class="bb-gradient-stops" bind:this={rail} style:--gradient-stops="linear-gradient(90deg, {colors})">
  <button class="bb-gradient-stops__rail" type="button" aria-label={addLabel}
    onclick={(e) => onAdd(e.detail ? pointerValue(e.clientX, rail.getBoundingClientRect(), { min: 0, max: 100, step: 1 }) : undefined)}></button>
  {#each stops as stop, i (i)}
    <span class="bb-gradient-stops__handle" class:is-active={selected === i} role="slider" tabindex="0"
      style:left="{stop.position}%" style:--stop-color={stop.color}
      aria-label="{label} {i + 1}" aria-valuemin={range(i).min} aria-valuemax={range(i).max}
      aria-valuenow={stop.position} aria-valuetext="{stop.color}, {stop.position}%"
      onfocus={() => onSelect(i)} onkeydown={(e) => keydown(e, i)} onpointerdown={(e) => grab(e, i)}
      onpointermove={(e) => {
        if (e.currentTarget.hasPointerCapture(e.pointerId)) onMove(i, pointerValue(e.clientX, rail.getBoundingClientRect(), range(i)));
      }}></span>
  {/each}
</div>
