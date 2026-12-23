<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import type { Snippet } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';

  let { id, children }: { id: string; children: Snippet } = $props();
  const { t } = getI18n();
</script>

<section aria-labelledby={`${id}-heading`} class="analytics-section">
  <Stack gap={6}>
    <Stack gap={1}>
      <Heading level={4} as="h2" id={`${id}-heading`}>{t(`admin.analytics.section.${id}.title`)}</Heading>
      <Text as="p" size="sm" tone="muted">{t(`admin.analytics.section.${id}.question`)}</Text>
    </Stack>
    {@render children()}
  </Stack>
</section>

<style>
  .analytics-section { min-inline-size: 0; }
</style>
