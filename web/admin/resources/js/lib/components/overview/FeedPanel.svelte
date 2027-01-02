<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import StatRow from '@bagel/ui/svelte/StatRow.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { formatCounterValue } from '@bagel/kit/validation';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { FeedBoard } from '#lib/wire/overview';

  let { board, ok }: { board: FeedBoard; ok: boolean } = $props();

  const { t, locale } = getI18n();

  const count = (raw: string) => formatCounterValue(raw, locale);
</script>

<section aria-labelledby="overview-feed">
  <CardHead title={t('admin.overview.feedTitle')} headingLevel={2} headingId="overview-feed" variant="list" />

  {#if !ok}
    <EmptyState title={t('admin.overview.feedUnavailable')} />
  {:else}
    <StatRow
      bare
      stats={[{
        label: t('admin.overview.feedTotal'),
        value: count(board.total),
        note: t('admin.overview.feedRanked', { count: count(board.ranked) })
      }]}
    />
    {#if board.entries.length}
      <ol>
        {#each board.entries as entry, i (entry.id)}
          <li>
            <Text as="span" size="sm" tone="muted">{i + 1}</Text>
            <Text as="span" size="sm" truncate>{entry.name || t('admin.overview.feedUnnamed')}</Text>
            <Text as="span" size="sm" tone="muted">{count(entry.count)}</Text>
          </li>
        {/each}
      </ol>
    {:else}
      <EmptyState title={t('admin.overview.feedEmpty')} />
    {/if}
  {/if}
</section>

<style>
  ol {
    margin: var(--bb-space-4) 0 0;
    padding: 0;
    list-style: none;
    font-variant-numeric: tabular-nums;
  }
  li {
    display: grid;
    grid-template-columns: 1.5rem minmax(0, 1fr) auto;
    align-items: center;
    gap: var(--bb-space-2);
    min-block-size: 40px;
  }
</style>
