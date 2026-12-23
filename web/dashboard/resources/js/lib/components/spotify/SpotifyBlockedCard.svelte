<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { getI18n } from '@bagel/kit';
  import BlockedViewers from '#lib/components/modules/BlockedViewers.svelte';
  import SettingsRow from '#lib/components/modules/SettingsRow.svelte';
  import AddForm from '#lib/components/shared/AddForm.svelte';
  import EntryList from '#lib/components/shared/EntryList.svelte';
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

  const isBlocked = (match: SongBlock) => blocklist.some((entry) => entry.k === match.k && entry.id === match.id);
  const blockOf = ({ k, id, n }: SongBlock): SongBlock => ({ k, id, n });
  const found = $derived((matches ?? []).map((match) => ({
    key: `${match.k}:${match.id}`,
    name: match.n,
    detail: match.detail,
    tag: kindLabel[match.k],
    action: t('spotify.rules.block'),
    disabled: isBlocked(match),
    onclick: () => onEdit({ action: 'block', entries: [blockOf(match)] })
  })));
  const blocked = $derived(blocklist.map((entry) => ({
    key: `${entry.k}:${entry.id}`,
    name: entry.n || entry.id,
    tag: kindLabel[entry.k],
    action: t('spotify.rules.unblock'),
    onclick: () => onEdit({ action: 'unblock', entries: [blockOf(entry)] })
  })));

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

  async function search() {
    searching = true;
    const params = new URLSearchParams({ kind, q: query.trim() });
    const { body } = await lookup<{ matches: SongMatch[] }>(`/songqueue/lookup?${params}`);
    searching = false;
    if (body) matches = body.matches;
    else toast('danger', t('spotify.rules.lookupFailed'));
  }

  async function ban(login: string): Promise<boolean> {
    const { status, body } = await lookup<{ viewer: BannedViewer }>(`/songqueue/viewer?${new URLSearchParams({ login })}`);
    if (body) onEdit({ action: 'ban', entries: [body.viewer] });
    else toast('danger', t(status === 404 ? 'spotify.rules.viewerMissing' : 'spotify.rules.viewerFailed'));
    return body !== null;
  }
</script>

<SettingsRow title={t('spotify.rules.songsTitle')} help={t('spotify.rules.songsHelp')}>
  <div class="body">
    <SegmentedControl even label={t('spotify.rules.kindLabel')} options={kinds} value={kind} onValueChange={pickKind} />
    <AddForm role="search" action={t('spotify.rules.search')} busy={searching} disabled={!query.trim()} submit={search}>
      <SearchInput fill bind:value={query} maxlength={200} aria-label={t('spotify.rules.searchLabel')} placeholder={t('spotify.rules.searchPlaceholder')} />
    </AddForm>
    {#if matches}
      <div class="results">
        <EntryList entries={found} label={t('spotify.rules.search')} empty={t('spotify.rules.noResults')} {busy} />
      </div>
    {/if}
    <EntryList entries={blocked} label={t('spotify.rules.songsTitle')} empty={t('spotify.rules.songsEmpty')} {busy} />
  </div>
</SettingsRow>

<BlockedViewers
  viewers={bannedViewers}
  {busy}
  labels={{
    title: t('spotify.rules.viewersTitle'),
    help: t('spotify.rules.viewersHelp'),
    name: t('spotify.rules.viewerLabel'),
    empty: t('spotify.rules.viewersEmpty'),
    add: t('spotify.rules.ban'),
    remove: t('spotify.rules.unban')
  }}
  onAdd={ban}
  onRemove={(viewer) => onEdit({ action: 'unban', entries: [viewer] })}
/>

<style>
  .body { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; }
  .results { padding-bottom: 16px; border-bottom: var(--shell-rule); }
</style>
