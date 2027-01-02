<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import Modal from '@bagel/ui/svelte/Modal.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { Snippet } from 'svelte';
  import type { PreviewConfig } from './links';
  import OverlayPreview from './OverlayPreview.svelte';

  let { open = $bindable(false), name, config, previewOrigin, premium, children, badge }: {
    open: boolean;
    name: string;
    config: PreviewConfig;
    previewOrigin: string;
    premium: boolean;
    children?: Snippet;
    badge?: Snippet;
  } = $props();

  const { t } = getI18n();
</script>

<Modal bind:open class="bb-modal--wide library-preview" label={name}>
  {#if open}
    <Stack gap={4}>
      <CardHead title={name}>
        {#snippet actions()}
          {@render badge?.()}
          <IconButton label={t('common.cancel')} onclick={() => open = false}><Icon name="x" size={16} /></IconButton>
        {/snippet}
      </CardHead>
      <OverlayPreview {name} {config} {previewOrigin} {premium} mode="live" />
      {@render children?.()}
    </Stack>
  {/if}
</Modal>

<style>
  :global(.library-preview) { --modal-wide-width: 64rem; }
</style>
