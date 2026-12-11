<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { Component } from 'svelte';
  import { propsSnapshotter } from './stable-props.svelte';

  let { page: Page, props }: { page: Component<any>; props: Record<string, unknown> } = $props();
  const snapshot = propsSnapshotter();
  const plain = $derived(snapshot(props));
</script>

<Page {...plain} />
