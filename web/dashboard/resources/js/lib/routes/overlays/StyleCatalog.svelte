<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { tick } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { POWERED_STYLES, SONG_STYLES, defaultPoweredConfig, defaultSongsConfig } from '@bagel/kit/overlays';
  import PickerOption from '@bagel/ui/svelte/PickerOption.svelte';
  import Badge from '@bagel/ui/svelte/Badge.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import Grid from '@bagel/ui/svelte/Grid.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import OverlayPreview from './OverlayPreview.svelte';
  import PreviewDialog from './PreviewDialog.svelte';

  import { layouts, mcsrConfig } from './mcsr';
  import type { StudioConfig } from './links';

  let { config, previewOrigin, onPick, compact = false, adding = false, busy = false, query = '', premium = false }: {
    config: StudioConfig;
    previewOrigin: string;
    onPick: (next: StudioConfig) => void;
    compact?: boolean;
    adding?: boolean;
    busy?: boolean;
    query?: string;
    premium?: boolean;
  } = $props();

  type Item = { description: string; config: StudioConfig; name: string; fresh: boolean };
  const ranked = $derived('kind' in config);
  const powered = $derived('directions' in config);
  const { t } = getI18n();
  const fresh = new Set<string>(['tide', 'flare', 'ink', 'echo', 'gallery', 'headline', 'wave', 'ticker']);
  let preview = $state<Item>();
  let open = $state(false);
  const action = $derived(t(adding ? 'overlays.addToLibrary' : 'overlays.changeStyle'));
  const family = $derived(ranked ? 'MCSR Ranked' : powered ? t('overlays.librarySupport') : 'Spotify');
  const groups = $derived(powered || ranked ? ['badge'] as const : ['cards', 'bars', 'editorial'] as const);
  function thumbnail(item: StudioConfig) {
    if ('kind' in item) return mcsrConfig(undefined, item.style);
    return 'directions' in item
      ? { ...defaultPoweredConfig(), style: item.style }
      : { ...defaultSongsConfig(), style: item.style };
  }

  function groupFor(style: StudioConfig['style']) {
    if (powered || ranked) return 'badge';
    if (['strip', 'stripwide', 'line', 'ticker'].includes(style ?? '')) return 'bars';
    if (['air', 'gallery', 'headline', 'wave'].includes(style ?? '')) return 'editorial';
    return 'cards';
  }
  const items = $derived.by((): Item[] => {
    const base = config;
    const needle = query.trim().toLowerCase();
    if ('kind' in base) {
      return layouts.map(style => ({
        config: mcsrConfig(base.settings, style), name: t('overlays.mcsr.' + style),
        description: t('overlays.mcsr.' + style + 'Info'), fresh: false
      })).filter(matches);
    }
    function matches(item: Item) {
      return (family + ' ' + item.name + ' ' + item.description).toLowerCase().includes(needle);
    }
    const options = 'directions' in base
      ? POWERED_STYLES.map(style => ({ ...base, style }))
      : SONG_STYLES.map(style => ({ ...base, style }));
    return options.map(config => ({
      config, description: t(`overlays.styleInfo.${config.style}`), name: t(`overlays.songStyleOption.${config.style}`), fresh: fresh.has(config.style)
    })).filter(matches);
  });
</script>

{#snippet newBadge()}
  <Badge tone="success">{t('overlays.libraryNew')}</Badge>
{/snippet}

{#if compact && items.length}
  <Stack gap={4}>
    {#each groups as group (group)}
      {@const choices = items.filter(item => groupFor(item.config.style) === group)}
      {#if choices.length}
        <div class="style-group">
          {#if group !== 'badge'}
            <Text as="p" size="xs" tone="muted" mono class="group-title">{t(`overlays.styleInfo.${group}`)}</Text>
          {/if}
          {#each choices as item (item.config.style)}
            <div class="choice">
              <PickerOption selected={(config.style ?? 'classic') === item.config.style} onclick={() => onPick(item.config)}>
                <span class="sample">
                  <OverlayPreview config={thumbnail(item.config)} name={item.name} {previewOrigin} {premium} mode="still" />
                </span>
                <span class="details">
                  <Text as="span" size="sm">{item.name}</Text>
                  <Text as="span" size="xs" tone="muted"><bb-fit mode="block">{item.description}</bb-fit></Text>
                </span>
              </PickerOption>
              <IconButton size="sm" label={t('overlays.libraryPreview') + ' · ' + item.name} aria-haspopup="dialog"
                onclick={() => { preview = item; open = true; }}><Icon name="expand" size={14} /></IconButton>
            </div>
          {/each}
        </div>
      {/if}
    {/each}
  </Stack>
{:else if items.length}
  <div>
    <Grid min="25rem" gap={5}>
      {#each items as item (item.config.style)}
        {@const current = !adding && (config.style ?? 'classic') === item.config.style}
        <div class="tile" data-style-option={item.config.style}>
          <Card as="button" type="button" hover flush selected={current} aria-haspopup="dialog"
            aria-label={t('overlays.libraryPreview') + ' · ' + item.name}
            onclick={() => { preview = item; open = true; }}>
            <OverlayPreview config={item.config} name={item.name} {previewOrigin} {premium} />
            {#if item.fresh}<span class="flag">{@render newBadge()}</span>{/if}
            <span class="zoom"><Icon name="expand" size={14} /></span>
            <span class="caption">
              <span class="name bb-fit-box"><Heading level={5} as="span"><bb-fit>{item.name}</bb-fit></Heading></span>
            </span>
          </Card>
          <div class="action">
            <Button size="sm" block done={current} disabled={busy} aria-current={current ? 'true' : undefined}
              aria-label={action + ' · ' + item.name} onclick={() => onPick(item.config)}>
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

{#if preview}
  {@const item = preview}
  <PreviewDialog bind:open name={item.name} config={item.config} {previewOrigin} {premium} badge={item.fresh ? newBadge : undefined}>
    <div class="footer">
      <div class="note"><Text as="p" size="sm" tone="muted">{ranked ? item.description : t(powered ? 'overlays.banner.line' : 'overlays.songsBanner.line')}</Text></div>
      <Button disabled={busy} onclick={() => { open = false; onPick(item.config); }}>
        <Icon name={adding ? 'plus' : 'check'} size={14} />
        {action}
      </Button>
    </div>
  </PreviewDialog>
{/if}

<style>
  .choice { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: center; }
  .sample { width: 44%; flex: none; }
  .details { display: grid; min-width: 0; flex: 1; gap: 2px; }
  .details > :global(:last-child) { height: 32px; line-height: 16px; overflow-wrap: anywhere; }
  .style-group { display: flex; flex-direction: column; gap: 4px; }
  .style-group :global(.group-title) { padding-inline: 8px; letter-spacing: 0.12em; text-transform: uppercase; }
  .tile {
    --action-width: min(11rem, 48%);
    --foot-height: 4.75rem;
    position: relative;
    min-inline-size: 0;
  }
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
    padding-inline: 4px calc(var(--action-width) + var(--bb-space-4) + var(--bb-space-3));
  }
  .name { display: block; min-inline-size: 0; white-space: nowrap; }
  .action {
    position: absolute;
    inset-inline-end: 4px;
    inset-block-end: calc((var(--foot-height) - 2rem) / 2);
    inline-size: var(--action-width);
  }
  .footer { display: flex; align-items: center; gap: var(--bb-space-3); }
  .footer { justify-content: space-between; flex-wrap: wrap; gap: var(--bb-space-3) var(--bb-space-5); }
  .note { flex: 1 1 18rem; min-inline-size: 0; }
  @media (prefers-reduced-motion: no-preference) {
    .zoom { transition: background-color var(--bb-dur-fast) ease, color var(--bb-dur-fast) ease; }
  }
</style>
