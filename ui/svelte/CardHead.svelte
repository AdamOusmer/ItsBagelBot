<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import type { Snippet } from 'svelte';
  import '../styles/elements/card.css';

  let { title, headingLevel = 3, headingId, variant, count, actions }: {
    title: string;
    headingLevel?: 1 | 2 | 3 | 4 | 5 | 6;
    headingId?: string;
    variant?: 'list';
    count?: number;
    actions?: Snippet;
  } = $props();
</script>

<div class="bb-card-head" class:bb-card-head--list={variant === 'list'}>
  <svelte:element this={`h${headingLevel}`} class="bb-card-head__title" id={headingId}>{title}</svelte:element>
  {#if count !== undefined}<span class="bb-card-head__count">{count}</span>{/if}
  {#if actions}{@render actions()}{/if}
</div>
