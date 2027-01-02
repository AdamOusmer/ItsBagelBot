<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { Snippet } from 'svelte';
  import type { HTMLAttributes } from 'svelte/elements';
  import '../styles/elements/collapse.css';

  type Own = {
    open: boolean;
    gap?: string;
    children: Snippet;
  };

  let {
    open, gap, children, inert, class: className, ...rest
  }: Own & Omit<HTMLAttributes<HTMLDivElement>, 'children' | 'aria-hidden'> = $props();
</script>

<div class={['bb-collapse', className]} class:is-open={open} aria-hidden={!open}
  inert={inert ?? !open} style:--bb-collapse-gap={gap} {...rest}>
  {@render children()}
</div>
