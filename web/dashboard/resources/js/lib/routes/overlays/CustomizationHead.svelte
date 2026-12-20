<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';

  let { changed, onReset }: { changed: boolean; onReset: () => void } = $props();
  const { t } = getI18n();
</script>

<CardHead variant="list" headingLevel={2} title={t('overlays.songCustomization')}>
  {#snippet actions()}
    <Stack gap={0} hideWhenInert="reserve" inert={!changed} style="inline-size: 45%">
      <Button size="sm" variant="ghost" block onclick={onReset}>
        <bb-fit><span data-fit="">{t('overlays.songReset')}</span></bb-fit>
      </Button>
    </Stack>
  {/snippet}
</CardHead>
