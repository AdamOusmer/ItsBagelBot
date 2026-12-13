<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { tick } from 'svelte';
  import { keyValue, pointerValue, snapValue } from '../lib/slider';
  import '../styles/elements/gradient-stops.css';

  type Stop = { position: number; color: string };
  let { stops, selected, label, addLabel, onSelect, onMove, onAdd, onRemove, onEdit }: {
    stops: Stop[];
    selected: number;
    label: string;
    addLabel: string;
    onSelect: (index: number) => void;
    onMove: (index: number, position: number) => void;
    onAdd: (position?: number) => void;
    onRemove: () => void;
    onEdit: (anchor: HTMLElement) => void;
  } = $props();

  let rail: HTMLDivElement;
  const scale = { min: 0, max: 100, step: 1 };
  let width = $state(0);
  let dragOffset = 0;
  let dragged = false;
  const handles = $derived.by(() => {
    const spacing = Math.min(24, width / Math.max(1, stops.length - 1));
    let previous = -spacing;
    return stops.map(({ position }, i) => {
      const right = width - (stops.length - i - 1) * spacing;
      previous = Math.min(right, Math.max(previous + spacing, width * position / 100));
      return previous;
    });
  });

  const colors = $derived(stops.length < 2 ? 'transparent, transparent' : stops.map(stop => stop.color + ' ' + stop.position + '%').join(', '));
  function range(i: number) {
    return { min: (stops[i - 1]?.position ?? -1) + 1, max: (stops[i + 1]?.position ?? 101) - 1, step: 1 };
  }
  async function changeCount(action: () => void) {
    action();
    await tick();
    rail.querySelectorAll<HTMLElement>('[role="slider"]')[selected]?.focus({ preventScroll: true });
  }

  function keydown(event: KeyboardEvent, i: number) {
    if (event.metaKey || event.ctrlKey) return;
    const position = stops[i]!.position;
    const limits = range(i);
    const next = keyValue(event.key, position, limits);
    if (next === null) return shortcut(event);
    event.preventDefault();
    const fast = event.shiftKey && event.key.startsWith('Arrow');
    const value = fast ? snapValue(position + (next - position) * 10, limits) : next;
    if (value !== position) onMove(i, value);
  }

  function shortcut(event: KeyboardEvent) {
    const edit = () => onEdit(event.currentTarget as HTMLElement);
    const actions: Record<string, () => void> = {
      Enter: edit, ' ': edit,
      Delete: () => changeCount(onRemove), Backspace: () => changeCount(onRemove),
      Insert: () => changeCount(onAdd), '+': () => changeCount(onAdd)
    };
    const action = actions[event.key];
    if (!action) return;
    event.preventDefault();
    if (!event.repeat) action();
  }

  function grab(event: PointerEvent & { currentTarget: HTMLElement }, i: number) {
    if (event.button !== 0) return;
    const box = rail.getBoundingClientRect();
    dragged = false;
    dragOffset = event.clientX - box.left - stops[i]!.position * box.width / 100;
    event.currentTarget.setPointerCapture(event.pointerId);
    event.currentTarget.focus({ preventScroll: true });
  }

  function move(event: PointerEvent & { currentTarget: HTMLElement }, i: number) {
    if (!event.currentTarget.hasPointerCapture(event.pointerId)) return;
    const raw = pointerValue(event.clientX - dragOffset, rail.getBoundingClientRect(), scale);
    const position = snapValue(raw, range(i));
    if (position === stops[i]!.position) return;
    dragged = true;
    onMove(i, position);
  }
</script>

<div class="bb-gradient-stops" bind:this={rail} bind:clientWidth={width} style:--gradient-stops="linear-gradient(90deg, {colors})">
  <button class="bb-gradient-stops__rail" type="button" aria-label={addLabel}
    onclick={(e) => e.detail ? onAdd(pointerValue(e.clientX, rail.getBoundingClientRect(), scale)) : changeCount(onAdd)}></button>
  <svg class="bb-gradient-stops__guides" aria-hidden="true">
    {#each stops as stop, i (i)}
      <line x1="{stop.position}%" y1="0" x2={handles[i]} y2="10" stroke="currentColor" opacity={selected === i ? 1 : 0.42} />
    {/each}
  </svg>
  {#each stops as stop, i (i)}
    <span class="bb-gradient-stops__handle" class:is-active={selected === i} role="slider" tabindex="0"
      style:left="{handles[i]}px" style:--stop-color={stop.color}
      aria-keyshortcuts="Enter Space Insert Delete Backspace"
      aria-label="{label} {i + 1}" aria-valuemin={range(i).min} aria-valuemax={range(i).max}
      aria-valuenow={stop.position} aria-valuetext="{stop.color}, {stop.position}%"
      onfocus={() => onSelect(i)} onkeydown={(e) => keydown(e, i)} onpointerdown={(e) => grab(e, i)}
      onclick={(e) => { if (!dragged) onEdit(e.currentTarget); }}
      onpointermove={(e) => move(e, i)}></span>
  {/each}
</div>
