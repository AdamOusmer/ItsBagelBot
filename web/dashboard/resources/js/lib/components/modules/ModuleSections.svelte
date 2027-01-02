<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { Snippet } from 'svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';

  let { label, sections, section = $bindable(), head, notices, link, children }: {
    label: string;
    sections: { value: string; label: string; count?: number; attrs?: Record<string, string> }[];
    section: string;
    head: Snippet;
    notices?: Snippet;
    link?: Snippet;
    children: Snippet;
  } = $props();
</script>

<section class="screen active shell">
  {@render head()}
  {@render notices?.()}

  <div class="body">
    <div class="bar">
      <div class="nav">
        <SegmentedControl even plain {label} options={sections} bind:value={section} />
      </div>
      <div class="picker">
        <Select fill label={label} options={sections} bind:value={section} />
      </div>
      {@render link?.()}
    </div>
    {@render children()}
  </div>
</section>

<style>
  .shell {
    container-type: inline-size;
    --shell-gap: clamp(32px, 4vw, 64px);
    --shell-rule: 1px solid rgba(var(--bb-white-rgb), .12);
  }
  .body { padding-top: 12px; display: grid; grid-template-columns: minmax(0, 1fr); gap: 28px; }
  .bar { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 12px; }
  .nav, .picker { flex: 1 1 12rem; min-width: 0; }
  .picker { display: none; }
  @container (max-width: 700px) {
    .nav { display: none; }
    .picker { display: block; }
  }
</style>
