<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import { SONG_STYLES, songsPreviewUrl, type SongsConfig, type SongStyle } from '@bagel/kit/overlays';
  import { rovingFocus } from '@bagel/ui/svelte/actions';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import Grid from '@bagel/ui/svelte/Grid.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import '@bagel/ui/styles/elements/dot-canvas.css';

  let { config, previewOrigin, onPick, adding = false, busy = false }: {
    config: SongsConfig;
    previewOrigin: string;
    onPick: (style: SongStyle) => void;
    adding?: boolean;
    busy?: boolean;
  } = $props();
  const { t } = getI18n();
  const value = $derived(adding ? null : config.style);
</script>

<div class="catalog" use:rovingFocus={{ selector: 'button', orientation: 'both' }}>
  <Grid min="25rem" gap={4}>
    {#each SONG_STYLES as style (style)}
      <Card as="section" flush selected={value === style}
        data-style-option={style}>
        <span class="sample bb-dot-canvas" aria-hidden="true">
          <iframe class="preview" title={t(`overlays.songStyleOption.${style}`)} tabindex="-1" loading="lazy"
            sandbox="allow-scripts allow-same-origin" referrerpolicy="no-referrer"
            src={songsPreviewUrl({ ...config, style }, previewOrigin) + '&studio=1&catalog=1'}></iframe>
        </span>
        <span class="caption">
          <Heading level={6} as="span">{t(`overlays.songStyleOption.${style}`)}</Heading>
          <Button aria-current={value === style ? "true" : undefined} size="sm" variant="secondary" disabled={busy} onclick={() => onPick(style)}>
            <Icon name={value === style ? 'check' : adding ? 'plus' : 'chevron'} size={14} />
            {adding ? t('overlays.addToLibrary') : t('overlays.changeStyle')}
          </Button>
        </span>
      </Card>
    {/each}
  </Grid>
</div>

<style>
  .caption { display: flex; align-items: center; justify-content: space-between; gap: var(--bb-space-2); padding: var(--bb-space-3) var(--bb-space-4); }
  .catalog { container-type: inline-size; }
  .sample {
    display: block;
    block-size: clamp(13rem, 28cqi, 20rem);
    background-color: color-mix(in srgb, var(--bb-gray-4-dark) 55%, var(--bb-gray-5-dark));
    pointer-events: none;
  }
  .preview { color-scheme: light; display: block; inline-size: 100%; block-size: 100%; border: 0; }
</style>
