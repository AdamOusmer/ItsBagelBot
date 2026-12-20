<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { Snippet } from 'svelte';
  import PageToolbar from '@bagel/ui/svelte/PageToolbar.svelte';

  let { searchField, filters, children }: { searchField: Snippet; filters: Snippet; children?: Snippet } = $props();
</script>

<div class="list-toolbar" class:with-states={!!children}>
  <PageToolbar class="toolbar-row">
    {#snippet leading()}
      <div class="toolbar-search">{@render searchField()}</div>
    {/snippet}
    {#snippet trailing()}
      <div class="toolbar-filters">{@render filters()}</div>
    {/snippet}
  </PageToolbar>
  {@render children?.()}
</div>

<style>
  .list-toolbar {
    container-type: inline-size;
    --page-toolbar-after: 0px;
    --page-toolbar-gap: var(--bb-space-2);
    margin-bottom: var(--bb-space-5);
  }
  .list-toolbar.with-states { --page-toolbar-after: var(--bb-space-3); }
  .list-toolbar :global(.toolbar-row) { flex-wrap: wrap; }
  .toolbar-search { flex: 1 1 calc(100% - 384px); min-width: 0; }
  .toolbar-filters {
    display: grid;
    grid-template-columns: var(--list-filter-columns, repeat(2, minmax(0, 1fr)));
    align-items: center;
    gap: var(--bb-space-3);
    flex: 0 0 360px;
    min-width: 0;
  }
  @container (max-width: 720px) {
    .toolbar-search { flex: 1 0 100%; }
    .toolbar-filters { flex: 1 0 100%; gap: var(--bb-space-2); }
  }
</style>
