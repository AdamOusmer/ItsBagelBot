<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import type { StudioConfig } from './links';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import PickerPanel from '@bagel/ui/svelte/PickerPanel.svelte';
  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import StyleCatalog from './StyleCatalog.svelte';

  let { config, previewOrigin, premium = false, onBrowse, onPick }: {
    config: StudioConfig;
    premium?: boolean;
    previewOrigin: string;
    onBrowse?: () => Promise<void>;
    onPick: (next: StudioConfig) => void;
  } = $props();
  const value = $derived(config.style ?? 'classic');
  const { t } = getI18n();
  let open = $state(false);

  function choose(next: StudioConfig) {
    open = false;
    query = '';
    if (next.style !== value) onPick(next);
  }
  let anchor = $state<HTMLElement>();
  let query = $state('');
</script>

<span bind:this={anchor}>
  <Button variant="secondary" size="sm" pressed={open} aria-haspopup="dialog" aria-expanded={open}
    aria-label={t('overlays.changeStyle') + ' · ' + t(`overlays.songStyleOption.${value}`)}
    onclick={() => { query = ''; open = !open; }}>
    <Icon name="modules" size={15} />
    {t(`overlays.songStyleOption.${value}`)}
    <Icon name="chevron" size={12} />
  </Button>
</span>
<PickerPanel bind:open {anchor} label={t('overlays.songCatalog')} placement="below" width={280} maxHeight={520} onOpenChange={() => query = ''}>
  <div class="styles">
    <Stack gap={3}>
      <SearchInput fill bind:value={query} placeholder={t('overlays.librarySearch')} aria-label={t('overlays.librarySearch')} />
      <Scroller maxHeight="min(42dvh, 21rem)">
        <StyleCatalog compact {query} {config} {premium} {previewOrigin} onPick={choose} />
      </Scroller>
      {#if onBrowse}
        <Button block size="sm" variant="secondary" onclick={onBrowse}>{t('overlays.songBrowse')}</Button>
      {/if}
    </Stack>
  </div>
</PickerPanel>

<style>
  .styles { padding: var(--bb-space-3); }
</style>
