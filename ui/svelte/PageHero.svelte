<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { onMount, type Snippet } from 'svelte';
  import type { SvelteHTMLElements } from 'svelte/elements';
  import { riseLines } from '../lib/line-rise';
  import '../styles/elements/page-hero.css';
  import Eyebrow from './Eyebrow.svelte';
  import LightField from './LightField.svelte';

  type Own = {
    art?: Snippet;
    eyebrow?: string;
    title: string;
    description?: string;
    class?: string;
  };

  let {
    art,
    eyebrow,
    title,
    description,
    class: className = '',
    ...rest
  }: Own & Omit<SvelteHTMLElements['header'], keyof Own> = $props();

  const classes = $derived(['bb-page-hero', className || null].filter(Boolean).join(' '));

  let heading: HTMLHeadingElement;

  onMount(() => riseLines(heading));
</script>

<header class={classes} {...rest}><LightField /><div class="bb-page-hero__inner"
  >{@render art?.()}{#if eyebrow}<Eyebrow ruled class="bb-page-hero__eyebrow"><bb-fit>{eyebrow}</bb-fit></Eyebrow>{/if}<h1
      class="bb-page-hero__title" bind:this={heading}><bb-fit mode="block">{title}</bb-fit></h1
    >{#if description}<p class="bb-page-hero__desc"><bb-fit mode="block">{description}</bb-fit></p>{/if}</div
  ></header>
