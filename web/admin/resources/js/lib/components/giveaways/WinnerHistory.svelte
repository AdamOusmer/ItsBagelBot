<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { SubmitFunction } from '$app/forms';
  import { getI18n } from '@bagel/kit/i18n/context';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import type { GiveawayWinnerWire } from '#lib/wire/giveaways';
  import WinnerRow from './WinnerRow.svelte';

  let { winners, busy, submit }: { winners: GiveawayWinnerWire[]; busy: boolean; submit: SubmitFunction } = $props();
  const { t } = getI18n();
</script>

<DeckList plain as="section">
  <CardHead variant="list" title={t('admin.giveaways.winnerHistory')} headingLevel={2} count={winners.length} />
  {#if winners.length === 0}
    <EmptyState title={t('admin.giveaways.noWinners')} />
  {:else}
    <ul class="bb-list">
      {#each winners as winner (winner.id)}
        <WinnerRow {winner} {busy} {submit} />
      {/each}
    </ul>
  {/if}
</DeckList>
