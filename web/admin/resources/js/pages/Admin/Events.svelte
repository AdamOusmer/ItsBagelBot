<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import '@bagel/ui/styles/elements/feed.css';
  import { onMount } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { StatusTone } from '@bagel/kit/status-tone';
  import { reconnectNotice, reopeningEventSource } from '@bagel/kit/visible-stream';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Cluster from '@bagel/ui/svelte/Cluster.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import Label from '@bagel/ui/svelte/Label.svelte';
  import ListToolbar from '@bagel/ui/svelte/ListToolbar.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import SkeletonStack from '@bagel/ui/svelte/SkeletonStack.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import StatusDot from '@bagel/ui/svelte/StatusDot.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import FilterTabs from '#lib/components/FilterTabs.svelte';
  import { renumberFeed } from '#lib/event-feed';
  import type { FeedEvent } from '#lib/wire/events';

  type EventTone = FeedEvent['tone'];
  type Connection = 'connecting' | 'live' | 'reconnecting' | 'unavailable';

  const { locale, t } = getI18n();
  const dateFormat = new Intl.DateTimeFormat(locale, { dateStyle: 'long' });
  const timeFormat = new Intl.DateTimeFormat(locale, { timeStyle: 'medium' });
  const numberFormat = new Intl.NumberFormat(locale);
  const sourceOrder = new Intl.Collator(locale);

  const CAP = 500;
  const ALL_SOURCES = '*';
  const DENSITY_KEY = 'admin.events.density';
  const TONE_DOT: Record<EventTone, StatusTone> = {
    up: 'success',
    down: 'danger',
    neutral: 'neutral'
  };
  const STATUS = {
    connecting: { label: 'admin.events.connecting', tone: 'warning' },
    live: { label: 'admin.events.streaming', tone: 'success' },
    reconnecting: { label: 'admin.events.reconnecting', tone: 'warning' },
    unavailable: { label: 'admin.events.unavailable', tone: 'danger' },
    paused: { label: 'admin.events.paused', tone: 'neutral' }
  } as const;
  const TONE_LABEL = {
    all: 'admin.events.toneAll',
    up: 'admin.events.toneUp',
    down: 'admin.events.toneDown',
    neutral: 'admin.events.toneNeutral'
  } as const;
  const densityOptions = $derived([
    { value: 'compact', label: t('admin.events.compact') },
    { value: 'detailed', label: t('admin.events.detailed') }
  ]);

  let conn = $state<Connection>('connecting');
  let events = $state.raw<FeedEvent[]>([]);
  let pending = $state.raw<FeedEvent[]>([]);
  let hasHistory = $state(false);
  let liveAfter = $state(0);
  let paused = $state(false);
  let away = $state(false);
  let tone = $state('all');
  let source = $state(ALL_SOURCES);
  let search = $state('');
  let density = $state('detailed');

  let generationId = '';
  let clearedThrough = 0;
  let newest: FeedEvent | undefined;
  let listTop = $state<HTMLDivElement>();

  const notice = reconnectNotice((shown) => {
    if (shown && conn !== 'unavailable') conn = 'reconnecting';
  });

  const status = $derived(STATUS[paused && conn === 'live' ? 'paused' : conn]);
  const statusLabel = $derived(t(status.label));
  const unavailable = $derived(conn === 'unavailable');
  const queuedLabel = $derived(t('admin.events.pauseLabelBuffered', { n: numberFormat.format(pending.length) }));
  const resumeLabel = $derived(pending.length ? queuedLabel : t('admin.events.resumeLabel'));
  const pauseLabel = $derived(paused ? resumeLabel : t('admin.events.pauseLabel'));
  const showNew = $derived(away && !paused && pending.length > 0);
  const newLabel = $derived(t('admin.events.newEvents', { n: numberFormat.format(pending.length) }));
  const loaded = $derived(mergeEvents(events, pending));

  const toneOptions = $derived.by(() => {
    const counts = { all: loaded.length, up: 0, down: 0, neutral: 0 };
    for (const event of loaded) counts[event.tone]++;
    return (Object.keys(TONE_LABEL) as (keyof typeof TONE_LABEL)[]).map((value) => ({
      value,
      label: t(TONE_LABEL[value]),
      count: numberFormat.format(counts[value])
    }));
  });

  const sourceOptions = $derived.by(() => {
    const counts = new Map<string, number>();
    if (source !== ALL_SOURCES) counts.set(source, 0);
    for (const event of loaded) {
      const group = sourceOf(event);
      counts.set(group, (counts.get(group) ?? 0) + 1);
    }
    return [
      { value: ALL_SOURCES, label: `${t('admin.events.sourceAll')} (${numberFormat.format(loaded.length)})` },
      ...[...counts.keys()].sort(sourceOrder.compare).map((group) => ({
        value: group, label: `${group} (${numberFormat.format(counts.get(group) ?? 0)})`
      }))
    ];
  });

  const rows = $derived.by(() => {
    const query = search.trim().toLocaleLowerCase(locale);
    let previousDay = '';
    let previousLive = false;
    return events.filter((event) => matches(event, query)).map((event) => {
      const at = new Date(event.at);
      const day = dateFormat.format(at);
      const live = event.id > liveAfter;
      const row = {
        event,
        day,
        time: timeFormat.format(at),
        shard: sourceOf(event),
        name: event.label.split('.').slice(1).join(' ') || event.label,
        dateDivider: previousDay !== day,
        liveDivider: previousLive && !live,
        live
      };
      previousDay = day;
      previousLive = live;
      return row;
    });
  });

  function sourceOf(event: FeedEvent): string {
    return event.label.split('.', 1)[0];
  }

  function matches(event: FeedEvent, query: string): boolean {
    const matchesTone = tone === 'all' || event.tone === tone;
    const matchesSource = source === ALL_SOURCES || sourceOf(event) === source;
    return matchesTone && matchesSource &&
      [event.label, event.subject, event.payload].some((text) => text.toLocaleLowerCase(locale).includes(query));
  }

  function mergeEvents(existing: FeedEvent[], incoming: FeedEvent[]): FeedEvent[] {
    if (!incoming.length) return existing;
    const byId = new Map(existing.map((event) => [event.id, event]));
    for (const event of incoming) byId.set(event.id, event);
    return [...byId.values()].sort((a, b) => b.id - a.id).slice(0, CAP);
  }

  function receive(incoming: FeedEvent[]) {
    const known = new Set([...events, ...pending].map((event) => event.id));
    const fresh = incoming.filter((event) => event.id > clearedThrough && !known.has(event.id));
    if (!fresh.length) return;
    if (paused || away) {
      pending = mergeEvents(pending, fresh);
      return;
    }
    events = mergeEvents(events, fresh);
  }

  function receiveHistory(incoming: FeedEvent[], generation: string) {
    conn = 'live';
    notice.restored();
    if (hasHistory && generationId !== generation) {
      ({ events, pending, liveAfter, clearedThrough } = renumberFeed({ events, pending, liveAfter }, newest, incoming));
    }
    generationId = generation;
    newest = incoming[0] ?? newest;
    if (hasHistory) {
      receive(incoming);
      return;
    }
    liveAfter = incoming[0]?.id ?? 0;
    events = mergeEvents([], incoming);
    hasHistory = true;
    scrollToLatest();
  }

  function parseMessage<T>(message: MessageEvent<string>): T | undefined {
    try {
      return JSON.parse(message.data) as T;
    } catch (error) {
      console.warn('Invalid event feed message', error);
    }
  }

  function receiveEvent(message: MessageEvent<string>) {
    const event = parseMessage<FeedEvent>(message);
    if (!event) return;
    conn = 'live';
    newest = event;
    receive([event]);
  }

  onMount(() => {
    density = localStorage.getItem(DENSITY_KEY) === 'compact' ? 'compact' : 'detailed';
    const observer = new IntersectionObserver(trackTop);
    if (listTop) observer.observe(listTop);
    const stop = reopeningEventSource(() => {
      const stream = new EventSource('/events/stream');
      stream.onerror = notice.lost;
      stream.addEventListener('history', (message: MessageEvent<string>) => {
        const history = parseMessage<FeedEvent[]>(message);
        if (history) receiveHistory(history, message.lastEventId);
      });
      stream.addEventListener('feed', receiveEvent);
      stream.addEventListener('unavailable', () => (conn = 'unavailable'));
      return stream;
    });
    return () => {
      observer.disconnect();
      notice.restored();
      stop();
    };
  });

  function flushPending() {
    if (paused || away || !pending.length) return;
    events = mergeEvents(events, pending);
    pending = [];
  }

  function scrollToLatest() {
    if (away) listTop?.scrollIntoView({ block: 'start' });
    away = false;
    flushPending();
  }

  function trackTop([entry]: IntersectionObserverEntry[]) {
    away = !entry.isIntersecting && entry.boundingClientRect.top < 0;
    flushPending();
  }

  function togglePause() {
    paused = !paused;
    flushPending();
  }

  function clearFeed() {
    clearedThrough = Math.max(clearedThrough, events[0]?.id ?? 0, pending[0]?.id ?? 0);
    events = [];
    pending = [];
    scrollToLatest();
  }

  function saveDensity(value: string) {
    localStorage.setItem(DENSITY_KEY, value);
  }
</script>

{#snippet liveDivider()}
  <li class="feed-divider feed-divider-live">
    <Label as="span">{t('admin.events.liveBegan')}</Label>
  </li>
{/snippet}

<section class="screen active">
  <PageHead compact description={t('admin.events.description')}>
    {t('admin.events.titlePre')}<em>{t('admin.events.titleEm')}</em>
    {#snippet trailing()}
      <Cluster gap={2}>
        <Tag status bare tone={status.tone} aria-describedby={unavailable ? 'feed-outage' : undefined}>
          <span class="feed-status"><bb-fit>{statusLabel}</bb-fit></span>
        </Tag>
        <Button variant="ghost" onclick={clearFeed} disabled={!loaded.length}>
          <span class="clear-label"><bb-fit>{t('admin.events.clear')}</bb-fit></span>
        </Button>
        <Button variant="secondary" pressed={paused} onclick={togglePause}>
          <Icon name={paused ? 'play' : 'clock'} size={14} />
          <span class="pause-label"><bb-fit>{pauseLabel}</bb-fit></span>
        </Button>
      </Cluster>
    {/snippet}
  </PageHead>

  <ListToolbar>
    {#snippet searchField()}
      <SearchInput
        fill
        bind:value={search}
        placeholder={t('admin.events.searchPlaceholder')}
        aria-label={t('admin.events.searchPlaceholder')}
      />
    {/snippet}
    {#snippet filters()}
      <Select fill
        options={sourceOptions}
        bind:value={source}
        label={t('admin.events.sourceFilter')}
        aria-label={t('admin.events.sourceFilter')}
      />
      <Select fill
        options={densityOptions}
        bind:value={density}
        label={t('admin.events.densityLabel')}
        aria-label={t('admin.events.densityLabel')}
        onchange={({ currentTarget }) => saveDensity(currentTarget.value)}
      />
    {/snippet}
    <div class="feed-tabs">
      <FilterTabs
        options={toneOptions}
        value={tone}
        label={t('admin.events.toneFilter')}
        countWidth="3ch"
        onValueChange={(value) => (tone = value === tone ? 'all' : value)}
      />
      <span class="new-action" class:shown={showNew} aria-hidden={!showNew}>
        <Button variant="secondary" disabled={!showNew} onclick={scrollToLatest}>
          <span class="new-label"><bb-fit>{newLabel}</bb-fit></span>
        </Button>
      </span>
    </div>
  </ListToolbar>

  <Stack gap={4}>
    <div id="feed-outage" class="feed-reason" class:shown={unavailable} aria-hidden={!unavailable}>
      <bb-fit>{t('admin.events.unavailableBody')}</bb-fit>
    </div>

    <div class="list-top" bind:this={listTop}></div>
    <div aria-busy={!hasHistory && conn === 'connecting'}>
      {#if !hasHistory && conn === 'connecting'}
        <SkeletonStack rows={8} height={density === 'compact' ? '2.25rem' : '3.5rem'} />
      {:else if !rows.length}
        <EmptyState
          title={events.length ? t('admin.events.emptyMatch') : statusLabel}
          body={events.length || unavailable ? undefined : t('admin.events.idleBody')}
        />
      {:else}
        <ul class="bb-feed" role="list" aria-label={t('admin.events.listLabel')}>
          {#each rows as row (row.event.id)}
            {#if row.liveDivider}{@render liveDivider()}{/if}
            {#if row.dateDivider}
              <li class="feed-divider"><Label as="span">{row.day}</Label></li>
            {/if}
            <li class="bb-feed__row event-row" class:compact={density === 'compact'}>
              <span class="feed-dot" aria-label={t(TONE_LABEL[row.event.tone])} role="img">
                <StatusDot flat tone={TONE_DOT[row.event.tone]} />
              </span>
              <time class="event-time" datetime={row.event.at}>{row.time}</time>
              <span class="bb-feed__body">
                <span class="bb-feed__title">
                  <span class="event-name">
                    {row.name}
                    <Text as="span" size="xs" tone="muted" mono>{row.shard}</Text>
                  </span>
                </span>
                {#if density === 'detailed' && row.event.payload}
                  <span class="feed-payload">
                    <Text as="span" size="xs" tone="muted" mono>{row.event.payload}</Text>
                  </span>
                {/if}
              </span>
            </li>
          {/each}
          {#if rows.at(-1)?.live}{@render liveDivider()}{/if}
        </ul>
      {/if}
    </div>
  </Stack>
</section>

<style>
  .feed-tabs {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    gap: var(--bb-space-3);
  }

  .list-top {
    block-size: 1px;
    margin-block-end: -1px;
  }

  .feed-status,
  .new-label,
  .pause-label,
  .clear-label {
    display: block;
    min-inline-size: 0;
    text-align: center;
  }

  .feed-status {
    inline-size: 6rem;
  }

  .feed-reason {
    margin-block-start: calc(-1 * var(--bb-space-3));
    block-size: 0;
    font-size: var(--bb-text-xs);
    line-height: 1;
    opacity: 0;
    pointer-events: none;
    transition: opacity var(--bb-dur-base) ease;
  }

  .feed-reason.shown {
    opacity: 1;
    pointer-events: auto;
  }

  .new-action {
    opacity: 0;
    pointer-events: none;
    transition: opacity var(--bb-dur-base) ease;
  }

  .new-action.shown {
    opacity: 1;
    pointer-events: auto;
  }

  .new-label {
    inline-size: 3.5rem;
  }

  .pause-label {
    inline-size: 7rem;
  }

  .clear-label {
    inline-size: 3.75rem;
  }

  .feed-divider {
    display: flex;
    align-items: center;
    gap: var(--bb-space-3);
    padding-block: var(--bb-space-2);
  }

  .feed-divider::after {
    content: '';
    flex: 1;
    border-block-start: 1px solid var(--bb-border);
  }

  .feed-divider-live::before {
    content: '';
    flex: 1;
    border-block-start: 1px solid var(--bb-border);
  }

  .event-row {
    display: grid;
    grid-template-columns: auto 11ch minmax(0, 1fr);
    align-items: baseline;
    gap: var(--bb-space-3);
    overflow-wrap: anywhere;
    padding-inline: var(--bb-space-2);
  }

  .event-name {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: var(--bb-space-2);
  }

  .event-row:hover {
    background: var(--bb-elev-2);
    border-radius: var(--bb-radius-sm);
  }

  .event-time {
    color: var(--bb-muted);
    font: 500 var(--bb-text-xs)/1.5 var(--bb-font-mono);
    font-variant-numeric: tabular-nums;
  }

  .event-row.compact {
    padding-block: var(--bb-space-2);
  }

  .feed-dot {
    display: inline-flex;
    align-items: center;
  }

  .feed-payload {
    display: block;
    margin-block-start: var(--bb-space-1);
    white-space: pre-wrap;
  }

  @media (max-width: 720px) {
    .event-row { gap: var(--bb-space-2); padding-inline: 0; }
  }
  @media (max-width: 460px) {
    .event-row { grid-template-columns: auto minmax(0, 1fr); row-gap: 0; }
    .event-time { grid-column: 2; }
    .feed-dot { grid-area: 1 / 1 / 3 / 2; }
    .new-label {
      inline-size: 3rem;
    }

    .pause-label {
      inline-size: 6rem;
    }
  }

  @media (max-width: 375px) {
    .feed-status {
      inline-size: 4.5rem;
    }

    .pause-label {
      inline-size: 5rem;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .feed-reason,
    .new-action {
      transition: none;
    }
  }
</style>
