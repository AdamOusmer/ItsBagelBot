<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { getI18n } from '@bagel/kit/i18n/context';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import Skeleton from '@bagel/ui/svelte/Skeleton.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import type { LanesResult, LaneView } from '#lib/wire/lanes';
  import LaneRow from './LaneRow.svelte';
  import { groupLanes, laneKey } from './lane-view';

  let {
    result,
    rows,
    selectedId,
    controls,
    onSelect
  }: {
    result: LanesResult | null;
    rows: LaneView[];
    selectedId: string | null;
    controls: string;
    onSelect: (lane: LaneView, trigger: HTMLButtonElement) => void;
  } = $props();

  const { t, locale } = getI18n();
  const nf = new Intl.NumberFormat(locale);
  const groups = $derived(groupLanes(rows));
  const METRIC_TERMS = ['factPending', 'factInFlight', 'factRate', 'factDelivered', 'factRedelivered'] as const;
</script>

<DeckList plain
  style="container: lane-directory / inline-size;"
  role="region"
  aria-label={t('admin.lanes.listLabel')}
  aria-busy={result === null}
>
  <div class="directory">
    <div class="column-head" aria-hidden="true">
      <span></span>
      <span class="column-metrics">
        {#each METRIC_TERMS as term (term)}
          <span class="column-name"><bb-fit><span data-fit>{t(`admin.lanes.${term}`)}</span></bb-fit></span>
        {/each}
      </span>
      <span></span>
    </div>
    {#if result === null}
      <div role="status" aria-label={t('common.loading')}>
        <div class="stream-heading" aria-hidden="true">
          <Skeleton width="12ch" />
          <Skeleton width="min(15ch, 100%)" />
        </div>
        {#each Array(4) as _, index (index)}
          <LaneRow />
        {/each}
      </div>
    {:else if result.degraded && !result.lanes.length}
      <div class="directory-notice">
        <AlertBanner tone="warning" role="status">
          {t('admin.lanes.emptyDegraded')}
        </AlertBanner>
      </div>
    {:else if groups.length}
      {#each groups as group (group.stream)}
        <section class="stream">
          <CardHead variant="list" headingLevel={2} title={group.stream} count={group.lanes.length}>
            {#snippet actions()}
              <Text as="span" size="xs" tone={group.pending > 0 ? 'accent' : 'muted'} mono>
                {t('admin.lanes.groupPending', { pending: nf.format(group.pending) })}
              </Text>
            {/snippet}
          </CardHead>
          <ul class="bb-list" role="list" aria-label={group.stream}>
            {#each group.lanes as lane (laneKey(lane))}
              <li>
                <LaneRow
                  {lane}
                  selected={selectedId === laneKey(lane)}
                  {controls}
                  onselect={(trigger) => onSelect(lane, trigger)}
                />
              </li>
            {/each}
          </ul>
        </section>
      {/each}
    {:else if result.lanes.length}
      <EmptyState title={t('admin.lanes.emptyMatch')} body={t('admin.lanes.emptyMatchBody')} />
    {:else}
      <EmptyState title={t('admin.lanes.empty')} body={t('admin.lanes.emptyBody')} />
    {/if}
  </div>
</DeckList>

<style>
  .directory {
    --lane-row-size: 64px;
    min-block-size: calc(44px + 4 * var(--lane-row-size));
  }

  .directory-notice { padding: var(--bb-space-3); }

  .column-head {
    display: none;
    align-items: center;
    gap: var(--bb-space-3);
    padding-inline: var(--bb-space-4);
    padding-block-end: var(--bb-space-2);
    grid-template-columns: minmax(9rem, 1.3fr) minmax(0, 2.5fr) 9.75rem;
  }

  .column-metrics {
    display: grid;
    grid-template-columns: repeat(5, minmax(0, 1fr));
    gap: var(--bb-space-2);
  }

  .column-name {
    display: block;
    min-inline-size: 0;
    color: var(--bb-muted);
    font-size: var(--bb-text-xs);
  }

  .stream + .stream { margin-block-start: var(--bb-space-3); }

  .stream-heading {
    display: grid;
    align-items: center;
    padding-inline: var(--bb-space-4);
    border-block: 1px solid var(--bb-rule);
    gap: var(--bb-space-3);
    block-size: 44px;
    grid-template-columns: minmax(0, 1fr) minmax(0, 10rem);
  }

  @container lane-directory (width >= 54rem) {
    .column-head { display: grid; }
  }

  @container lane-directory (width < 54rem) {
    .directory { --lane-row-size: 104px; }
  }

  @container lane-directory (width < 28rem) {
    .directory { --lane-row-size: 144px; }
    .stream-heading { grid-template-columns: minmax(0, 1fr) minmax(0, 8rem); }
  }
</style>
