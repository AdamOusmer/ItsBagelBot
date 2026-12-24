<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { Snippet } from 'svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';

  let { label, sections, section = $bindable(), head, notices, children }: {
    label: string;
    sections: { value: string; label: string; count?: number }[];
    section: string;
    head: Snippet;
    notices?: Snippet;
    children: Snippet;
  } = $props();
</script>

<section class="screen active shell">
  {@render head()}
  {@render notices?.()}

  <div class="body">
    <div class="nav">
      <SegmentedControl even plain {label} options={sections} bind:value={section} />
    </div>
    <div class="picker">
      <Select fill label={label} options={sections} bind:value={section} />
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
  .picker { display: none; }
  @container (max-width: 700px) {
    .nav { display: none; }
    .picker { display: block; }
  }
</style>
