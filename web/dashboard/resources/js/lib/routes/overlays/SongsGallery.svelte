<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import { SONG_STYLES, songsPreviewUrl, type SongsConfig, type SongStyle } from '@bagel/kit/overlays';
  import { rovingFocus } from '@bagel/ui/svelte/actions';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import Grid from '@bagel/ui/svelte/Grid.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';
  import Modal from '@bagel/ui/svelte/Modal.svelte';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';

  let { config, previewOrigin, onPick }: {
    config: SongsConfig;
    previewOrigin: string;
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
  <Button variant="secondary" aria-haspopup="dialog" aria-expanded={open} onclick={() => open = true}>
    <Icon name="modules" size={16} />
    {t('overlays.songBrowse')}
  </Button>
</div>

<Modal bind:open class="bb-modal--wide songs-catalog" label={t('overlays.songCatalog')}>
  <CardHead title={t('overlays.songCatalog')} headingLevel={2}>
    {#snippet actions()}
      <IconButton label={t('common.cancel')} onclick={() => open = false}><Icon name="x" size={16} /></IconButton>
    {/snippet}
  </CardHead>
  <Scroller maxHeight="calc(100dvh - 10rem)" padding="4px">
    <div class="catalog" use:rovingFocus={{ selector: '[data-style-option]', orientation: 'both' }}>
      <Grid min="25rem" gap={4}>
        {#each SONG_STYLES as style (style)}
          <Card as="button" type="button" flush hover selected={value === style} aria-pressed={value === style}
            style="--bb-cursor: quiet" data-style-option={style} onclick={() => choose(style)}>
            <span class="sample bb-dot-canvas" aria-hidden="true">
              <iframe class="preview" title={t(`overlays.songStyleOption.${style}`)} tabindex="-1" loading="lazy"
                sandbox="allow-scripts allow-same-origin" referrerpolicy="no-referrer"
                src={songsPreviewUrl({ ...config, style }, previewOrigin) + '&studio=1&catalog=1'}></iframe>
            </span>
            <span class="caption">
              <Heading level={6} as="span">{t(`overlays.songStyleOption.${style}`)}</Heading>
              {#if value === style}<Icon name="check" size={16} />{/if}
            </span>
          </Card>
        {/each}
      </Grid>
    </div>
  </Scroller>
</Modal>

<style>
  .style-row, .caption { display: flex; align-items: center; justify-content: space-between; gap: var(--bb-space-2); }
  .style-row { margin-block-end: var(--bb-space-5); }
  .caption { padding: var(--bb-space-3) var(--bb-space-4); }
  :global(.songs-catalog) { --modal-wide-width: 72rem; }
  .catalog { container-type: inline-size; }
  .sample {
    display: block;
    block-size: clamp(13rem, 28cqi, 20rem);
    background-color: color-mix(in srgb, var(--bb-gray-4-dark) 55%, var(--bb-gray-5-dark));
    pointer-events: none;
  }
  .preview { color-scheme: light; display: block; inline-size: 100%; block-size: 100%; border: 0; }
</style>
