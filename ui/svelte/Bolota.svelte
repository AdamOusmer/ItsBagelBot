<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { onDestroy } from 'svelte';
  import AvatarPlate from './AvatarPlate.svelte';
  import { bolotaPalette, viewBoxOf, type BolotaTone } from '../lib/bolota-box';
  import { prefersReducedMotion as reducedMotion } from '../lib/motion-query';
  import { parts, type Expression, type Palette } from '@luzir/bolota';
  import type { EngineHandle } from '@luzir/bolota/engine';

  let {
    name,
    size = 30,
    palette,
    active = false,
    cycle = true,
    motionState = 'wander',
    follow = false,
    expression = null,
    staticExpression,
    sequence = null,
    sequenceKey = 0,
    sequenceHold = 0,
    sequenceFor = 0,
    gate = false,
    plate = true,
    viewBox: frame,
    title = '',
    class: klass = ''
  }: {
    name: string;
    size?: number;
    palette?: Palette | BolotaTone;
    active?: boolean;
    cycle?: boolean;
    motionState?: string;
    follow?: boolean;
    expression?: string | null;
    staticExpression?: Expression;
    sequence?: 'entrance' | 'burst' | 'orbit' | 'comet' | null;
    sequenceKey?: unknown;
    sequenceHold?: number;
    sequenceFor?: number;
    gate?: boolean;
    plate?: boolean;
    viewBox?: string;
    title?: string;
    class?: string;
  } = $props();

  const POOL = ['wander', 'attentive', 'surprised', 'excited', 'curious', 'confused', 'unimpressed'];
  const CYCLE_MS = 2600;

  const label = $derived(title || name);
  const PLATE_MAX = 48;
  const plated = $derived(plate && size <= PLATE_MAX);
  const colors = $derived(bolotaPalette(palette));
  const pose = $derived(parts(name, { size, palette: colors, background: false, title: label, expression: staticExpression }));
  const viewBox = $derived(frame ?? viewBoxOf(pose.inner));
  const styleVars = $derived(
    pose.vars
      ? Object.entries(pose.vars)
          .map(([k, v]) => `${k}:${v}`)
          .join(';')
      : undefined
  );

  const seedOffset = $derived(hash(name) % POOL.length);
  function hash(s: string): number {
    let h = 5381;
    for (let i = 0; i < s.length; i++) h = ((h << 5) + h + s.charCodeAt(i)) | 0;
    return Math.abs(h);
  }

  let el = $state<SVGSVGElement | null>(null);
  let handle: EngineHandle | null = null;
  let ready = $state(false);
  let running = false;
  let timer: ReturnType<typeof setInterval> | null = null;
  let step = 0;
  let seen = $state(false);
  const visible = $derived(!gate || seen);
  const watching = $derived(!visible && !!el);

  let enginePromise: Promise<typeof import('@luzir/bolota/engine')> | null = null;
  const loadEngine = () =>
    (enginePromise ??= Promise.all([
      import('@luzir/bolota/motion.css'),
      import('@luzir/bolota/gaze.css'),
      import('@luzir/bolota/engine')
    ]).then(([, , engine]) => engine));
  let sequencePromise: Promise<typeof import('@luzir/bolota/sequences')> | null = null;
  const loadSequences = () => (sequencePromise ??= import('@luzir/bolota/sequences'));

  function tickExpression() {
    if (!handle) return;
    handle.setExpression(POOL[(seedOffset + step++) % POOL.length]);
  }

  function startCycle() {
    if (timer || !cycle) return;
    if (!running || !handle) return;
    tickExpression();
    timer = setInterval(tickExpression, CYCLE_MS);
  }

  function stopCycle() {
    if (timer) clearInterval(timer);
    timer = null;
  }

  let mounting = false;
  let mountedName = '';

  async function startEngine() {
    if (handle || mounting) return;
    if (!el || reducedMotion()) return;
    mounting = true;
    const { mountEngine } = await loadEngine();
    if (!el || handle) {
      mounting = false;
      return;
    }
    const h = mountEngine(el, name, { size, palette: colors, background: false });
    mountedName = name;
    h.loop(motionState);
    if (follow) h.follow('window');
    step = 0;
    handle = h;
    mounting = false;
    running = true;
    ready = true;
  }

  function pauseEngine() {
    stopCycle();
    running = false;
    handle?.stop();
  }

  function resumeEngine() {
    running = true;
    if (!handle) {
      startEngine();
      return;
    }
    handle.play(motionState, { loop: true });
    if (cycle) startCycle();
  }

  function destroyEngine() {
    stopCycle();
    mounting = false;
    running = false;
    ready = false;
    if (!handle) return;
    handle.destroy();
    handle = null;
  }

  $effect(() => {
    if (!watching) return;
    if (typeof IntersectionObserver !== 'function') {
      seen = true;
      return;
    }
    const io = new IntersectionObserver((entries) => {
      if (!entries.some((entry) => entry.isIntersecting)) return;
      seen = true;
      io.disconnect();
    });
    io.observe(el!);
    return () => io.disconnect();
  });

  $effect(() => {
    const changed = handle && mountedName !== name;
    if (!visible || changed) destroyEngine();
    if (!visible) return;
    if (active) resumeEngine();
    else pauseEngine();
  });

  onDestroy(destroyEngine);

  async function runTransition(nameOfSequence: 'entrance' | 'burst' | 'orbit' | 'comet') {
    const { runSequence } = await loadSequences();
    if (!handle) return;
    runSequence(handle, nameOfSequence, {
      for: sequenceFor / 1000,
      hold: sequenceHold / 1000,
      rest: motionState
    });
  }

  $effect(() => {
    sequenceKey;
    if (!ready || !sequence) return;
    runTransition(sequence);
  });

  $effect(() => {
    if (!ready || !handle) return;
    if (!running) return;
    if (expression) {
      stopCycle();
      handle.setExpression(expression);
      return;
    }
    handle.setExpression(null);
    startCycle();
  });
</script>

{#snippet face()}
  {#key name}
    <svg
      bind:this={el}
      class="bolota {pose.cls ?? ''} {klass}"
      style={styleVars}
      {viewBox}
      width={size}
      height={size}
      role="img"
      aria-label={label}
    >
      {@html pose.inner}
    </svg>
  {/key}
{/snippet}

{#if plated}
  <AvatarPlate {size}>{@render face()}</AvatarPlate>
{:else}
  {@render face()}
{/if}

<style>
  .bolota { display: block; overflow: visible; }
</style>
