<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { SITE_LOGO } from '@bagel/kit/site-links';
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
  import StudioScene from '@bagel/ui/svelte/StudioScene.svelte';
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
  import { deferred } from '@bagel/kit/inertia';
  let data = $props();

  const { t } = getI18n();

  const logo = $derived(data.isPremium ? SITE_LOGO.premium : SITE_LOGO.standard);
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

  onMount(() => {
    refreshSub().then(async (state) => {
      if (state === 'pending' || state === 'recovering') return startPolling('connected');
      if (state === 'unenrolled' && (await deferred(data.conn)).signals.sub === 'pending') startPolling('connected');
    });
    return stopPolling;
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
  <header class="ov-welcome">
    <div class="ov-welcome__copy">
      <PageHead eyebrow={t('overview.eyebrow')} description={t('overview.description')}>
        {greeting}, <em class="nr-mask">{data.displayName ?? data.login}</em>
      </PageHead>
    </div>
    <div class="bb-studio-hero ov-art" aria-hidden="true"><StudioScene /></div>
    <QuickActions />
  </header>

  {#await deferred(data.conn)}
    <BotStatusPanel loading logoSrc={logo} checkingText={t('overview.checking')} />
  {:then c}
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
  {/await}

  {#if !data.isPremium && !isDelegate}
    <PremiumStrip />
  {/if}

  {#await Promise.all([deferred(data.stream), deferred(data.counters), deferred(data.volume), deferred(data.commands), deferred(data.conn), deferred(data.modules)])}
    <section class="ov-loading" aria-busy="true" aria-label={t('overview.loadingStream')}>
      <span class="bb-sr-only">{t('overview.loadingStream')}</span>
      <SkeletonStack rows={1} height="316px" />
    </section>
  {:then [meta, counters, volume, cd, c, md]}
    {@const currentMeta = live.stream ?? meta}
    {@const fresh = isFreshChannel(currentMeta, cd)}
    {#if fresh}
      {@render setup(c, cd.total > 0, md.switchedOn > 0)}
    {/if}
    <StreamSection
      meta={staleLanes.has('stream') ? degradedStreamMeta() : currentMeta}
      counters={live.counters ?? counters}
      volume={live.volume ?? volume}
      {now}
      stale={streamStale}
      slim={fresh}
    />
  {/await}

  <OverviewGrid>
    {#snippet main()}
      {#await deferred(data.feed)}
        <Skeleton variant="block" height="420px" />
      {:then feed}
        <ActivityLog feed={live.feed ?? feed} stale={staleLanes.has('feed')} />
      {/await}
    {/snippet}

    {#snippet side()}
      {#await deferred(data.answered)}
        <Skeleton variant="block" height="260px" />
      {:then answered}
        <AnsweredTonight answered={live.answered ?? answered} />
      {/await}

      {#await Promise.all([deferred(data.commands), deferred(data.shares)]) then [cd, sh]}
        <NeedsAttention
          active={cd.active}
          total={cd.total}
          commandsOk={cd.ok}
          pendingShares={sh.pending}
          sharesOk={sh.ok}
          twitchScopeGap={data.twitchScopeGap}
        />
      {/await}

      {#await Promise.all([deferred(data.commands), deferred(data.modules), deferred(data.conn), deferred(data.shares)])}
        <SkeletonStack rows={4} height="56px" columns={2} />
      {:then [cd, md, c, sh]}
        <LinkedSummary
          active={cd.active}
          commandsOk={cd.ok}
          modulesOn={md.on}
          modulesOk={md.ok}
          planLabel={statusLabel(c.signals.status)}
          people={sh.people}
          sharesOk={sh.ok}
        />
      {/await}
    {/snippet}
  </OverviewGrid>

  {#await Promise.all([deferred(data.commands), deferred(data.conn), deferred(data.modules), deferred(data.stream)])}
    <section class="ov-loading" aria-busy="true" aria-label={t('overview.loadingCommands')}>
      <span class="bb-sr-only">{t('overview.loadingCommands')}</span>
      <SkeletonStack rows={3} height="52px" />
    </section>
  {:then [cd, c, md, meta]}
    {#if !cd.ok}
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
    {:else if cd.top.length}
      <TopCommands top={cd.top} />
    {:else if !isFreshChannel(meta, cd)}
      {@render setup(c, cd.total > 0, md.switchedOn > 0)}
    {/if}
  {/await}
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
  .ov-welcome {
    position: relative;
    isolation: isolate;
    container-type: inline-size;
    padding: clamp(20px, 3vw, 36px);
    margin-bottom: var(--row-gap);
    overflow: hidden;
    border-radius: var(--bb-radius-lg);
    background:
      radial-gradient(ellipse at 77% 64%, rgba(var(--bb-green-glow-rgb), .14), transparent 52%),
      linear-gradient(115deg, rgba(var(--bb-tan-rgb), .09), transparent 55%),
      var(--bb-bg-0);
    box-shadow: inset 0 0 0 1px rgba(255,255,255,.08);
  }
  .ov-welcome__copy {
    width: 60%;
    display: flow-root;
    overflow-wrap: anywhere;
  }
  .ov-art {
    position: absolute;
    z-index: -1;
    inset: 0 0 0 auto;
    width: 54%;
    min-height: 0;
    padding: 0;
    grid-template-columns: min(61%, 290px);
    justify-content: center;
    background: transparent;
    pointer-events: none;
    mask-image: linear-gradient(to right, transparent, black 32%);
  }
  @container (max-width: 820px) {
    .ov-welcome__copy { min-height: 158px; }
    .ov-art {
      height: 152px;
      grid-template-columns: min(66%, 178px);
    }
  }
  @container (max-width: 440px) {
    .ov-welcome__copy {
      width: 100%;
      min-height: 0;
    }
    .nr-mask { display: block; }
    .ov-art {
      position: relative;
      width: 100%;
      height: 128px;
      margin: -18px 0 10px;
      mask-image: radial-gradient(ellipse 50% 50%, black 77%, transparent);
    }
  }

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
