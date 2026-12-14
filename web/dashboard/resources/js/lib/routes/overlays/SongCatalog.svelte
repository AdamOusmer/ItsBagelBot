<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import { SONG_STYLES, songsPreviewUrl, type SongsConfig, type SongStyle } from '@bagel/kit/overlays';
  import Badge from '@bagel/ui/svelte/Badge.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import Grid from '@bagel/ui/svelte/Grid.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';
  import Modal from '@bagel/ui/svelte/Modal.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { previewFrame } from '#lib/preview-frame';

  let { config, previewOrigin, onPick, adding = false, busy = false, query = '', powered, onAddPowered }: {
    config: SongsConfig;
    previewOrigin: string;
    onPick: (style: SongStyle) => void;
    adding?: boolean;
    busy?: boolean;
    query?: string;
    powered?: string;
    onAddPowered?: () => void;
  } = $props();

  type Item = { id: SongStyle | 'powered'; name: string; url: string; fresh: boolean };
  const { t } = getI18n();
  const fresh = new Set<SongStyle>(['gallery', 'headline', 'wave', 'ticker']);
  let preview = $state<Item>();
  let open = $state(false);
  const action = $derived(t(adding ? 'overlays.addToLibrary' : 'overlays.changeStyle'));
  const family = $derived(powered ? t('overlays.librarySupport') : 'Spotify');
  const items = $derived.by((): Item[] => {
    if (powered) return [{ id: 'powered', name: t('overlays.banner.title'), url: powered, fresh: false }];
    const needle = query.trim().toLowerCase();
    return SONG_STYLES.map(id => ({
      id, name: t(`overlays.songStyleOption.${id}`), fresh: fresh.has(id),
      url: songsPreviewUrl({ ...config, style: id }, previewOrigin) + '&studio=1'
    })).filter(item => ('spotify ' + item.name).toLowerCase().includes(needle));
  });

  function choose(item: Item) {
    if (item.id === 'powered') onAddPowered?.();
    else onPick(item.id);
  }
</script>

{#snippet renderPreview(item: Item, live: boolean)}
  <span class="stage" class:live aria-hidden="true">
    {#if live}
      <iframe class="frame" title={item.name} tabindex="-1"
        sandbox="allow-scripts allow-same-origin" referrerpolicy="no-referrer" src={item.url}></iframe>
    {:else}
      <iframe class="frame" title={item.name} tabindex="-1"
        sandbox="allow-scripts allow-same-origin" referrerpolicy="no-referrer" use:previewFrame={item.url}></iframe>
    {/if}
  </span>
{/snippet}

{#snippet newBadge()}
  <Badge shape="pill" tone="success">{t('overlays.libraryNew')}</Badge>
{/snippet}

{#if items.length}
  <div class:solo={!!powered}>
    <Grid min="25rem" gap={5}>
      {#each items as item (item.id)}
        {@const current = !adding && config.style === item.id}
        <div class="tile" data-style-option={item.id}>
          <Card as="button" type="button" hover flush selected={current} aria-haspopup="dialog"
            aria-label={t('overlays.libraryPreview') + ' · ' + item.name} style="--bb-cursor: quiet"
            onclick={() => { preview = item; open = true; }}>
            {@render renderPreview(item, false)}
            {#if item.fresh}<span class="flag">{@render newBadge()}</span>{/if}
            <span class="zoom"><Icon name="expand" size={14} /></span>
            <span class="caption">
              <Heading variant="label" level={6} as="span">{family}</Heading>
              <span class="name bb-fit-box"><Heading level={5} as="span"><bb-fit>{item.name}</bb-fit></Heading></span>
            </span>
          </Card>
          <div class="action">
            <Button size="sm" block done={current} disabled={busy} aria-current={current ? 'true' : undefined}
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
  <EmptyState title={t('overlays.libraryEmpty')} />
{/if}

<Modal bind:open class="bb-modal--wide library-preview" label={preview?.name ?? t('overlays.libraryPreview')}>
  {#if preview && open}
    {@const item = preview}
    <Stack gap={4}>
      <CardHead title={item.name}>
        {#snippet actions()}
          <span class="head-tools">
            {#if item.fresh}{@render newBadge()}{/if}
            <IconButton label={t('common.cancel')} onclick={() => open = false}><Icon name="x" size={16} /></IconButton>
          </span>
        {/snippet}
      </CardHead>
      {@render renderPreview(item, true)}
      <div class="footer">
        <div class="note"><Text as="p" size="sm" tone="muted">{t(powered ? 'overlays.banner.line' : 'overlays.songsBanner.line')}</Text></div>
        <Button disabled={busy} onclick={() => choose(item)}>
          <Icon name={adding ? 'plus' : 'check'} size={14} />
          {action}
        </Button>
      </div>
    </Stack>
  {/if}
</Modal>

<style>
  .tile {
    --action-width: min(11rem, 48%);
    --foot-height: 4.75rem;
    position: relative;
    min-inline-size: 0;
  }
  .stage {
    position: relative;
    display: block;
    inline-size: 100%;
    aspect-ratio: 16 / 9;
    max-block-size: 21rem;
    overflow: hidden;
    pointer-events: none;
    background:
      radial-gradient(ellipse at 4% 0%, var(--bb-glow-tan), transparent 68%),
      radial-gradient(ellipse at 97% 100%, var(--bb-glow-green), transparent 72%), var(--bb-bg-0);
  }
  .tile:nth-child(even) .stage { background-size: 140% 120%; background-position: right bottom; }
  .solo .stage { aspect-ratio: auto; max-block-size: none; block-size: clamp(16rem, 44dvh, 28rem); }
  .live {
    aspect-ratio: auto;
    max-block-size: none;
    block-size: min(58dvh, 46vw);
    min-block-size: 11rem;
    border-radius: var(--bb-radius-md);
  }
  .frame { position: absolute; inset: 0; inline-size: 100%; block-size: 100%; border: 0; color-scheme: light; }
  .flag, .zoom { position: absolute; inset-block-start: var(--bb-space-3); }
  .flag {
    --badge-bg: color-mix(in srgb, var(--bb-bg-0) 80%, var(--bb-green-glow));
    --badge-pill-size: 11px;
    inset-inline-start: var(--bb-space-3);
    display: flex;
  }
  .zoom {
    inset-inline-end: var(--bb-space-3);
    display: grid;
    place-items: center;
    inline-size: 2rem;
    block-size: 2rem;
    border-radius: var(--bb-radius-sm);
    background: color-mix(in srgb, var(--bb-bg-0) 70%, transparent);
    color: var(--bb-muted-light);
  }
  .tile:hover .zoom, .tile:focus-within .zoom { background: var(--bb-elev-2); color: var(--bb-white); }
  .caption {
    display: grid;
    align-content: center;
    gap: var(--bb-space-1);
    block-size: var(--foot-height);
    padding-inline: var(--bb-space-5) calc(var(--action-width) + var(--bb-space-4) + var(--bb-space-3));
  }
  .name { display: block; min-inline-size: 0; white-space: nowrap; }
  .action {
    position: absolute;
    inset-inline-end: var(--bb-space-4);
    inset-block-end: calc((var(--foot-height) - 2rem) / 2);
    inline-size: var(--action-width);
  }
  .head-tools, .footer { display: flex; align-items: center; gap: var(--bb-space-3); }
  .footer { justify-content: space-between; flex-wrap: wrap; gap: var(--bb-space-3) var(--bb-space-5); }
  .note { flex: 1 1 18rem; min-inline-size: 0; }
  :global(.library-preview) { --modal-wide-width: 64rem; }
  @media (prefers-reduced-motion: no-preference) {
    .zoom { transition: background-color var(--bb-dur-fast) ease, color var(--bb-dur-fast) ease; }
  }
</style>
