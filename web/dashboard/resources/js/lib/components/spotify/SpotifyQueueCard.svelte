<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { SvelteSet } from 'svelte/reactivity';
  import Checkbox from '@bagel/ui/svelte/Checkbox.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ProgressBar from '@bagel/ui/svelte/ProgressBar.svelte';
  import RecordArt from '@bagel/ui/drawings/RecordArt.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { getI18n } from '@bagel/kit';
  import type { BannedViewer, QueueRow, QueueView, SongBlock, SongListEdit } from '#lib/wire/songqueue';
  import { spotifyTrackHref } from '#lib/songqueue-snapshot';

  const TICK_MS = 1000;

  let {
    queue,
    updatedAt,
    refreshing = false,
    skipping = false,
    srEnabled,
    redeemEnabled,
    onRefresh,
    onSkip,
    onRemove,
    onEdit,
    editing,
    onEnableSr
  }: {
    queue: QueueView | null;
    updatedAt: number;
    refreshing?: boolean;
    skipping?: boolean;
    srEnabled: boolean;
    redeemEnabled: boolean;
    onRefresh: () => void;
    onSkip: () => void;
    onRemove: (requests: string[]) => void;
    onEdit: (edit: SongListEdit) => void;
    editing: boolean;
    onEnableSr: () => void;
  } = $props();

  const { t, locale } = getI18n();

  let now = $state(Date.now());
  $effect(() => {
    const id = setInterval(() => (now = Date.now()), TICK_MS);
    return () => clearInterval(id);
  });

  const updatedLabel = $derived.by(() => {
    const seconds = Math.max(0, Math.floor((now - updatedAt) / 1000));
    const rtf = new Intl.RelativeTimeFormat(locale, { numeric: 'auto' });
    const when =
      seconds < 60
        ? rtf.format(-Math.floor(seconds / 5) * 5, 'second')
        : rtf.format(-Math.floor(seconds / 60), 'minute');
    return t('spotify.queue.updated', { when });
  });

  const secondsFormat = $derived(new Intl.NumberFormat(locale, { minimumIntegerDigits: 2, useGrouping: false }));
  const clock = (ms: number) => {
    const total = Math.floor(ms / 1000);
    return `${Math.floor(total / 60)}:${secondsFormat.format(total % 60)}`;
  };
  const progressLabel = $derived.by(() => {
    const progress = queue?.progress;
    if (!progress) return null;
    const drift = progress.playing ? Math.max(0, now - updatedAt) : 0;
    const position = Math.min(progress.positionMs + drift, progress.durationMs);
    const elapsed = clock(position);
    const duration = clock(progress.durationMs);
    return { fraction: position / progress.durationMs, text: `${elapsed} / ${duration}`, aria: t('spotify.queue.progressLabel', { elapsed, duration }) };
  });

  const selected = new SvelteSet<string>();
  const upRows = $derived(queue?.up ?? []);
  const requests = $derived(upRows.filter((row) => row.delivery === 'waiting' || row.delivery === 'review').map((row) => row.requestId));
  const status = $derived({
    waiting: t('spotify.queue.waiting'),
    checking: t('spotify.queue.checking'),
    review: t('spotify.queue.review'),
    sent: t('spotify.queue.sent'),
    '': ''
  });
  const checked = $derived(requests.filter((id) => selected.has(id)));

  const songBlocks = (rows: QueueRow[]): SongBlock[] => [
    ...new Map(rows.filter((row) => row.tid).map((row) => [row.tid, { k: 'track' as const, id: row.tid, n: row.title }])).values()
  ];
  const checkedRows = $derived(upRows.filter((row) => checked.includes(row.requestId)));
  const checkedSongs = $derived(songBlocks(checkedRows));
  const checkedViewers = $derived<BannedViewer[]>([
    ...new Map(checkedRows.filter((row) => row.requesterId).map((row) => [row.requesterId, { id: row.requesterId, n: row.requester }])).values()
  ]);
  const currentSong = $derived(queue?.current ? songBlocks([queue.current]) : []);

  $effect(() => {
    const eligible = new Set(requests);
    for (const id of selected) {
      if (!eligible.has(id)) selected.delete(id);
    }
  });

  function toggle(id: string, on: boolean) {
    if (on) selected.add(id);
    else selected.delete(id);
  }

  const emptyBody = $derived(
    srEnabled && redeemEnabled
      ? t('spotify.queue.emptyBoth')
      : srEnabled
        ? t('spotify.queue.emptySr')
        : redeemEnabled
          ? t('spotify.queue.emptyRedeem')
          : t('spotify.queue.emptyOff')
  );
  const isEmpty = $derived(!queue?.current && upRows.length === 0);
</script>

{#snippet track(row: { tid: string; title: string; artists: string; requester: string; delivery: QueueView['up'][number]['delivery'] })}
  {@const href = spotifyTrackHref(row.tid)}
  <span class="identity">
    {#if href}
      <a class="queue-link" {href} target="_blank" rel="noopener noreferrer">{row.title}</a>
    {:else}
      <span>{row.title}</span>
    {/if}
    {#if row.artists}<Text as="span" size="sm" tone="muted">{row.artists}</Text>{/if}
  </span>
  <span class="requester">
    {#if row.requester}<Text as="span" size="sm" tone="muted">{t('spotify.queue.askedBy')}</Text> {row.requester}{/if}
    {#if row.delivery}
      <span class="delivery"><bb-fit><span data-fit="">{status[row.delivery]}</span></bb-fit></span>
    {/if}
  </span>
{/snippet}

<section class="player" aria-label={t('spotify.queue.title')}>
  <div class="queue-head">
    <Heading level={5} as="h2">{t('spotify.queue.title')}</Heading>
    <img class="queue-source" src="/spotify/spotify-logo-white.svg" alt="Spotify" width="88" height="24" />
    <span class="queue-stamp" role="status"><Text as="span" size="xs" tone="muted">{refreshing ? t('spotify.queue.refreshing') : updatedLabel}</Text></span>
    <Button variant="ghost" type="button" busy={refreshing} onclick={onRefresh}>{t('spotify.queue.refresh')}</Button>
  </div>
  <div class="lineup" class:split={queue?.current && upRows.length > 0}>
    {#if queue?.current}
      <div class="queue-now">
        <div class="art"><RecordArt /></div>
        <div class="details">
          <Text as="span" size="sm" tone="muted">{t('spotify.queue.now')}</Text>
          {@render track(queue.current)}
          {#if progressLabel}
            <ProgressBar size="sm" tone="success" style="background:var(--bb-elev-2)" label={progressLabel.aria} value={progressLabel.fraction} />
          {/if}
          <div class="transport">
            <Button size="sm" variant="secondary" type="button" busy={skipping} onclick={onSkip}>{t('spotify.queue.skip')}</Button>
            <Button size="sm" variant="ghost" type="button" disabled={editing || !currentSong.length} onclick={() => onEdit({ action: 'block', entries: currentSong })}>{t('spotify.rules.blockCurrent')}</Button>
            {#if progressLabel}<Text as="span" size="xs" mono tone="muted">{progressLabel.text}</Text>{/if}
          </div>
        </div>
      </div>
    {/if}
    {#if upRows.length}
      <div class="upcoming">
        <div class="request-actions">
          <Button block size="sm" variant="secondary" disabled={!checked.length || skipping} onclick={() => onRemove(checked)}>
            <bb-fit><span data-fit="">{t('spotify.queue.removeSelected', { count: checked.length })}</span></bb-fit>
          </Button>
          <Button block size="sm" variant="ghost" tone="danger" disabled={!requests.length || skipping} onclick={() => onRemove(requests)}>
            <bb-fit><span data-fit="">{t('spotify.queue.clearAll')}</span></bb-fit>
          </Button>
          <Button block size="sm" variant="secondary" disabled={!checkedSongs.length || editing} onclick={() => onEdit({ action: 'block', entries: checkedSongs })}>
            <bb-fit><span data-fit="">{t('spotify.rules.blockSelected', { count: checkedSongs.length })}</span></bb-fit>
          </Button>
          <Button block size="sm" variant="secondary" disabled={!checkedViewers.length || editing} onclick={() => onEdit({ action: 'ban', entries: checkedViewers })}>
            <bb-fit><span data-fit="">{t('spotify.rules.banSelected', { count: checkedViewers.length })}</span></bb-fit>
          </Button>
        </div>
        <ol class="queue-list">
          {#each upRows as row, i (row.requestId)}
            <li class="song">
              <Checkbox
                disabled={row.delivery !== 'waiting' && row.delivery !== 'review'}
                checked={checked.includes(row.requestId)}
                aria-label={t('spotify.queue.select', { position: i + 1, title: row.title })}
                onchange={(event) => toggle(row.requestId, event.currentTarget.checked)}
              >
                <span class="index" aria-hidden="true">{secondsFormat.format(i + 1)}</span>
              </Checkbox>
              {@render track(row)}
            </li>
          {/each}
        </ol>
      </div>
    {:else if isEmpty}
      <div class="empty">
        <div class="art"><RecordArt /></div>
        <EmptyState title={t('spotify.queue.empty')} body={emptyBody}>
          {#if !srEnabled && !redeemEnabled}
            <Button variant="secondary" type="button" onclick={onEnableSr}>{t('spotify.queue.enableSr')}</Button>
          {/if}
        </EmptyState>
      </div>
    {/if}
  </div>
</section>

<style>
  .player { container-type: inline-size; min-width: 0; }
  .queue-head, .transport, .empty { display: flex; align-items: center; gap: 14px; flex-wrap: wrap; }
  .queue-source { width: 88px; height: 24px; }
  .queue-stamp { margin-left: auto; }
  .lineup { display: grid; margin-top: 22px; gap: 28px; align-items: center; overflow-wrap: anywhere; }
  .split { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: var(--shell-gap); }
  .queue-now { display: grid; grid-template-columns: auto minmax(0, 1fr); gap: 22px; align-items: center; }
  .details { display: grid; gap: 10px; max-width: 440px; }
  .identity { display: grid; gap: 4px; font: 600 15px/1.35 var(--bb-font-body); }
  .details .identity { font: 500 clamp(22px, 2.3cqw, 30px)/1.16 var(--bb-font-display); }
  .queue-link { color: inherit; text-decoration: underline transparent; text-underline-offset: 3px; }
  .queue-link:hover, .queue-link:focus-visible { text-decoration-color: currentColor; }
  .requester { min-width: 0; overflow-wrap: anywhere; font-size: 14px; }
  .delivery { display: block; color: var(--bb-muted); font-size: 12px; }
  .transport { font-variant-numeric: tabular-nums; gap: 12px; }
  .upcoming { min-width: 0; }
  .request-actions { display: grid; grid-template-columns: minmax(0, 3fr) minmax(0, 2fr); gap: 8px; }
  .queue-list { max-height: min(52vh, 36rem); overflow-y: auto; overscroll-behavior: contain; margin: 0; padding: 0; list-style: none; display: grid; }
  .song { display: grid; grid-template-columns: auto minmax(0, 1fr) minmax(80px, 35%); align-items: center; gap: 18px; padding-block: 16px; }
  .song + .song { border-top: var(--shell-rule); }
  .song .requester { text-align: end; }
  .index { color: var(--bb-muted); font: 500 13px var(--bb-font-mono); }
  .empty { justify-content: center; }
  @container (max-width: 930px) {
    .split { grid-template-columns: minmax(0, 1fr); gap: 18px; }
  }
  @container (max-width: 560px) {
    .queue-now { gap: 14px; }
    .art { zoom: .58; }
    .queue-head { display: grid; grid-template-columns: 1fr auto; gap: 8px; }
    .queue-stamp { margin: 0; }
    .song { gap: 4px 12px; grid-template-columns: auto minmax(0, 1fr); }
    .song .requester { grid-column: 2; text-align: start; }
    .transport { gap: 6px; }
  }
</style>
