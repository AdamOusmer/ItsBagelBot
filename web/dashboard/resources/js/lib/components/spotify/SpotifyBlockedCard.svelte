<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { getI18n } from '@bagel/kit';
  import type { BannedViewer, SongBlock, SongBlockKind, SongListEdit, SongMatch } from '#lib/wire/songqueue';

  let {
    blocklist,
    bannedViewers,
    busy,
    onEdit
  }: {
    blocklist: SongBlock[];
    bannedViewers: BannedViewer[];
    busy: boolean;
    onEdit: (edit: SongListEdit) => void;
  } = $props();

  const { t } = getI18n();

  const kindLabel = $derived<Record<SongBlockKind, string>>({
    track: t('spotify.rules.kindTrack'),
    artist: t('spotify.rules.kindArtist'),
    album: t('spotify.rules.kindAlbum')
  });
  const kinds = $derived((['track', 'artist', 'album'] as const).map((value) => ({ value, label: kindLabel[value] })));

  let kind = $state<string>('track');
  let query = $state('');
  let searching = $state(false);
  let matches = $state<SongMatch[] | null>(null);
  let login = $state('');
  let resolving = $state(false);

  const isBlocked = (match: SongBlock) => blocklist.some((entry) => entry.k === match.k && entry.id === match.id);
  const blockOf = ({ k, id, n }: SongBlock): SongBlock => ({ k, id, n });

  async function lookup<T>(path: string): Promise<{ status: number; body: T | null }> {
    try {
      const res = await fetch(path, { headers: { accept: 'application/json' } });
      return { status: res.status, body: res.ok ? ((await res.json()) as T) : null };
    } catch {
      return { status: 0, body: null };
    }
  }

  function pickKind(value: string) {
    kind = value;
    matches = null;
  }

  async function search(event: SubmitEvent) {
    event.preventDefault();
    if (searching || !query.trim()) return;
    searching = true;
    const params = new URLSearchParams({ kind, q: query.trim() });
    const { body } = await lookup<{ matches: SongMatch[] }>(`/songqueue/lookup?${params}`);
    searching = false;
    if (body) matches = body.matches;
    else toast('danger', t('spotify.rules.lookupFailed'));
  }

  async function ban(event: SubmitEvent) {
    event.preventDefault();
    if (resolving || !login.trim()) return;
    resolving = true;
    const { status, body } = await lookup<{ viewer: BannedViewer }>(`/songqueue/viewer?${new URLSearchParams({ login })}`);
    resolving = false;
    if (body) {
      login = '';
      onEdit({ action: 'ban', entries: [body.viewer] });
      return;
    }
    toast('danger', t(status === 404 ? 'spotify.rules.viewerMissing' : 'spotify.rules.viewerFailed'));
  }
</script>

{#snippet entryRow(row: { name: string; detail?: string; tag?: string; action: string; disabled?: boolean; onclick: () => void })}
  <li class="row">
    <span class="who">
      <Text as="span" size="sm">{row.name}</Text>
      {#if row.detail}<Text as="span" size="xs" tone="muted">{row.detail}</Text>{/if}
    </span>
    {#if row.tag}<Tag tone="quiet" contain><bb-fit><span data-fit="">{row.tag}</span></bb-fit></Tag>{/if}
    <span class="act">
      <Button block variant="secondary" size="sm" type="button" disabled={busy || row.disabled} aria-label={`${row.action}: ${row.name}`} onclick={row.onclick}>
        <bb-fit><span data-fit="">{row.action}</span></bb-fit>
      </Button>
    </span>
  </li>
{/snippet}

<section class="lists">
  <div class="head">
    <Heading level={5} as="h2">{t('spotify.rules.songsTitle')}</Heading>
    <Text size="sm" tone="muted">{t('spotify.rules.songsHelp')}</Text>
  </div>
  <div class="body">
    <SegmentedControl even label={t('spotify.rules.kindLabel')} options={kinds} value={kind} onValueChange={pickKind} />
    <form class="add" role="search" onsubmit={search}>
      <SearchInput fill bind:value={query} maxlength={200} aria-label={t('spotify.rules.searchLabel')} placeholder={t('spotify.rules.searchPlaceholder')} />
      <Button block variant="secondary" type="submit" busy={searching} disabled={!query.trim()}>
        <bb-fit><span data-fit="">{t('spotify.rules.search')}</span></bb-fit>
      </Button>
    </form>
    {#if matches}
      <ul class="rows results" aria-label={t('spotify.rules.search')}>
        {#each matches as match (`${match.k}:${match.id}`)}
          {@render entryRow({
            name: match.n,
            detail: match.detail,
            tag: kindLabel[match.k],
            action: t('spotify.rules.block'),
            disabled: isBlocked(match),
            onclick: () => onEdit({ action: 'block', entries: [blockOf(match)] })
          })}
        {:else}
          <li><Text size="sm" tone="muted">{t('spotify.rules.noResults')}</Text></li>
        {/each}
      </ul>
    {/if}
    <ul class="rows" aria-label={t('spotify.rules.songsTitle')}>
      {#each blocklist as entry (`${entry.k}:${entry.id}`)}
        {@render entryRow({
          name: entry.n || entry.id,
          tag: kindLabel[entry.k],
          action: t('spotify.rules.unblock'),
          onclick: () => onEdit({ action: 'unblock', entries: [blockOf(entry)] })
        })}
      {:else}
        <li><Text size="sm" tone="muted">{t('spotify.rules.songsEmpty')}</Text></li>
      {/each}
    </ul>
  </div>
</section>

<section class="lists">
  <div class="head">
    <Heading level={5} as="h2">{t('spotify.rules.viewersTitle')}</Heading>
    <Text size="sm" tone="muted">{t('spotify.rules.viewersHelp')}</Text>
  </div>
  <div class="body">
    <form class="add" onsubmit={ban}>
      <Input fill bind:value={login} maxlength={26} autocomplete="off" aria-label={t('spotify.rules.viewerLabel')} placeholder={t('spotify.rules.viewerLabel')} />
      <Button block variant="secondary" type="submit" busy={resolving} disabled={busy || !login.trim()}>
        <bb-fit><span data-fit="">{t('spotify.rules.ban')}</span></bb-fit>
      </Button>
    </form>
    <ul class="rows" aria-label={t('spotify.rules.viewersTitle')}>
      {#each bannedViewers as viewer (viewer.id)}
        {@render entryRow({
          name: viewer.n || viewer.id,
          action: t('spotify.rules.unban'),
          onclick: () => onEdit({ action: 'unban', entries: [{ id: viewer.id, n: viewer.n }] })
        })}
      {:else}
        <li><Text size="sm" tone="muted">{t('spotify.rules.viewersEmpty')}</Text></li>
      {/each}
    </ul>
  </div>
</section>

<style>
  .lists {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 2fr);
    column-gap: var(--song-gap);
    row-gap: 24px;
    align-items: start;
  }
  .lists + .lists { margin-top: 28px; padding-top: 28px; border-top: var(--song-rule); }
  .head { display: grid; gap: 8px; }
  .body { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; }
  .add { display: grid; grid-template-columns: minmax(0, 1fr) 8rem; gap: 8px; align-items: center; }
  .rows { list-style: none; margin: 0; padding: 0; display: grid; max-height: 24rem; overflow-y: auto; overscroll-behavior: contain; }
  .results { padding-bottom: 16px; border-bottom: var(--song-rule); }
  .row { display: flex; align-items: center; gap: 12px; padding-block: 8px; }
  .who { flex: 1; min-width: 0; display: grid; gap: 2px; overflow-wrap: anywhere; }
  .act { flex: 0 0 7rem; }
  @container (max-width: 900px) {
    .lists { grid-template-columns: minmax(0, 1fr); }
  }
</style>
