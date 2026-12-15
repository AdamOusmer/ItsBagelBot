<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { SITE_LOGO } from '@bagel/kit/site-links';
  import { enhance, type ActionResult } from '$app/forms';
  import { onMount } from 'svelte';
  import { visibleEventSource } from '#lib/visible-stream';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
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
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import hills from './hills.svg';
  import StudioScene from '@bagel/ui/svelte/StudioScene.svelte';
  import LinkedSummary from '#lib/components/overview/LinkedSummary.svelte';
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
    applyLiveFrame,
    type LiveLane,
    type LiveState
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

  function greetingForHour(hour: number): string {
    if (hour < 4) return t('overview.greetingLateNight');
    if (hour < 12) return t('overview.greetingMorning');
    if (hour < 17) return t('overview.greetingAfternoon');
    return t('overview.greetingEvening');
  }

  const NOW_TICK_MS = 15_000;
  let now = $state(Date.now());
  const greeting = $derived(greetingForHour(new Date(now).getHours()));
  onMount(() => {
    const id = setInterval(() => (now = Date.now()), NOW_TICK_MS);
    return () => clearInterval(id);
  });

  let snapshot = $state.raw<LiveState>({ live: {}, healthy: [] });
  const live = $derived(snapshot.live);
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
    snapshot = applyLiveFrame(snapshot, raw);
    freshen(snapshot.healthy);
  }

  onMount(() => {
    if (typeof EventSource === 'undefined' || isDelegate) return;
    for (const lane of LIVE_LANES) armLane(lane);
    const stop = visibleEventSource('/overview/stream', (es) => {
      es.addEventListener('ready', () => {
        snapshot = { live: snapshot.live, healthy: [] };
      });
      es.addEventListener('live', (e) => onLiveFrame((e as MessageEvent).data));
    });
    return () => {
      stop();
      for (const timer of laneTimers.values()) clearTimeout(timer);
    };
  });

  type PendingAction = 'restart' | 'disconnect' | null;
  let actionForm = $state<HTMLFormElement>();
  let pending = $state<PendingAction>(null);

  const reviewTitle = $derived(
    pending === 'restart' ? t('overview.modalRestartTitle') : t('overview.modalDisconnectTitle')
  );
  const reviewBody = $derived(
    pending === 'restart' ? t('overview.modalRestartBody') : t('overview.modalDisconnectBody')
  );
  const reviewTarget = $derived(pending === 'restart' ? '?/restart' : '?/disconnect');

  let actionError = $state('');

  function reviewAction(action: PendingAction) {
    if (actionBusy) return;
    actionError = '';
    pending = action;
  }

  function cancelAction(force = false) {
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
        cancelAction(true);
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

<section class="screen active overview-study">
  <div class="sunset">
    <div class="landscape" aria-hidden="true">
      <img class="hills" src={hills} alt="" />
      <div class="trio"><StudioScene castOnly /></div>
    </div>
    <div class="welcome">
      <PageHead compact>{greeting}, <em class="nr-mask">{data.displayName ?? data.login}</em></PageHead>
      <ButtonLink variant="primary" href="/commands#commands-new">{t('overview.quickNewCommand')}</ButtonLink>
    </div>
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
      onRestart={() => reviewAction('restart')}
      onDisconnect={() => reviewAction('disconnect')}
      enableSubmit={enableSubmit}
    />
  {/await}

  </div>

  <form hidden method="POST" action={reviewTarget} use:enhance={closeAfterSubmit} bind:this={actionForm}></form>
  <ConfirmDialog
    open={pending !== null}
    title={reviewTitle}
    body={reviewBody}
    confirmLabel={pending === 'restart' ? t('overview.restart') : t('overview.disconnect')}
    tone={pending === 'restart' ? 'neutral' : 'danger'}
    busy={actionBusy}
    onCancel={() => cancelAction()}
    onConfirm={() => actionForm?.requestSubmit()}
  >
    <FieldError message={actionError} />
  </ConfirmDialog>

  {#if !data.isPremium && !isDelegate}
    <PremiumStrip />
  {/if}

  {#await Promise.all([deferred(data.stream), deferred(data.counters), deferred(data.volume), deferred(data.commands), deferred(data.conn), deferred(data.modules)])}
    <section class="ov-loading" aria-busy="true" aria-label={t('overview.loadingStream')}>
      <span class="bb-sr-only">{t('overview.loadingStream')}</span>
      <SkeletonStack rows={1} height="178px" />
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

  <OverviewGrid style="--ov-gap: var(--overview-space); column-gap: clamp(40px, 5vw, 80px)">
    {#snippet main()}
      {#await deferred(data.feed)}
        <Skeleton variant="block" height="280px" />
      {:then feed}
        <ActivityLog feed={live.feed ?? feed} stale={staleLanes.has('feed')} />
      {/await}
    {/snippet}

    {#snippet side()}
      {#await Promise.all([deferred(data.answered), deferred(data.commands)])}
        <Skeleton variant="block" height="280px" />
      {:then [answered, commands]}
        <AnsweredTonight top={commands.top ?? []} answered={live.answered ?? answered} />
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

    {/snippet}
  </OverviewGrid>

      {#await Promise.all([deferred(data.commands), deferred(data.modules), deferred(data.conn), deferred(data.shares)])}
        <SkeletonStack rows={1} height="48px" />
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
    {:else if !cd.top.length && !isFreshChannel(meta, cd)}
      {@render setup(c, cd.total > 0, md.switchedOn > 0)}
    {/if}
  {/await}
</section>

{#snippet setup(c: Conn, hasCommands: boolean, modulesOn: boolean)}
  <SetupProgress receiving={liveUi(c).live} needsAuth={liveUi(c).showConnect} {hasCommands} {modulesOn} />
{/snippet}

<style>
  .overview-study {
    --overview-space: clamp(32px, 3.25vw, 52px);
    --card-bg: transparent;
    --card-shadow: none;
    --card-shadow-raised: none;
  }
  :global(#main-content:has(.overview-study)) {container-type:inline-size}
  .sunset { position:relative; isolation:isolate; }
  .welcome {
    min-height:clamp(168px,20vh,222px);
    display:flex;
    flex-direction:column;
    align-items:flex-start;
    justify-content:center;
    gap:10px;
    width:58%;
  }
  .landscape {
    position:absolute;
    top:calc(-84px - var(--gutter) - env(safe-area-inset-top,0px));
    bottom:0;
    left:50%;
    transform:translateX(-50%);
    width:100cqw;
    pointer-events:none;
    z-index:-1;
    overflow:hidden;
    background:linear-gradient(167deg,#303034 0%,#574b40 50%,#252326 85%);
    mask-image:linear-gradient(black 75%,transparent 99%);
  }
  .landscape::after {
    content:"";
    position:absolute;
    inset:0;
    background:linear-gradient(90deg,#111113b8,transparent 55%),linear-gradient(#11111355,transparent 38%,transparent 65%,rgba(var(--bb-black-rgb), .9));
  }
  .hills {
    position:absolute;
    inset:0;
    width:100%;
    height:100%;
    --sun-size:clamp(32px,3.1vw,54px);
    background:radial-gradient(circle at 56% 56%,#fff3ce var(--sun-size),transparent calc(var(--sun-size) + 1px));
  }
  .trio {
    position:absolute;
    z-index:1;
    width:clamp(208px, 25cqw, 320px);
    aspect-ratio:5/4;
    left:calc(50% + min(27%, 330px));
    top:53%;
    translate:-50% -50%;
    filter:drop-shadow(0 10px 10px #11111355);
  }
  @media(max-width:760px){
    .welcome {min-height:196px;width:100%;justify-content:flex-start;padding-top:8px}
    .trio {width:clamp(160px, 46cqw, 225px);left:76%;top:55%}
    .hills {--sun-size:24px;width:154%;left:-24%;background-position:0 32px;background-repeat:no-repeat}
  }
  @media(max-width:420px){
    .trio {left:75%;top:56%}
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
