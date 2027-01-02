<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { getI18n } from '@bagel/kit';
  import StreamScene from '@bagel/ui/drawings/StreamScene.svelte';
  import { stream } from '@bagel/ui/drawings/stream.ts';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import type { LiveLine } from './live-line.svelte';
  import PlayerName from './PlayerName.svelte';

  let { live, random, locked }: { live: LiveLine; random: boolean; locked: boolean } = $props();

  const { t } = getI18n();
  const playing = $derived(live.current.playing);
  const disabled = $derived(locked || live.busy);
</script>

{#snippet text(label: string)}<bb-fit><span data-fit="">{label}</span></bb-fit>{/snippet}

<div class="now">
  <div class="art"><StreamScene art={stream.queue} /></div>
  <div class="details">
    <Text as="span" size="sm" tone="muted">{t('playQueue.playingNow')}</Text>
    {#if playing.length}
      <ul class="players" aria-label={t('playQueue.playingNow')}>
        {#each playing as player (player.id)}
          <li>
            <PlayerName {player} large />
            <Button block size="sm" variant="ghost" {disabled} aria-label={`${t('common.done')}: ${player.name}`} onclick={() => live.run('remove', { player: player.id })}>
              {@render text(t('common.done'))}
            </Button>
          </li>
        {/each}
      </ul>
    {:else}
      <span class="nobody">{t('playQueue.nobodyPlaying')}</span>
    {/if}
    <div class="transport">
      <Button block size="sm" disabled={disabled || !live.current.total} busy={live.running === 'next'} onclick={() => live.run('next')}>
        {@render text(t(random ? 'playQueue.drawNext' : 'playQueue.callNext'))}
      </Button>
      <Button block size="sm" variant="secondary" disabled={disabled || !live.current.total || !playing.length} busy={live.running === 'rotate'} title={t('playQueue.rotateHint')} onclick={() => live.run('rotate')}>
        {@render text(t('playQueue.rotate'))}
      </Button>
    </div>
  </div>
</div>

<style>
  .now { display: grid; grid-template-columns: auto minmax(0, 1fr); gap: 22px; align-items: start; }
  .art { width: 156px; }
  .details { display: grid; gap: 14px; }
  .players { list-style: none; margin: 0 0 0 -13px; padding: 0 0 0 13px; display: grid; gap: 12px; max-height: min(52vh, 36rem); overflow-y: auto; overscroll-behavior: contain; }
  .players li { display: grid; grid-template-columns: minmax(0, 1fr) 5.5rem; gap: 12px; align-items: center; }
  .nobody { font: 500 clamp(20px, 2cqw, 26px)/1.16 var(--bb-font-display); }
  .transport { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; width: min(100%, 340px); }
  @container (max-width: 560px) {
    .now { gap: 14px; }
    .art { width: 90px; }
    .transport { grid-template-columns: minmax(0, 1fr); }
  }
</style>
