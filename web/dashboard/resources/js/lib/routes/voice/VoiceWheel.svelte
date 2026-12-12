<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { untrack } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import { voiceOptions } from '#lib/components/voice/voice-options';

  let { voice, playing, onSelect, onPlay }: {
    voice: string;
    playing: string | null;
    onSelect: (voice: string) => void;
    onPlay: (voice: string) => void;
  } = $props();

  const ROW_PX = 44;
  const MOVES: Record<string, number> = { ArrowDown: 1, ArrowUp: -1 };

  const { t } = getI18n();
  const options = voiceOptions(t);
  const span = options.length;
  const items = [0, 1, 2].flatMap((copy) => options.map((option) => ({ value: option.value, copy })));

  let wheel = $state<HTMLDivElement>();
  const initialRow = (value: string) => span + Math.max(0, options.findIndex((option) => option.value === value));
  let position = $state(untrack(() => initialRow(voice)));
  const center = $derived(Math.round(position));
  const focused = $derived(items[center].value);

  $effect(() => {
    if (!wheel) return;
    const selected = voice;
    if (wheel.scrollTop && untrack(() => focused) === selected) return;
    const row = initialRow(selected);
    position = row;
    wheel.scrollTop = row * ROW_PX;
  });

  function select(index: number) {
    if (!wheel) return;
    const row = Math.round(index);
    const shift = span * (1 - Math.floor(row / span));
    position = index + shift;
    if (shift) wheel.scrollTop = position * ROW_PX;
    if (focused !== voice) onSelect(focused);
  }

  function onscroll() {
    if (wheel) select(wheel.scrollTop / ROW_PX);
  }

  function move(index: number) {
    if (!wheel) return;
    wheel.scrollTop = index * ROW_PX;
    select(index);
  }

  function onkeydown(event: KeyboardEvent) {
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault();
      onPlay(focused);
      return;
    }
    if (!(event.key in MOVES)) return;
    event.preventDefault();
    move(center + MOVES[event.key]);
  }

  const itemStyle = (index: number) => {
    const distance = Math.abs(index - position);
    return `opacity: ${Math.max(0.12, 1 - distance * 0.32)}; transform: scale(${Math.max(0.72, 1 - distance * 0.11)})`;
  };
</script>

<div class="wheel" bind:this={wheel} data-lenis-prevent role="listbox" tabindex="0" aria-label={t('voice.choose')}
  aria-activedescendant="voice-wheel-1-{focused}" {onscroll} {onkeydown}>
  {#each items as item, i (`${item.copy}-${item.value}`)}
    <button type="button" id="voice-wheel-{item.copy}-{item.value}" role="option" aria-selected={i === center}
      aria-hidden={item.copy !== 1} tabindex="-1" class="item" class:center={i === center} style={itemStyle(i)}
      onclick={() => (i === center ? onPlay(item.value) : move(i))}>
      <span class="dot" class:on={item.value === voice}></span>
      <span class="name">{item.value}</span>
      <span class="play" aria-hidden="true"><Icon name={playing === item.value ? 'stop' : 'play'} /></span>
    </button>
  {/each}
</div>

<style>
  .wheel {
    --row: 44px;
    --rows: var(--wheel-rows, 5);
    block-size: calc(var(--row) * var(--rows));
    overflow-y: auto;
    overscroll-behavior-y: contain;
    scroll-snap-type: y mandatory;
    scrollbar-width: none;
    padding-block: calc(var(--row) * (var(--rows) - 1) / 2);
    mask-image: linear-gradient(to bottom, transparent, black 30%, black 70%, transparent);
    outline: none;
    border-radius: var(--bb-radius-md);
  }
  .wheel::-webkit-scrollbar { display: none; }
  .wheel:focus-visible { box-shadow: 0 0 0 2px rgba(var(--bb-tan-rgb), 0.5); }
  .item {
    --bb-cursor: quiet;
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
    align-items: center;
    gap: var(--bb-space-3);
    inline-size: 100%;
    block-size: var(--row);
    scroll-snap-align: center;
    padding: 0;
    border: 0;
    background: none;
    color: var(--bb-muted);
    font: inherit;
    cursor: pointer;
  }
  .name { grid-column: 2; font-size: 21px; font-weight: 500; letter-spacing: -0.01em; }
  .center { color: var(--bb-white); }
  .center .name { font-size: 25px; font-weight: 600; }
  .dot {
    grid-column: 1;
    justify-self: end;
    inline-size: 6px;
    block-size: 6px;
    border-radius: 50%;
    corner-shape: round;
    background: var(--bb-green-glow);
    opacity: 0;
    transition: opacity var(--bb-dur-fast) var(--bb-ease-out-expo);
  }
  .dot.on { opacity: 1; }
  .play {
    grid-column: 3;
    justify-self: start;
    display: inline-flex;
    inline-size: 16px;
    block-size: 16px;
    opacity: 0;
    transition: opacity var(--bb-dur-fast) var(--bb-ease-out-expo);
  }
  .play :global(svg) { inline-size: 100%; block-size: 100%; }
  .center .play { opacity: 0.7; }
  .center:hover .play { opacity: 1; }
</style>
