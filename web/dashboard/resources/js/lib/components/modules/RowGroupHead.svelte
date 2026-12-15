<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';

  let { label, count }: { label: string; count: number } = $props();
</script>

<div class="group-head">
  <CardHead variant="list" title={label} {count} />
</div>

<style>
  .group-head { padding-top: 20px; }
</style>
