<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { HTMLAttributes } from 'svelte/elements';
  import '../styles/elements/tag.css';
  import '../styles/elements/mark.css';
  import type { Snippet } from 'svelte';
  import type { TagTone } from '../lib/tone';

  type Own = {
    logo?: { src: string; alt: string };
    tone?: TagTone;
    bare?: boolean;
    literal?: boolean;
    contain?: boolean;
    mark?: 'solid' | 'hollow' | 'dash' | 'up' | 'plus';
    sweep?: boolean;
    status?: boolean;
    as?: 'span' | 'small' | 'div';
    class?: string;
    children: Snippet;
  };

  let {
    logo,
    tone = undefined,
    bare = false,
    literal = false,
    contain = false,
    mark = undefined,
    sweep = false,
    status = false,
    as: tag = 'span',
    class: className = '',
    children,
    ...rest
  }: Own & Omit<HTMLAttributes<HTMLElement>, keyof Own> = $props();

  const classes = $derived(
    [
      'bb-tag',
      tone ? `bb-tag--${tone}` : null,
      bare ? 'bb-tag--bare' : null,
      literal ? 'bb-tag--literal' : null,
      contain ? 'bb-tag--contain' : null,
      className || null,
    ]
      .filter(Boolean)
      .join(' '),
  );
</script>

<svelte:element this={tag} class={classes} role={status ? 'status' : undefined} {...rest}
  >{#if mark}<i
      class="bb-mark{mark === 'solid' ? '' : ` bb-mark--${mark}`}"
      aria-hidden="true"
    ></i>{/if}{#if logo}<img class="bb-tag__logo" src={logo.src} alt={logo.alt} title={logo.alt} width="16" height="16" />{/if}{@render children()}{#if sweep}<i class="bb-sweep" aria-hidden="true"></i>{/if}</svelte:element
>
