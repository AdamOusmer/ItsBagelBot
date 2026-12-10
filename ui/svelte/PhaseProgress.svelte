<script module lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  export type PhaseStep = { label: string; phase: string };
</script>

<script lang="ts">
  import '../styles/elements/phase-progress.css';
  import type { ProgressTone } from '../lib/tone';
  import ProgressBar from './ProgressBar.svelte';
  import Text from './Text.svelte';

  type Own = {
    steps: readonly PhaseStep[];
    current: number;
    label: string;
    skipped?: readonly number[];
    position?: (step: string, n: number, total: number) => string;
    class?: string;
  };

  let {
    steps,
    current,
    label,
    skipped = [],
    position = (step, n, total) => `${step}, ${n}/${total}`,
    class: className = '',
  }: Own = $props();

  function tone(index: number): ProgressTone {
    if (skipped.includes(index)) return 'warning';
    if (index === current) return 'neutral';
    return index < current ? 'success' : 'inactive';
  }

  const phases = $derived(
    [...new Set(steps.map((s) => s.phase))].map((name) => {
      const members = steps.flatMap((s, i) => (s.phase === name ? [i] : []));
      return { name, members, on: members.includes(current), done: members.every((i) => i < current) };
    }),
  );
  const active = $derived(phases.find((p) => p.on));
  const detail = $derived(
    active && active.members.length > 1
      ? position(steps[current].label, active.members.indexOf(current) + 1, active.members.length)
      : '',
  );
</script>

<nav class={['bb-phases', className || null]} aria-label={label} style:--phases-n={phases.length}>
  {#each phases as p (p.name)}
    <div class={['bb-phases__phase', p.on && 'is-on', p.done && 'is-done']} aria-current={p.on ? 'step' : undefined}>
      <span class="bb-phases__name bb-fit-box"><Text as="span" size="xs" mono tone={p.on || p.done ? 'default' : 'muted'}><bb-fit group="bb-phases">{p.name}</bb-fit></Text></span>
      <ProgressBar size="sm" label={p.name} value={null} segments={p.members.map(tone)} current={p.members.indexOf(current)} />
    </div>
  {/each}
  <span class="bb-phases__detail bb-fit-box"><Text as="span" size="xs" tone="muted"><bb-fit>{detail}</bb-fit></Text></span>
</nav>
