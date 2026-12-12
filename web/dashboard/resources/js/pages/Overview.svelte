<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { enhance, type ActionResult } from '$app/forms';
  import { onMount } from 'svelte';
  import { visibleEventSource } from '#lib/visible-stream';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import FieldError from '@bagel/ui/svelte/FieldError.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Skeleton from '@bagel/ui/svelte/Skeleton.svelte';
  import SkeletonStack from '@bagel/ui/svelte/SkeletonStack.svelte';
  import OverviewGrid from '@bagel/ui/svelte/OverviewGrid.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { connectionUiState, mergeConnectionSignals, type ConnSignals, type ConnUi, type ChannelLifecycle } from '@bagel/kit/connection-state';
  import { toast } from '@bagel/ui/svelte/toast';
  import BotStatusPanel from '#lib/components/overview/BotStatusPanel.svelte';
  import NeedsAttention from '#lib/components/overview/NeedsAttention.svelte';
  import QuickActions from '#lib/components/overview/QuickActions.svelte';
  import LinkedSummary from '#lib/components/overview/LinkedSummary.svelte';
  import TopCommands from '#lib/components/overview/TopCommands.svelte';
  import SetupProgress from '#lib/components/overview/SetupProgress.svelte';
  import StreamSection from '#lib/components/overview/StreamSection.svelte';
  import RetryButton from '#lib/components/overview/RetryButton.svelte';
  import ActivityLog from '#lib/components/overview/ActivityLog.svelte';
  import AnsweredTonight from '#lib/components/overview/AnsweredTonight.svelte';
  import PremiumStrip from '#lib/components/overview/PremiumStrip.svelte';
  import { livePoll } from '@bagel/kit/live-poll';
  import {
    CONNECTION_POLL_FAST_MS,
    CONNECTION_POLL_TIMEOUT_MS,
    connectionPollDelay,
    connectionPollSettled,
    type ConnectionPollGoal
  } from '#lib/connection-poll';
  import {
    LIVE_LANES,
    LIVE_STALE_MS,
    degradedStreamMeta,
    isFreshChannel,
    mergeLive,
    okLanes,
    type LiveLane,
    type LiveLanes,
    type LiveSnapshot
  } from '#lib/overview-live';
  import { useProp } from '@inertiajs/svelte';
  let data = $props();

  const { t } = getI18n();

  const logo = $derived(data.isPremium ? '/premium-logo.png' : '/logo.png');
  const isDelegate = $derived(!!data.delegateOf);

  type Conn = { signals: ConnSignals; ui: ConnUi };

  function liveUi(c: Conn): ConnUi {
    return connectionUiState(mergeConnectionSignals(c.signals, sub ? { sub: sub.state as ConnSignals['sub'], lifecycle: sub.lifecycle, lifecycleRevision: sub.lifecycleRevision, accountCreatedAt: sub.accountCreatedAt } : null));
  }

  const statusLabel = (s: string) =>
    s === 'unknown'
      ? t('overview.planUnknown')
      : t(`planLabel.${(['free', 'paid', 'vip'].includes(s) ? s : 'free')}`);

  let greeting = $state(t('overview.greetingEvening'));

  function greetingForHour(hour: number): string {
    if (hour >= 5 && hour < 12) return t('overview.greetingMorning');
    if (hour >= 12 && hour < 17) return t('overview.greetingAfternoon');
    return t('overview.greetingEvening');
  }

  onMount(() => {
    greeting = greetingForHour(new Date().getHours());
  });

  const NOW_TICK_MS = 15_000;
  let now = $state(Date.now());
  onMount(() => {
    const id = setInterval(() => (now = Date.now()), NOW_TICK_MS);
    return () => clearInterval(id);
  });

  let live = $state.raw<LiveLanes>({});
  const stream = $derived(live.stream ?? data.stream);
  const counters = $derived(live.counters ?? data.counters);
  const volume = $derived(live.volume ?? data.volume);
  const feed = $derived(live.feed ?? data.feed);
  const answered = $derived(live.answered ?? data.answered);
  const digestReady = $derived(data.commands && data.conn && data.modules);
  const streamReady = $derived(stream && counters && volume);
  const digest = ['conn', 'commands', 'modules', 'shares'].map((name) => useProp(name));
  const lanes = LIVE_LANES.map((name) => ({ name, prop: useProp(name) }));
  const failed = $derived(digest.some((prop) => !prop.loaded && !prop.loading)
    || lanes.some(({ name, prop }) => !live[name] && !prop.loaded && !prop.loading));
  let staleLanes = $state.raw<ReadonlySet<LiveLane>>(new Set());
  const laneTimers = new Map<LiveLane, ReturnType<typeof setTimeout>>();
  const STREAM_LANES: LiveLane[] = ['stream', 'counters', 'volume'];
  const streamStale = $derived(STREAM_LANES.some((lane) => staleLanes.has(lane)));

  function armLane(lane: LiveLane) {
    clearTimeout(laneTimers.get(lane));
    laneTimers.set(lane, setTimeout(() => (staleLanes = new Set([...staleLanes, lane])), LIVE_STALE_MS));
  }

  function freshen(lanes: LiveLane[]) {
    for (const lane of lanes) armLane(lane);
    if (lanes.some((lane) => staleLanes.has(lane))) {
      staleLanes = new Set([...staleLanes].filter((lane) => !lanes.includes(lane)));
    }
  }

  function onLiveFrame(raw: string) {
    let lanes: LiveLane[];
    try {
      const next: LiveSnapshot = JSON.parse(raw);
      live = mergeLive(live, next);
      lanes = okLanes(next);
    } catch {
      return;
    }
    freshen(lanes);
  }

  onMount(() => {
    if (typeof EventSource === 'undefined' || isDelegate) return;
    for (const lane of LIVE_LANES) armLane(lane);
    const stop = visibleEventSource('/overview/stream', (es) => {
      es.addEventListener('live', (e) => onLiveFrame((e as MessageEvent).data));
    });
    return () => {
      stop();
      for (const timer of laneTimers.values()) clearTimeout(timer);
    };
  });

  type PendingAction = 'restart' | 'disconnect' | null;
  let pending = $state<PendingAction>(null);

  const modalTitle = $derived(
    pending === 'restart' ? t('overview.modalRestartTitle') : t('overview.modalDisconnectTitle')
  );
  const modalBody = $derived(
    pending === 'restart' ? t('overview.modalRestartBody') : t('overview.modalDisconnectBody')
  );
  const modalAction = $derived(pending === 'restart' ? '?/restart' : '?/disconnect');

  let actionError = $state('');

  function openModal(action: PendingAction) {
    if (actionBusy) return;
    actionError = '';
    pending = action;
  }

  function closeModal(force = false) {
    if (actionBusy && !force) return;
    actionError = '';
    pending = null;
  }

  let sub = $state<{ state: string; error: string; lifecycle?: ChannelLifecycle; lifecycleRevision?: number; accountCreatedAt?: number } | null>(null);
  let actionBusy = $state(false);
  let stopPoll: (() => void) | null = null;

  function stopPolling(clearBusy = true) {
    const stop = stopPoll;
    stopPoll = null;
    stop?.();
    if (clearBusy) actionBusy = false;
  }

  async function refreshSub(): Promise<string> {
    try {
      const r = await fetch('/substate');
      if (r.ok) {
        sub = await r.json();
        return sub?.lifecycle?.runtime_state ?? sub?.state ?? 'unknown';
      }
    } catch {}
    return 'unknown';
  }

  function startPolling(goal: ConnectionPollGoal) {
    stopPolling(false);
    actionBusy = true;
    const started = Date.now();
    let sawUnsettled = false;

    stopPoll = livePoll(
      async () => {
        const state = await refreshSub();
        if (state === 'pending' || state === 'unenrolled' || state === 'recovering') sawUnsettled = true;
        return connectionPollSettled(goal, state, Date.now() - started, sawUnsettled);
      },
      {
        firstDelayMs: CONNECTION_POLL_FAST_MS,
        delayMs: connectionPollDelay,
        timeoutMs: CONNECTION_POLL_TIMEOUT_MS,
        onDone: () => {
          stopPoll = null;
          actionBusy = false;
        }
      }
    );
  }

  function trackReconnect() {
    sub = { state: 'pending', error: '' };
    startPolling('connected');
  }

  let initialSub = $state<string>();
  onMount(() => {
    void refreshSub().then((state) => (initialSub = state));
    return stopPolling;
  });

  $effect(() => {
    if (!initialSub || !data.conn) return;
    const enrolling = initialSub === 'unenrolled' && data.conn.signals.sub === 'pending';
    const connecting = initialSub === 'pending' || initialSub === 'recovering';
    initialSub = undefined;
    if (enrolling || connecting) startPolling('connected');
  });

  type Enhanced = {
    result: ActionResult;
    update: (opts?: { reset?: boolean; invalidateAll?: boolean }) => Promise<void>;
  };

  function closeAfterSubmit() {
    const action = pending;
    actionBusy = true;
    return async ({ result, update }: Enhanced) => {
      if (result.type === 'success') {
        await update();
        closeModal(true);
        if (action === 'restart') trackReconnect();
        else startPolling('disconnected');
      } else {
        await update({ reset: false });
        actionBusy = false;
        actionError = t('overview.actionFailed');
      }
    };
  }

  function enableSubmit() {
    actionBusy = true;
    return async ({ result, update }: Enhanced) => {
      if (result.type === 'success') {
        await update();
        trackReconnect();
      } else {
        await update({ reset: false });
        actionBusy = false;
        toast('danger', t('overview.actionFailed'));
      }
    };
  }
</script>

<section class="screen active">
  <PageHead
    compact
    eyebrow={t('overview.eyebrow')}
    description={t('overview.description')}
  >{greeting}, <em class="nr-mask">{data.displayName ?? data.login}</em></PageHead>

  {#if failed}
    <AlertBanner tone="warning">
      {t('error.unavailableDescription')}
      {#snippet actions()}<RetryButton />{/snippet}
    </AlertBanner>
  {/if}

  {#if !data.conn}
    <BotStatusPanel loading logoSrc={logo} checkingText={t('overview.checking')} />
  {:else}
    {@const c = data.conn}
    {@const u = liveUi(c)}
    <BotStatusPanel
      ui={u}
      checkingText={t('overview.checking')}
      busy={actionBusy}
      {isDelegate}
      isPremium={data.isPremium}
      logoSrc={logo}
      planLabel={c.signals.status === 'unknown' ? undefined : statusLabel(c.signals.status)}
      onRestart={() => openModal('restart')}
      onDisconnect={() => openModal('disconnect')}
      enableSubmit={enableSubmit}
    />
  {/if}

  {#if !data.isPremium && !isDelegate}
    <PremiumStrip />
  {/if}

  {#if !streamReady || !digestReady}
    <section class="ov-loading" aria-busy="true" aria-label={t('overview.loadingStream')}>
      <span class="bb-sr-only">{t('overview.loadingStream')}</span>
      <SkeletonStack rows={1} height="316px" />
    </section>
  {:else}
    {@const fresh = isFreshChannel(stream, data.commands)}
    {#if fresh}
      {@render setup(data.conn, data.commands.total > 0, data.modules.switchedOn > 0)}
    {/if}
    <StreamSection
      meta={staleLanes.has('stream') ? degradedStreamMeta() : stream}
      {counters}
      {volume}
      {now}
      stale={streamStale}
      slim={fresh}
    />
  {/if}

  <OverviewGrid>
    {#snippet main()}
      {#if !feed}
        <Skeleton variant="block" height="420px" />
      {:else}
        <ActivityLog {feed} stale={staleLanes.has('feed')} />
      {/if}
    {/snippet}

    {#snippet side()}
      {#if !answered}
        <Skeleton variant="block" height="260px" />
      {:else}
        <AnsweredTonight {answered} />
      {/if}

      {#if data.commands && data.shares}
        <NeedsAttention
          active={data.commands.active}
          total={data.commands.total}
          commandsOk={data.commands.ok}
          pendingShares={data.shares.pending}
          sharesOk={data.shares.ok}
          reconnectHref={data.twitchScopeGap ? data.twitchReconnectHref : undefined}
        />
      {/if}

      {#if !digestReady || !data.shares}
        <SkeletonStack rows={4} height="56px" columns={2} />
      {:else}
        <LinkedSummary
          active={data.commands.active}
          commandsOk={data.commands.ok}
          modulesOn={data.modules.on}
          modulesOk={data.modules.ok}
          planLabel={statusLabel(data.conn.signals.status)}
          people={data.shares.people}
          sharesOk={data.shares.ok}
        />
      {/if}
    {/snippet}
  </OverviewGrid>

  <QuickActions />

  {#if !digestReady || !stream}
    <section class="ov-loading" aria-busy="true" aria-label={t('overview.loadingCommands')}>
      <span class="bb-sr-only">{t('overview.loadingCommands')}</span>
      <SkeletonStack rows={3} height="52px" />
    </section>
  {:else}
    {#if !data.commands.ok}
      <section class="ov-top" aria-labelledby="ov-cmd-h">
        <Heading level={6} as="h2" variant="title" id="ov-cmd-h">{t('overview.topCommands')}</Heading>
        <AlertBanner tone="warning" role="status" flush>
          <span class="ov-unavail">
            <Text as="span" size="sm">{t('overview.commandsUnavailable')}</Text>
            <Text as="span" size="sm" tone="muted">{t('overview.commandsUnavailableDesc')}</Text>
          </span>
          {#snippet actions()}
            <RetryButton />
          {/snippet}
        </AlertBanner>
      </section>
    {:else if data.commands.top.length}
      <TopCommands top={data.commands.top} />
    {:else if !isFreshChannel(stream, data.commands)}
      {@render setup(data.conn, data.commands.total > 0, data.modules.switchedOn > 0)}
    {/if}
  {/if}
</section>

{#snippet setup(c: Conn, hasCommands: boolean, modulesOn: boolean)}
  <SetupProgress receiving={liveUi(c).live} needsAuth={liveUi(c).showConnect} {hasCommands} {modulesOn} />
{/snippet}

{#if pending !== null}
  {#await import('@bagel/ui/svelte/Modal.svelte') then { default: Modal }}
    <Modal open title={modalTitle} onClose={closeModal}>
      <p class="bb-modal__body">{modalBody}</p>
      <FieldError message={actionError} />
      <form method="POST" action={modalAction} use:enhance={closeAfterSubmit} class="bb-modal__actions">
        <Button variant="ghost" type="button" disabled={actionBusy} onclick={() => closeModal()}>{t('common.cancel')}</Button>
        <Button
          variant={pending === 'disconnect' ? 'secondary' : 'primary'}
          type="submit"
          busy={actionBusy}
        >
          {pending === 'restart' ? t('overview.restart') : t('overview.disconnect')}
        </Button>
      </form>
    </Modal>
  {/await}
{/if}

<style>
  .ov-loading {
    margin-bottom: var(--row-gap);
  }

  .ov-top {
    --btn-min-h: 44px;
    display: grid;
    gap: 12px;
    margin-bottom: var(--row-gap);
  }
  .ov-unavail {
    display: flex;
    flex-direction: column;
    gap: 3px;
  }
</style>
