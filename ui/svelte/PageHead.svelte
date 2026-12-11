<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { SvelteHTMLElements } from 'svelte/elements';
  import '../styles/elements/page.css';
  import type { Snippet } from 'svelte';

  type Own = {
    eyebrow?: string;
    title?: string;
    description?: string;
    children?: Snippet;
    trailing?: Snippet;
    compact?: boolean;
    clip?: boolean;
    class?: string;
  };

  let {
    eyebrow,
    title,
    description,
    children,
    trailing,
    compact = false,
    clip = false,
    class: className = '',
    ...rest
  }: Own & Omit<SvelteHTMLElements['div'], keyof Own> = $props();

  const classes = $derived(
    [
      'bb-page-head',
      trailing ? 'bb-page-head--trailed' : null,
      compact ? 'bb-page-head--compact' : null,
      clip ? 'bb-page-head--clip' : null,
      className || null,
    ]
      .filter(Boolean)
      .join(' '),
  );
</script>

<div class={classes} {...rest}
  ><div class="bb-page-head__main"
    >{#if eyebrow}<span class="bb-page-head__eyebrow">{eyebrow}</span>{/if}<h1 tabindex="-1">{#if children}{@render children()}{:else}{title}{/if}</h1
    >{#if description}<p class="bb-page-head__description" title={clip ? description : undefined}>{description}</p>{/if}</div
  >{#if trailing}<div class="bb-page-head__trail">{@render trailing()}</div>{/if}</div
>
