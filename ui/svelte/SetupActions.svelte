<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { Snippet } from 'svelte';
  import type { HTMLAttributes } from 'svelte/elements';
  import '../styles/elements/setup-step.css';

  type Own = {
    children: Snippet;
  };

  let { children, class: className, ...rest }: Own & Omit<HTMLAttributes<HTMLDivElement>, 'children'> = $props();
</script>

<div class={['bb-setup-actions', className]} {...rest}>{@render children()}</div>
