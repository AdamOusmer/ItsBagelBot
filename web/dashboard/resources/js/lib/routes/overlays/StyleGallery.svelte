<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import type { StudioConfig } from './links';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import { MediaQuery } from 'svelte/reactivity';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';

  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import StyleCatalog from './StyleCatalog.svelte';

  let { close, config, previewOrigin, premium = false, onBrowse, onPick }: {
    close: () => void;
    config: StudioConfig;
    premium?: boolean;
    previewOrigin: string;
    onBrowse?: () => Promise<void>;
    onPick: (next: StudioConfig) => void;
  } = $props();
  const { t } = getI18n();
  let query = $state('');
  const sheet = new MediaQuery('(max-width: 1279px)');

  function choose(next: StudioConfig) {
    onPick(next);
    if (sheet.current) close();
  }
</script>

<div class="drawer">
  <div class="drawer-head">
    <div class="row">
      <Heading level={6} as="h2">{t('overlays.songCatalog')}</Heading>
      <IconButton label={t('common.done')} size="sm" onclick={close}><Icon name="x" size={14} /></IconButton>
    </div>
    <SearchInput fill bind:value={query} placeholder={t('overlays.librarySearch')} aria-label={t('overlays.librarySearch')} />
  </div>
  <Scroller class="drawer-scroll" data-lenis-prevent>
    <StyleCatalog compact {query} {config} {premium} {previewOrigin} onPick={choose} />
  </Scroller>
  {#if onBrowse}
    <div class="browse"><Button block size="sm" variant="secondary" onclick={onBrowse}>{t('overlays.songBrowse')}</Button></div>
  {/if}
</div>

<style>
  .drawer { display: flex; flex-direction: column; height: 100%; min-height: 0; }
  .drawer-head { display: grid; gap: 10px; padding: 14px 14px 10px; }
  .row { display: flex; align-items: center; justify-content: space-between; }
  .drawer :global(.drawer-scroll) { flex: 1; min-height: 0; padding: 4px 10px 14px; }
  .browse { padding: 10px; }
</style>
