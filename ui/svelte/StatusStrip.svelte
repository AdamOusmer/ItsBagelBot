<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { Snippet } from 'svelte';
  import type { SvelteHTMLElements } from 'svelte/elements';
  import type { StatusDotTone } from '../lib/tone';
  import '../styles/elements/status-strip.css';
  import Card from './Card.svelte';
  import Heading from './Heading.svelte';
  import Skeleton from './Skeleton.svelte';
  import StatusDot from './StatusDot.svelte';
  import VisuallyHidden from './VisuallyHidden.svelte';

  type Own = {
    label: string;
    title: string | undefined;
    loadingText: string;
    tone?: StatusDotTone;
    children?: Snippet;
    class?: string;
  };

  let {
    label,
    title,
    loadingText,
    tone = 'neutral',
    children,
    class: className = '',
    ...rest
  }: Own & Omit<SvelteHTMLElements['div'], keyof Own> = $props();
  const loading = $derived(title === undefined);
</script>

<div class={['bb-status-strip', className]} {...rest}>
  <Card as="section" aria-busy={loading || undefined} aria-label={label}>
    <div class="bb-status-strip__row">
      {#if loading}
        <VisuallyHidden>{loadingText}</VisuallyHidden>
        <span aria-hidden="true"><Skeleton variant="text" width="18ch" /></span>
      {:else}
        <StatusDot {tone} flat />
        <Heading level={6} as="span" variant="title">{title}</Heading>
      {/if}
      <div class="bb-status-strip__spacer"></div>
      {#if children}
        <span class="bb-status-strip__actions" class:is-loading={loading} inert={loading}>{@render children()}</span>
      {/if}
    </div>
  </Card>
</div>
