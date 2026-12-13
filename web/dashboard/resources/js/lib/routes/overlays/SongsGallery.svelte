<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import { type SongsConfig, type SongStyle } from '@bagel/kit/overlays';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';
  import Modal from '@bagel/ui/svelte/Modal.svelte';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';

  import SongCatalog from './SongCatalog.svelte';

  let { config, previewOrigin, onBrowse, onPick }: {
    config: SongsConfig;
    previewOrigin: string;
    onBrowse?: () => Promise<void>;
    onPick: (style: SongStyle) => void;
  } = $props();
  const value = $derived(config.style);
  const { t } = getI18n();
  let open = $state(false);

  function choose(style: SongStyle) {
    open = false;
    if (style !== value) onPick(style);
  }
</script>

<div class="style-row">
  <div>
    <Text as="span" size="xs" tone="muted">{t('overlays.songStyle')}</Text>
    <Heading level={6} as="h2">{t(`overlays.songStyleOption.${value}`)}</Heading>
  </div>
  <Button variant="secondary" size="sm" aria-haspopup={onBrowse ? undefined : 'dialog'} onclick={() => onBrowse ? onBrowse() : open = true}>
    <Icon name="modules" size={16} />
    {t('overlays.changeStyle')}
  </Button>
</div>

<Modal bind:open class="bb-modal--wide songs-catalog" label={t('overlays.songCatalog')}>
  <CardHead title={t('overlays.songCatalog')} headingLevel={2}>
    {#snippet actions()}
      <IconButton label={t('common.cancel')} onclick={() => open = false}><Icon name="x" size={16} /></IconButton>
    {/snippet}
  </CardHead>
  <Scroller maxHeight="calc(100dvh - 10rem)" padding="4px">
    <SongCatalog {config} {previewOrigin} onPick={choose} />
  </Scroller>
</Modal>

<style>
  .style-row { display: flex; align-items: center; justify-content: space-between; gap: var(--bb-space-2); }
  .style-row { margin-block-end: var(--bb-space-5); }
  :global(.songs-catalog) { --modal-wide-width: 72rem; }
</style>
