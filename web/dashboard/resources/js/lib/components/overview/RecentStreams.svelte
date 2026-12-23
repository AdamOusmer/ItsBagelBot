<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import Table from '@bagel/ui/svelte/Table.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { streamLength, streamStart, type StreamRecord } from '#lib/overview-live';

  const { t, locale } = getI18n();

  let { streams }: { streams: StreamRecord[] } = $props();

  const SHOWN = 6;
  const PHONE_COLS = 3;
  const cols = ['colStream', 'colLength', 'colMessages', 'colAnswered', 'colRewards', 'colPoints'] as const;
</script>

<section class="ov-recent">
  <CardHead variant="list" title={t('overview.recentStreams')} headingLevel={2} />
  <Table label={t('overview.recentStreams')} compact>
    <thead><tr>
      {#each cols as col, i (col)}<th scope="col" class:r={i > 0} class:wide={i >= PHONE_COLS}><bb-fit><span data-fit="">{t(`overview.${col}`)}</span></bb-fit></th>{/each}
    </tr></thead>
    <tbody>
      {#each streams.slice(0, SHOWN) as stream (stream.startedAt)}
        <tr>
          <td><time datetime={stream.startedAt}>{streamStart(stream, locale)}</time></td>
          <td class="r">{streamLength(stream)}</td>
          <td class="r">{stream.messages.toLocaleString(locale)}</td>
          <td class="r wide">{stream.answered.toLocaleString(locale)}</td>
          <td class="r wide">{stream.redemptions.toLocaleString(locale)}</td>
          <td class="r wide">{stream.points.toLocaleString(locale)}</td>
        </tr>
      {/each}
    </tbody>
  </Table>
</section>

<style>
  .ov-recent {
    display: grid;
    gap: 12px;
    min-width: 0;
    margin-bottom: var(--overview-space);
    font-variant-numeric: tabular-nums;
    container-type: inline-size;
  }
  @container (max-width: 620px) {
    .wide { display: none; }
  }
</style>
