<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Eyebrow from '@bagel/ui/svelte/Eyebrow.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';

  let { label, count }: { label: string; count: number } = $props();
</script>

<div class="group-head">
  <Eyebrow>{label}</Eyebrow>
  <Text as="span" size="xs" mono tone="muted">{count}</Text>
  <span class="g-rule" aria-hidden="true"></span>
</div>

<style>
  .group-head {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 14px 18px 6px;
  }
  .g-rule { flex: 1; height: 1px; background: var(--bb-border); }
</style>
