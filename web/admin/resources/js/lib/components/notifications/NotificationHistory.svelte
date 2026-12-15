<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconTile from '@bagel/ui/svelte/IconTile.svelte';
  import SkeletonStack from '@bagel/ui/svelte/SkeletonStack.svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import ManagementRow from '@bagel/ui/svelte/ManagementRow.svelte';
  import Pager from '@bagel/ui/svelte/Pager.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { NotificationWire } from '#lib/wire/notifications';
  import { LEVEL_LABEL, LEVEL_TONE, audienceOf, type HistoryResult } from './notification-compose';

  let { history, rows, page, filtered, selectedId, controls, onSelect }: {
    history?: HistoryResult;
    rows: NotificationWire[];
    page: number;
    filtered: boolean;
    selectedId?: number;
    controls: string;
    onSelect: (notification: NotificationWire) => void;
  } = $props();

  const { t, locale } = getI18n();
  const numberFormat = new Intl.NumberFormat(locale);
  const dateTime = new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' });
  const currentPage = $derived(history?.page ?? page);

  function pageHref(value: number): string {
    return value > 1 ? `/notifications?page=${value}` : '/notifications';
  }

  function rowMeta(row: NotificationWire): string {
    const audience = audienceOf(row);
    return t('admin.notifications.rowMeta', {
      audience: t(audience.key, audience.params),
      who: row.created_by_login,
      when: dateTime.format(new Date(row.created_at))
    });
  }
</script>

<DeckList plain class="notification-history">
  <CardHead variant="list" headingLevel={2} title={t('admin.notifications.listLabel')} count={history && !history.degraded ? rows.length : undefined} />
  <div aria-busy={!history}>
    {#if !history}
      <SkeletonStack rows={6} height="calc(var(--notification-row-height) - 10px)" />
    {:else if history.degraded}
      <AlertBanner class="history-alert">
        {t('admin.notifications.degraded')}
      </AlertBanner>
    {:else if rows.length}
      <ul class="bb-list" role="list">
        {#each rows as row (row.id)}
          <ManagementRow
            as="li"
            id={`notification-row-${row.id}`}
            class="history-row"
            selected={selectedId === row.id}
            expanded={selectedId === row.id}
            controls={selectedId === row.id ? controls : undefined}
            onSelect={() => onSelect(row)}
            title={row.title}
            meta={rowMeta(row)}
          >
            {#snippet leading()}
              <IconTile size="sm" picked={selectedId === row.id}>
                <Icon name={row.scope === 'direct' ? 'users' : 'bell'} size={16} />
              </IconTile>
            {/snippet}
            {#snippet marks()}
              <span class="severity">
                <Tag contain tone={LEVEL_TONE[row.level]}><bb-fit>{t(LEVEL_LABEL[row.level])}</bb-fit></Tag>
              </span>
            {/snippet}
          </ManagementRow>
        {/each}
      </ul>
    {:else}
      <EmptyState
        title={t(filtered ? 'admin.notifications.filterEmpty' : 'admin.notifications.empty')}
        body={t(filtered ? 'admin.notifications.filterEmptyBody' : 'admin.notifications.emptyBody')}
      />
    {/if}
  </div>

  <Pager
    label={t('admin.notifications.pagerLabel', { page: numberFormat.format(currentPage) })}
    prevHref={pageHref(currentPage - 1)}
    nextHref={pageHref(currentPage + 1)}
    hasPrev={!!history && currentPage > 1}
    hasNext={history?.hasMore ?? false}
    prevLabel={t('admin.notifications.pagerPrev')}
    nextLabel={t('admin.notifications.pagerNext')}
    fixed
    fit
  />
</DeckList>

<style>
  :global(.notification-history) {
    --notification-row-height: 3.75rem;
  }

  :global(.notification-history .history-row) {
    min-block-size: var(--notification-row-height);
  }

  :global(.notification-history .history-alert) {
    margin: var(--bb-space-3);
  }

  .severity {
    text-align: end;
    inline-size: 6.5rem;
  }
</style>
