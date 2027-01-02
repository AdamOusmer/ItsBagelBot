<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { flip } from 'svelte/animate';
  import { SvelteSet } from 'svelte/reactivity';
  import { getI18n } from '@bagel/kit';
  import { prefersReducedMotion } from '@bagel/ui/lib/motion-query';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Checkbox from '@bagel/ui/svelte/Checkbox.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { waitLabeler } from '#lib/wait-label';
  import type { LineCommand, QueuePlayer } from '#lib/wire/playqueue';
  import type { LiveLine } from './live-line.svelte';
  import PlayerName from './PlayerName.svelte';

  let { live, random, locked, onBlock, onAsk }: {
    live: LiveLine;
    random: boolean;
    locked: boolean;
    onBlock: (players: QueuePlayer[]) => void;
    onAsk: (command: 'clear' | 'shuffle') => void;
  } = $props();

  const { t, locale } = getI18n();
  const number = new Intl.NumberFormat(locale);
  const place = new Intl.NumberFormat(locale, { minimumIntegerDigits: 2, useGrouping: false });
  const label = waitLabeler({ locale, justJoined: t('playQueue.justJoined') });
  const waiting = $derived(live.current.waiting);
  const total = $derived(live.current.total);
  const disabled = $derived(locked || live.busy);

  const selected = new SvelteSet<string>();
  const checked = $derived(waiting.filter((player) => selected.has(player.id)));
  const blockable = $derived(checked.filter((player) => !player.guest));
  let dragged = $state<string | null>(null);
  let target = $state<string | null>(null);

  $effect(() => {
    const present = new Set(waiting.map((player) => player.id));
    for (const id of selected) {
      if (!present.has(id)) selected.delete(id);
    }
  });

  const runChecked = (command: LineCommand, fields: Record<string, string> = {}) =>
    live.run(command, { ...fields, player: checked.map((player) => player.id) });

  const actions = $derived([
    { key: 'pick', text: t('playQueue.callSelected', { count: checked.length }), off: !checked.length, run: () => runChecked('pick') },
    { key: 'move', text: t('playQueue.toFront'), off: random || !checked.length, run: () => runChecked('move', { spot: '1' }) },
    { key: 'remove', text: t('playQueue.removeSelected', { count: checked.length }), off: !checked.length, run: () => runChecked('remove') },
    { key: 'block', text: t('playQueue.blockSelected', { count: blockable.length }), off: !blockable.length, run: () => onBlock(blockable) },
    { key: 'shuffle', text: t('playQueue.shuffle'), off: random || total < 2, run: () => onAsk('shuffle') }
  ]);

  function toggle(id: string, on: boolean) {
    if (on) selected.add(id);
    else selected.delete(id);
  }

  function waited(player: QueuePlayer): string {
    const seconds = Math.max(0, (live.now - player.joinedAt) / 1000);
    return seconds < 60 ? label(seconds) : t('playQueue.waited', { time: label(seconds) });
  }

  function estimate(player: QueuePlayer): string {
    if (player.wait === null) return '';
    return player.wait < 60 ? t('playQueue.playsNext') : t('playQueue.playsIn', { time: label(player.wait) });
  }

  const facts = (player: QueuePlayer) => [
    waited(player),
    player.games ? t('playQueue.games', { count: number.format(player.games) }) : '',
    player.boost ? t('playQueue.boost', { count: number.format(player.boost) }) : ''
  ].filter(Boolean).join(' · ');

  function drag(event: DragEvent, player: QueuePlayer) {
    dragged = player.id;
    event.dataTransfer?.setData('text/plain', player.name);
  }

  function over(event: DragEvent, player: QueuePlayer) {
    if (!dragged) return;
    event.preventDefault();
    target = player.id;
  }

  function drop(event: DragEvent, index: number) {
    event.preventDefault();
    const player = dragged;
    release();
    if (player && player !== waiting[index]?.id) void live.run('move', { player, spot: String(index + 1) });
  }

  function release() {
    dragged = null;
    target = null;
  }
</script>

<div class="upcoming">
  <div class="line-actions">
    {#each actions as action (action.key)}
      <Button block size="sm" variant="secondary" disabled={disabled || action.off} busy={live.running === action.key} onclick={action.run}>
        <bb-fit><span data-fit="">{action.text}</span></bb-fit>
      </Button>
    {/each}
    <Button block size="sm" variant="ghost" tone="danger" disabled={disabled || !total} onclick={() => onAsk('clear')}>
      <bb-fit><span data-fit="">{t('playQueue.clear')}</span></bb-fit>
    </Button>
  </div>
  {#if waiting.length}
    <ol class="line" aria-label={t('playQueue.inLine')}>
      {#each waiting as player, index (player.id)}
        <li
          animate:flip={{ duration: prefersReducedMotion() ? 0 : 260 }}
          class:dragged={dragged === player.id}
          class:target={target === player.id && dragged !== player.id}
          draggable={!random && !disabled}
          ondragstart={(event) => drag(event, player)}
          ondragover={(event) => over(event, player)}
          ondrop={(event) => drop(event, index)}
          ondragend={release}
        >
          <Checkbox
            checked={selected.has(player.id)}
            aria-label={t('playQueue.select', { position: index + 1, name: player.name })}
            onchange={(event) => toggle(player.id, event.currentTarget.checked)}
          >
            <span class="index" aria-hidden="true">{random ? '' : place.format(index + 1)}</span>
          </Checkbox>
          <PlayerName {player} />
          <span class="when">
            {#if player.wait !== null}<Text as="span" size="sm">{estimate(player)}</Text>{/if}
            <Text as="span" size="xs" tone="muted">{facts(player)}</Text>
          </span>
        </li>
      {/each}
    </ol>
    {#if total > waiting.length}
      <Text size="sm" tone="muted">{t('playQueue.shown', { shown: number.format(waiting.length), total: number.format(total) })}</Text>
    {/if}
  {:else}
    <Text size="sm" tone="muted">{t('playQueue.emptyTitle')}</Text>
  {/if}
</div>

<style>
  .upcoming { display: grid; grid-template-columns: minmax(0, 1fr); gap: 8px; min-width: 0; }
  .line-actions { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px; }
  .line { max-height: min(52vh, 36rem); overflow-y: auto; overscroll-behavior: contain; margin: 0; padding: 0; list-style: none; display: grid; }
  .line > li {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) minmax(80px, 35%);
    align-items: center;
    gap: 18px;
    padding-block: 16px;
    transition: opacity var(--bb-dur-fast) ease, background-color var(--bb-dur-fast) ease;
  }
  .line > li + li { border-top: var(--shell-rule); }
  .index { min-width: 2ch; color: var(--bb-muted); font: 500 13px var(--bb-font-mono); }
  .when { display: grid; gap: 4px; text-align: end; overflow-wrap: anywhere; }
  .dragged { opacity: 0.45; }
  .target { background: rgba(var(--bb-row-tint-rgb), 0.08); }
  @container (max-width: 560px) {
    .line-actions { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .line > li { gap: 4px 12px; grid-template-columns: auto minmax(0, 1fr); }
    .when { grid-column: 2; text-align: start; }
  }
</style>
