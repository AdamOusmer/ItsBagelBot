<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import ProgressBar from '@bagel/ui/svelte/ProgressBar.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { usesCount } from '@bagel/kit/uses';
  import type { CommandView } from '@bagel/kit/types';
  import type { AnsweredTonight } from '#lib/overview-live';

  const { t, locale } = getI18n();
  let { answered, top }: { answered: AnsweredTonight; top: CommandView[] } = $props();

  let period = $state('total');
  const choices = $derived([
    { value: 'total', label: t('stats.allTime') },
    { value: 'recent', label: t('overview.answeredTonight') }
  ]);
  const rows = $derived(period === 'recent' ? answered.commands :
    top.map(c => ({ name: '!' + c.name, count: usesCount(c) })));
  const peak = $derived(Math.max(1, ...rows.map(c => Number(c.count))));
</script>

<section aria-labelledby="ov-ans-h">
  <div class="ov-ans__head">
    <Heading level={6} as="h2" variant="title" id="ov-ans-h">{t('overview.topCommands')}</Heading>
    <TextLink href="/commands" variant="quiet">{t('overview.allCommands')}</TextLink>
  </div>
  <SegmentedControl plain options={choices} bind:value={period} label={t('overview.topCommands')} />
  {#if period === 'recent' && !answered.ok}
    <p class="ov-ans__note">{t('overview.answeredUnavailable')}</p>
  {:else if !rows.length}
    <p class="ov-ans__note">{period === 'recent' ? t('overview.answeredEmpty') : t('overview.issueNoCommands')}</p>
  {:else}
    <ol class="ov-ans__list">
      {#each rows as row (row.name)}
        <li class="ov-ans__row">
          <span class="ov-ans__name">{row.name}</span>
          <ProgressBar label={row.name} tone="warning" value={Number(row.count) / peak} aria-hidden="true" />
          <span class="ov-ans__count">{row.count.toLocaleString(locale)}</span>
        </li>
      {/each}
    </ol>
  {/if}
</section>
<style>
  .ov-ans__head {display:flex;align-items:center;justify-content:space-between;gap:12px;padding:12px 0 16px}
  .ov-ans__list {display:grid;grid-template-columns:fit-content(38%) 1fr auto;padding:0;list-style:none;margin:14px 0 0;column-gap:16px}
  .ov-ans__row {grid-column:1/-1;display:grid;grid-template-columns:subgrid;align-items:center;min-height:42px}
  .ov-ans__name {font: 500 14px/1.5 var(--bb-font-mono);overflow-wrap:anywhere}
  .ov-ans__count {font: 500 15px/1.5 var(--bb-font-body);text-align:right;font-variant-numeric:tabular-nums}
  .ov-ans__note {color:var(--bb-muted-light);font-size:14px}
</style>
