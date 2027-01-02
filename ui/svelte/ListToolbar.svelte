<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { Snippet } from 'svelte';
  import type { SvelteHTMLElements } from 'svelte/elements';
  import '../styles/elements/list-toolbar.css';
  import PageToolbar from './PageToolbar.svelte';

  type Own = { searchField: Snippet; filters?: Snippet; children?: Snippet; class?: string };

  let {
    searchField,
    filters,
    children,
    class: className = '',
    ...rest
  }: Own & Omit<SvelteHTMLElements['div'], keyof Own> = $props();

  const classes = $derived(
    [
      'bb-list-toolbar',
      children ? 'bb-list-toolbar--tabs' : null,
      filters ? null : 'bb-list-toolbar--search',
      className || null,
    ]
      .filter(Boolean)
      .join(' '),
  );
</script>

{#snippet search()}
  <div class="bb-list-toolbar__search">{@render searchField()}</div>
{/snippet}

{#snippet filterRow()}
  <div class="bb-list-toolbar__filters">{@render filters?.()}</div>
{/snippet}

<div class={classes} {...rest}>
  <PageToolbar leading={search} trailing={filters ? filterRow : undefined} />
  {@render children?.()}
</div>
