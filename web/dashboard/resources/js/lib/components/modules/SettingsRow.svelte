<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { Snippet } from 'svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import FlowIcon from '#lib/components/flow/FlowIcon.svelte';
  import type { FlowIconName } from '#lib/flow/icons';

  let { title, help, helpId, icon, children }: {
    title: string;
    help: string;
    helpId?: string;
    icon?: FlowIconName;
    children: Snippet;
  } = $props();
</script>

<section class="settings-row">
  <div class="path-head">
    <Heading level={5} as="h2">
      {#if icon}<span class="path-title"><FlowIcon name={icon} size={20} />{title}</span>{:else}{title}{/if}
    </Heading>
    <Text size="sm" tone="muted" id={helpId}>{help}</Text>
  </div>
  {@render children()}
</section>

<style>
  .settings-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 2fr);
    column-gap: var(--shell-gap);
    align-items: start;
  }
  .settings-row:not(:first-child) {
    margin-top: 28px;
    padding-top: 28px;
    border-top: var(--shell-rule);
  }
  .path-head { display: grid; gap: 8px; margin-bottom: 24px; grid-row: 1 / span 3; }
  .path-title { display: inline-flex; align-items: center; gap: 12px; }
  @container (max-width: 900px) {
    .settings-row { grid-template-columns: minmax(0, 1fr); }
    .path-head { grid-row: auto; }
  }
</style>
