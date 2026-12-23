<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import Bolota from '@bagel/ui/svelte/Bolota.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Label from '@bagel/ui/svelte/Label.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import type { IconName } from '@bagel/ui/lib/icons';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { momentFace, type ActivityFeed, type ActivityKind } from '#lib/overview-live';

  const { t, locale } = getI18n();

  let { feed, now, stale = false }: { feed: ActivityFeed; now: number; stale?: boolean } = $props();

  const KIND_LABEL: Record<ActivityKind, string> = {
    command: 'overview.kindCommand',
    timer: 'overview.kindTimer',
    reward: 'overview.kindReward',
    loyalty: 'overview.kindLoyalty',
    event: 'overview.kindEvent',
    queue: 'overview.kindQueue'
  };

  const symbols: Record<ActivityKind, IconName> = {
    command: 'commands', timer: 'clock', reward: 'start',
    loyalty: 'coins', event: 'users', queue: 'music'
  };

  const footer = $derived.by(() => {
    const parts: string[] = [];
    if (feed.medianMs !== null) parts.push(t('overview.feedMedian', { ms: feed.medianMs }));
    parts.push(
      feed.dropped > 0
        ? t('overview.feedDropped', { n: feed.dropped })
        : t('overview.feedNothingDropped')
    );
    return parts.join(' · ');
  });
</script>

<Card as="section" flush aria-labelledby="ov-log-h">
  <div class="ov-log__head">
    <Heading level={6} as="h2" variant="title" id="ov-log-h">{t('overview.botJustDid')}</Heading>
    {#if feed.ok && feed.rows.length}
      {#if stale}
        <Tag tone="quiet" mark="hollow">{t('overview.feedReconnecting')}</Tag>

      {/if}
    {/if}
  </div>


  {#if !feed.ok}
    <div class="ov-log__empty"><Text size="sm" tone="muted">{t('overview.feedUnavailable')}</Text></div>
  {:else if !feed.rows.length}
    <div class="ov-log__empty">
      <span aria-hidden="true"><Bolota name="sesame_742" size={58} palette="tan" expression="curious" active gate cycle={false} /></span>
      <Text size="sm" tone="muted">{t('overview.feedEmpty')}</Text>
    </div>
  {:else}
    <ul class="ov-log__list" class:ov-log__list--stale={stale}>
      {#each feed.rows as row (row.id)}
        <li class="ov-log__row">
          <span class="ov-log__kind" role="img" aria-label={t(KIND_LABEL[row.kind])} title={t(KIND_LABEL[row.kind])}>
            <Icon name={symbols[row.kind]} size={17} />
          </span>
          <span class="ov-log__text" title={row.meta}>{row.text}</span>
          <span class="ov-log__time">{momentFace(row.at, now, locale)}</span>
        </li>
      {/each}
    </ul>
    <div class="ov-log__foot">
      <Label as="span">{footer}</Label>
    </div>
  {/if}
</Card>

<style>
  .ov-log__head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 12px 0 16px;
  }
  .ov-log__list {
    max-height: 280px;
    overflow:auto;
    scrollbar-width:thin;
    list-style: none;
    margin: 0;
    padding: 0;
    transition: opacity var(--bb-dur-fast) var(--bb-ease-out-expo);
  }
  .ov-log__list--stale {
    opacity: 0.55;
  }
  .ov-log__row {
    display:flex;
    align-items:center;
    gap:14px;
    padding:10px 0;
    min-height:56px;
  }
  .ov-log__kind {
    flex:none;
    display:grid;
    place-items:center;
    width:34px;
    height:34px;
    border-radius:var(--bb-radius-pill);
    color:var(--bb-tan-light);
    background:rgba(var(--bb-tan-rgb),.085);
  }
  .ov-log__text {
    flex:1;
    font: 450 14px/1.45 var(--bb-font-body);
    overflow-wrap:anywhere;
  }
  .ov-log__time {
    flex:none;
    color:var(--bb-muted);
    font: 400 13px/1.4 var(--bb-font-body);
    font-variant-numeric:tabular-nums;
    margin-right:8px;
  }
  .ov-log__foot {padding:14px 0}
  .ov-log__empty {padding:16px 0}
  @media(max-width:600px){
    .ov-log__row {gap:10px}
    .ov-log__time {margin-right:0}
  }
</style>
