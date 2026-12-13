<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import { SONG_STYLES, songsPreviewUrl, type SongsConfig, type SongStyle } from '@bagel/kit/overlays';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import Chip from '@bagel/ui/svelte/Chip.svelte';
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
  let category = $state('all');
  let search = $state('');
  let preview = $state<Item>();
  let open = $state(false);
  const action = $derived(t(adding ? 'overlays.addToLibrary' : 'overlays.changeStyle'));
  const groups = $derived.by(() => {
    const songs: Item[] = SONG_STYLES.map(id => ({
      id, name: t(`overlays.songStyleOption.${id}`),
      url: songsPreviewUrl({ ...config, style: id }, previewOrigin) + '&studio=1'
    }));
    const sections = [{ id: 'songs', name: 'Spotify', description: t('overlays.songsBanner.line'), items: songs }];
    if (powered) {
      const name = t('overlays.banner.title');
      sections.push({ id: 'powered', name, description: t('overlays.banner.line'), items: [{ id: 'powered', name, url: powered }] });
    }
    return sections;
  });
  const results = $derived.by(() => {
    const query = search.trim().toLowerCase();
    return groups.filter(group => category === 'all' || group.id === category)
      .map(group => ({ ...group, items: group.items.filter(item => (group.name + ' ' + item.name).toLowerCase().includes(query)) }))
      .filter(group => group.items.length > 0);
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
      src={live || item.id === 'powered' ? item.url : item.url + '&catalog=1'}></iframe>
  </span>
{/snippet}

<Stack gap={6}>
  {#if adding}
    <div class="filters">
      <div class="categories" role="group" aria-label={t('nav.overlays')}>
        <Chip pressed={category === 'all'} onclick={() => category = 'all'}>{t('overlays.libraryAll')}</Chip>
        {#each groups as group}
          <Chip pressed={category === group.id} onclick={() => category = group.id}>{group.name}</Chip>
        {/each}
      </div>
      <SearchInput bind:value={search} placeholder={t('overlays.librarySearch')} aria-label={t('overlays.librarySearch')} />
    </div>
  {/if}
  {#each results as group (group.id)}
    <Stack as="section" gap={4} aria-label={group.name}>
      <Stack gap={1}>
        <Heading as="h2" level={4}>{group.name}</Heading>
        <Text size="sm" tone="muted">{group.description}</Text>
      </Stack>
      <Grid min="20rem" gap={5}>
        {#each group.items as item (item.id)}
          {@const current = !adding && config.style === item.id}
          <div class="tile" data-style-option={item.id}>
            <Card as="button" type="button" hover flush selected={current} aria-haspopup="dialog"
              aria-label={t('overlays.libraryPreview') + ' · ' + item.name} style="--bb-cursor: quiet"
              onclick={() => { preview = item; open = true; }}>
              {@render renderPreview(item, false)}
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
    </Stack>
  {:else}
    <Text tone="muted">{t('overlays.libraryEmpty')}</Text>
  {/each}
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
  .filters, .categories, .footer { display: flex; align-items: center; flex-wrap: wrap; gap: var(--bb-space-2); }
  .filters { justify-content: space-between; gap: var(--bb-space-4); }
  .footer { justify-content: flex-end; }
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
