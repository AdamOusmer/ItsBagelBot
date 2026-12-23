<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { StatusTone } from '@bagel/kit/status-tone';
  import ManagementRow from '@bagel/ui/svelte/ManagementRow.svelte';
  import StatusDot from '@bagel/ui/svelte/StatusDot.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';

  let { title, meta, tone, stateLabel, rateText }: {
    title: string;
    meta: string;
    tone: StatusTone;
    stateLabel: string;
    rateText: string;
  } = $props();
</script>

<ManagementRow href="/trials" {title} {meta}>
  {#snippet marks()}
    <span class="marks">
      <StatusDot {tone} flat />
      <Text as="span" size="xs" tone={tone === 'neutral' ? 'muted' : tone}>
        <bb-fit><span data-fit>{stateLabel}</span></bb-fit>
      </Text>
      <Text as="span" size="xs" mono tone="muted">{rateText}</Text>
    </span>
  {/snippet}
</ManagementRow>

<style>
  .marks {
    display: flex;
    align-items: center;
    gap: var(--bb-space-2);
  }
</style>
