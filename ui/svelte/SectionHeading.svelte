<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { SvelteHTMLElements } from 'svelte/elements';
  import '../styles/elements/section-heading.css';
  import type { Snippet } from 'svelte';

  type Own = {
    eyebrow?: string;
    title: string;
    headingLevel?: 1 | 2 | 3 | 4 | 5 | 6;
    align?: 'center' | 'left';
    variant?: 'display';
    class?: string;
    badge?: Snippet;
  };

  let {
    eyebrow,
    title,
    headingLevel = 2,
    align = 'center',
    variant,
    class: className = '',
    badge,
    ...rest
  }: Own & Omit<SvelteHTMLElements['div'], keyof Own> = $props();

  const classes = $derived(
    ['bb-section-heading', `bb-section-heading--${align}`, variant && `bb-section-heading--${variant}`, className || null]
      .filter(Boolean)
      .join(' '),
  );
</script>

<div class={classes} {...rest}>{#if eyebrow || badge}<div
    class="bb-section-heading__meta reveal-in"
  >{#if eyebrow}<span class="bb-section-heading__eyebrow"><bb-fit>{eyebrow}</bb-fit></span>{/if}{#if badge}{@render badge()}{/if}</div
  >{/if}<svelte:element this={`h${headingLevel}`} class="bb-section-heading__title reveal-in" style="--reveal-i: 1"><bb-fit mode="block">{title}</bb-fit></svelte:element></div>
