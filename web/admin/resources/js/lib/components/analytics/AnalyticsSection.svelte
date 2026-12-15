<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconTile from '@bagel/ui/svelte/IconTile.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import type { Snippet } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';

  const symbols = {
    overview: 'overview', growth: 'activity', engagement: 'waveform', retention: 'clock',
    revenue: 'coins', features: 'modules', overlays: 'overlay', community: 'users',
    recipes: 'branch', reliability: 'pulse', commands: 'commands', audience: 'twitch'
  } as const;

  let { id, children }: { id: keyof typeof symbols; children: Snippet } = $props();
  const { t } = getI18n();
</script>

<section {id} aria-labelledby={`${id}-heading`} class="analytics-section" tabindex="-1">
  <Stack gap={4}>
    <div class="section-head">
      <IconTile><Icon name={symbols[id]} size={18} /></IconTile>
      <Stack gap={1}>
        <Heading id={`${id}-heading`} level={2} variant="section">{t(`admin.analytics.section.${id}.title`)}</Heading>
        <Text as="p" size="sm" tone="muted">{t(`admin.analytics.section.${id}.question`)}</Text>
      </Stack>
    </div>
    {@render children()}
  </Stack>
</section>

<style>
  .section-head {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    align-items: center;
    gap: var(--bb-space-3);
    overflow-wrap: anywhere;
  }
  .analytics-section {
    min-inline-size: 0;
    scroll-margin-block-start: var(--bb-space-9);
  }
</style>
