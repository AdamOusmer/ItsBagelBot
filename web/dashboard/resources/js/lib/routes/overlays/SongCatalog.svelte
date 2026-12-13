<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import { SONG_STYLES, songsPreviewUrl, type SongsConfig, type SongStyle } from '@bagel/kit/overlays';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import Grid from '@bagel/ui/svelte/Grid.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';
  import Modal from '@bagel/ui/svelte/Modal.svelte';
  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';

  let { config, previewOrigin, onPick, adding = false, busy = false, powered, onAddPowered }: {
    config: SongsConfig;
    previewOrigin: string;
    onPick: (style: SongStyle) => void;
    adding?: boolean;
    busy?: boolean;
    powered?: string;
    onAddPowered?: () => void;
  } = $props();

  type Item = { id: SongStyle | 'powered'; name: string; url: string };
  const { t } = getI18n();
  const fresh = new Set<SongStyle>(['stripwide', 'pulse', 'poster', 'air', 'line', 'halo', 'fluid']);
  let search = $state('');
  let preview = $state<Item>();
  let open = $state(false);
  const action = $derived(t(adding ? 'overlays.addToLibrary' : 'overlays.changeStyle'));
  const items = $derived.by((): Item[] => {
    if (powered) return [{ id: 'powered', name: t('overlays.banner.title'), url: powered }];
    const query = search.trim().toLowerCase();
    return SONG_STYLES.map(id => ({
      id, name: t(`overlays.songStyleOption.${id}`),
      url: songsPreviewUrl({ ...config, style: id }, previewOrigin) + '&studio=1'
    })).filter(item => ('spotify ' + item.name).toLowerCase().includes(query));
  });

  function choose(item: Item) {
    if (item.id === 'powered') onAddPowered?.();
    else onPick(item.id);
  }
</script>

{#snippet renderPreview(item: Item, live: boolean)}
  <span class="stage" class:live aria-hidden="true">
    <iframe class="frame" title={item.name} tabindex="-1" loading={live ? 'eager' : 'lazy'}
      sandbox="allow-scripts allow-same-origin" referrerpolicy="no-referrer"
      src={live ? item.url : item.url + '&catalog=1'}></iframe>
  </span>
{/snippet}

<Stack gap={4}>
  <div class="filters">
    <Text tone="muted">{t(powered ? 'overlays.banner.line' : 'overlays.songsBanner.line')}</Text>
    {#if adding && !powered}
      <SearchInput bind:value={search} placeholder={t('overlays.librarySearch')} aria-label={t('overlays.librarySearch')} />
    {/if}
  </div>
  {#if items.length}
    <div class:single={powered}>
      <Grid min="22rem" gap={5}>
        {#each items as item (item.id)}
          {@const current = !adding && config.style === item.id}
          <div class="tile" data-style-option={item.id}>
            <Card as="button" type="button" hover flush selected={current} aria-haspopup="dialog"
              aria-label={t('overlays.libraryPreview') + ' · ' + item.name} style="--bb-cursor: quiet"
              onclick={() => { preview = item; open = true; }}>
              {@render renderPreview(item, false)}
              {#if item.id !== 'powered' && fresh.has(item.id)}
                <span class="new"><Tag tone="success">{t('overlays.libraryNew')}</Tag></span>
              {/if}
              <span class="expand"><Icon name="expand" size={15} /></span>
              <span class="caption"><Heading level={6} as="span"><bb-fit>{item.name}</bb-fit></Heading></span>
            </Card>
            <div class="action">
              <Button size="sm" variant="secondary" disabled={busy} aria-current={current ? 'true' : undefined}
                aria-label={action + ' · ' + item.name} onclick={() => choose(item)}>
                <Icon name={current ? 'check' : adding ? 'plus' : 'chevron'} size={14} />
                <bb-fit>{action}</bb-fit>
              </Button>
            </div>
          </div>
        {/each}
      </Grid>
    </div>
  {:else}
    <Text tone="muted">{t('overlays.libraryEmpty')}</Text>
  {/if}
</Stack>

<Modal bind:open class="bb-modal--wide library-preview" label={preview?.name ?? t('overlays.libraryPreview')}>
  {#if preview && open}
    {@const item = preview}
    <Stack gap={4}>
      <CardHead title={item.name}>
        {#snippet actions()}
          <IconButton label={t('common.cancel')} onclick={() => open = false}><Icon name="x" size={16} /></IconButton>
        {/snippet}
      </CardHead>
      {@render renderPreview(item, true)}
      <div class="footer">
        <Button disabled={busy} onclick={() => choose(item)}>{action}</Button>
      </div>
    </Stack>
  {/if}
</Modal>

<style>
  .filters, .footer { display: flex; align-items: center; flex-wrap: wrap; gap: var(--bb-space-2); }
  .filters { justify-content: space-between; gap: var(--bb-space-4); }
  .footer { justify-content: flex-end; }
  .new { position: absolute; inset: 12px auto auto 12px; }
  .single { max-inline-size: 36rem; }
  .tile { position: relative; min-inline-size: 0; }
  .stage {
    display: grid;
    place-items: center;
    height: clamp(12rem, 15vw, 17rem);
    overflow: hidden;
    pointer-events: none;
    background:
      radial-gradient(ellipse at 4% 0%, var(--bb-glow-tan), transparent 68%),
      radial-gradient(ellipse at 97% 100%, var(--bb-glow-green), transparent 72%), var(--bb-bg-0);
  }
  .tile:nth-child(even) .stage { background-size: 140% 120%; background-position: right bottom; }
  .frame { color-scheme: light; display: block; inline-size: 92%; block-size: 90%; border: 0; }
  .expand { position: absolute; inset-block-start: 12px; inset-inline-end: 12px; color: var(--bb-muted); }
  .tile:hover .expand { color: var(--bb-paper); }
  .caption { display: flex; align-items: center; block-size: 4rem; padding-inline: var(--bb-space-4) 51%; }
  .action { position: absolute; inset-inline-end: var(--bb-space-3); inset-block-end: 1rem; max-width: 49%; }
  :global(.library-preview) { --modal-wide-width: 60rem; }
  @media (max-width: 640px) {
    .filters { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--bb-space-3); }
  }
  .live { height: min(52dvh, 48vw); min-height: 10rem; border-radius: var(--bb-radius-md); }
</style>
