<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import Collapse from '@bagel/ui/svelte/Collapse.svelte';
  import { enhance, type ActionResult, type SubmitFunction } from '$app/forms';
  import { invalidateAll } from '$app/navigation';
  import { onMount, tick, untrack } from 'svelte';
  import FlowIcon from '#lib/components/flow/FlowIcon.svelte';
  import ModulePageHead from '#lib/components/modules/ModulePageHead.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import EditorFooter from '@bagel/ui/svelte/EditorFooter.svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import SwitchRow from '@bagel/ui/svelte/SwitchRow.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { focusFirstInvalid } from '@bagel/ui/svelte/forms';
  import { createDiscardGuard } from '@bagel/ui/svelte/discard-guard';
  import {
    MasterToggle,
    getI18n,
    SPOTIFY_SR_PERMS,
    type SpotifySrConfig,
    type SpotifyRedeemConfig,
    type SpotifySrPerm,
    blankSpotifySr,
    blankSpotifyRedeem,
    blankSpotifyQuotas,
    SPOTIFY_QUOTA_TIERS,
    type SpotifyQuotas,
    actionPayload,
    toastFailure,
    type ActionOk
  } from '@bagel/kit';
  import { SONGQUEUE_MODULE } from '@bagel/kit/catalog/songqueue';
  import { MOD } from '@bagel/kit/catalog';
  import { createInspector } from '@bagel/ui/svelte/inspector';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import type { BannedViewer, QueueView, SongBlock, SongListEdit, SongRules } from '#lib/wire/songqueue';
  import SpotifyBlockedCard from '#lib/components/spotify/SpotifyBlockedCard.svelte';
  import SpotifySetup from '#lib/components/spotify/SpotifySetup.svelte';
  import { spotifyFeedback } from '#lib/components/spotify/spotify-setup';
  import SpotifyConnectionCard from '#lib/components/spotify/SpotifyConnectionCard.svelte';
  import SpotifyQueueCard from '#lib/components/spotify/SpotifyQueueCard.svelte';
  import SpotifyRewardRow from '#lib/components/spotify/SpotifyRewardRow.svelte';
  import ModuleCommandList from '#lib/components/modules/ModuleCommandList.svelte';
  import { createTriggerToggle } from '#lib/client-actions.svelte';
  import '@bagel/ui/styles/elements/collapse.css';
  import SpotifyRewardEditor from '#lib/components/spotify/SpotifyRewardEditor.svelte';
  import {
    spotifyDraftFor,
    spotifyErrors,
    spotifyFormFields,
    type SpotifyRewardDraft
  } from '#lib/components/spotify/spotify-draft';

  const QUEUE_POLL_MS = 15000;

  let data = $props();
  const { t } = getI18n();
  const failed = toastFailure(toast);

  const songCommands = SONGQUEUE_MODULE.commands ?? [];
  const triggers = createTriggerToggle(
    () => data.disabledTriggers ?? '',
    () => toast('danger', t('modules.saveFailed'))
  );

  type QuotaDraft = Record<(typeof SPOTIFY_QUOTA_TIERS)[number], string>;
  const quotaStrings = (q: SpotifyQuotas): QuotaDraft =>
    Object.fromEntries(SPOTIFY_QUOTA_TIERS.map((tier) => [tier, String(q[tier] ?? '')])) as QuotaDraft;

  // svelte-ignore state_referenced_locally
  let enabled = $state<boolean>(data.enabled ?? false);
  let connected = $derived<boolean>(data.connected ?? false);
  const scopeGap = $derived<string[]>(data.scopeGap ?? []);
  const grantRevoked = $derived<boolean>(data.needsReconnect ?? false);
  // svelte-ignore state_referenced_locally
  let sr = $state<SpotifySrConfig>(data.sr ?? blankSpotifySr());
  // svelte-ignore state_referenced_locally
  let redeem = $state<SpotifyRedeemConfig>(data.redeem ?? blankSpotifyRedeem());
  // svelte-ignore state_referenced_locally
  let quotas = $state<SpotifyQuotas>(data.quotas ?? blankSpotifyQuotas());
  // svelte-ignore state_referenced_locally
  let quotaDraft = $state<QuotaDraft>(quotaStrings(data.quotas ?? blankSpotifyQuotas()));
  // svelte-ignore state_referenced_locally
  let maxDepth = $state<number | null>(data.maxDepth ?? null);
  // svelte-ignore state_referenced_locally
  let depthDraft = $state(String(data.maxDepth ?? ''));
  type RulesDraft = { maxPerArtist: string; maxMinutes: string; refuseExplicit: boolean; refuseDuplicates: boolean };
  const blankRules = (): SongRules => ({ maxPerArtist: null, maxMinutes: null, refuseExplicit: false, refuseDuplicates: false });
  const rulesStrings = (r: SongRules): RulesDraft => ({
    maxPerArtist: String(r.maxPerArtist ?? ''),
    maxMinutes: String(r.maxMinutes ?? ''),
    refuseExplicit: r.refuseExplicit,
    refuseDuplicates: r.refuseDuplicates
  });
  // svelte-ignore state_referenced_locally
  let rules = $state<SongRules>(data.rules ?? blankRules());
  // svelte-ignore state_referenced_locally
  let rulesDraft = $state<RulesDraft>(rulesStrings(data.rules ?? blankRules()));
  const blocklist = $derived<SongBlock[]>(data.blocklist ?? []);
  const bannedViewers = $derived<BannedViewer[]>(data.bannedViewers ?? []);
  let app = $derived<{ present: boolean; clientId: string }>(data.app ?? { present: false, clientId: '' });
  // svelte-ignore state_referenced_locally
  let queue = $state<QueueView | null>(data.queue ?? null);
  let queueAt = $state(Date.now());

  const depthDirty = $derived(String(depthDraft ?? '') !== String(maxDepth ?? ''));
  const rulesDirty = $derived.by(() => {
    const saved = rulesStrings(rules);
    return (Object.keys(saved) as (keyof RulesDraft)[]).some((key) => String(rulesDraft[key] ?? '') !== String(saved[key]));
  });
  const quotaDirty = $derived(
    depthDirty || rulesDirty || SPOTIFY_QUOTA_TIERS.some((tier) => String(quotaDraft[tier] ?? '') !== String(quotas[tier] ?? ''))
  );

  type SavedLimits = { quotas: SpotifyQuotas; maxDepth: number | null; rules: SongRules };
  const savedLimits = (): SavedLimits => ({
    quotas: data.quotas ?? blankSpotifyQuotas(),
    maxDepth: data.maxDepth ?? null,
    rules: data.rules ?? blankRules()
  });

  function keepLimits(next: SavedLimits) {
    quotas = next.quotas;
    maxDepth = next.maxDepth;
    rules = next.rules;
  }

  function resetLimits(next: SavedLimits) {
    keepLimits(next);
    quotaDraft = quotaStrings(next.quotas);
    depthDraft = String(next.maxDepth ?? '');
    rulesDraft = rulesStrings(next.rules);
  }

  $effect(() => {
    enabled = data.enabled ?? false;
  });
  $effect(() => {
    const next = data.sr ?? blankSpotifySr();
    if (!untrack(() => srSync.busy)) sr = next;
  });
  $effect(() => {
    const next = data.redeem ?? blankSpotifyRedeem();
    if (!untrack(() => redeemSync.busy)) redeem = next;
  });
  $effect(() => {
    const next = savedLimits();
    untrack(() => (quotaDirty ? keepLimits(next) : resetLimits(next)));
  });
  $effect(() => {
    queue = data.queue ?? null;
    queueAt = Date.now();
  });

  const PERM_LABEL_KEYS: Record<SpotifySrPerm, string> = {
    everyone: 'spotify.perm.everyone',
    sub: 'spotify.perm.sub',
    vip: 'spotify.perm.vip',
    mod: 'spotify.perm.mod',
    broadcaster: 'spotify.perm.broadcaster'
  };
  const QUOTA_LABEL_KEYS: Record<(typeof SPOTIFY_QUOTA_TIERS)[number], string> = {
    everyone: 'spotify.quota.everyone',
    sub: 'spotify.quota.sub',
    vip: 'spotify.quota.vip',
    mod: 'spotify.quota.mod'
  };

  type SongQueueActionOk = ActionOk & { code?: string; missingScope?: boolean; missingSpotifyScope?: boolean };
  let missingScope = $state(false);
  let missingSpotifyScope = $state(false);

  const isOk = (result: { type: string }, payload: SongQueueActionOk | undefined) =>
    result.type === 'success' && payload?.ok !== false;

  function reportFailure(payload: SongQueueActionOk | undefined, fallback: string) {
    if (payload?.missingScope) {
      missingScope = true;
      toast('danger', t('spotify.connection.twitchScopeGap'));
      return;
    }
    if (payload?.missingSpotifyScope) {
      missingSpotifyScope = true;
      toast('danger', t('spotify.connection.scopeGap'));
      return;
    }
    failed(payload, fallback);
  }

  let queueRevision = 0;
  let queueBusy = false;
  let refreshPending = false;
  let queueRefreshing = $state(false);
  async function refreshQueue(manual: boolean) {
    if (queueBusy) {
      refreshPending = true;
      return;
    }
    const revision = queueRevision;
    queueBusy = true;
    queueRefreshing = manual;
    try {
      const res = await fetch('/songqueue/queue', { headers: { accept: 'application/json' } });
      if (!res.ok) throw new Error(String(res.status));
      const body = (await res.json()) as { queue: QueueView | null };
      if (body.queue && revision === queueRevision) {
        queue = body.queue;
        queueAt = Date.now();
      }
    } catch {
      if (manual) toast('danger', t('spotify.degraded'));
    } finally {
      queueBusy = false;
      queueRefreshing = false;
      if (refreshPending) {
        refreshPending = false;
        void refreshQueue(false);
      }
    }
  }

  let removal = $state<string[]>([]);
  let removing = $state(false);
  let removeForm = $state<HTMLFormElement | null>(null);
  const removeSubmit: SubmitFunction = ({ cancel }) => {
    if (removing || !removal.length) {
      cancel();
      return;
    }
    removing = true;
    return ({ result }) => {
      removing = false;
      const payload = actionPayload<SongQueueActionOk>(result);
      if (!isOk(result, payload)) {
        if (payload?.code === 'queue_changed') {
          removal = [];
          toast('danger', t('spotify.queue.changed'));
          queueRevision++;
          void refreshQueue(false);
          return;
        }
        reportFailure(payload, t('spotify.queue.removeFailed'));
        return;
      }
      queueRevision++;
      const removed = new Set(removal);
      if (queue) queue.up = queue.up.filter((row) => !removed.has(row.requestId));
      removal = [];
      toast('success', t('spotify.queue.removed'));
      void refreshQueue(false);
    };
  };

  const SKIP_ERROR_KEYS: Record<string, string> = {
    queue_changed: 'spotify.queue.changed',
    no_device: 'spotify.queue.skipNoDevice',
    premium: 'spotify.queue.skipPremium',
    reauth: 'spotify.queue.skipReauth'
  };
  const SKIP_REFRESH_MS = 1200;

  let skipping = $state(false);
  let skipForm = $state<HTMLFormElement | null>(null);

  const skipSubmit: SubmitFunction = ({ cancel }) => {
    if (skipping) {
      cancel();
      return;
    }
    skipping = true;
    return async ({ result }) => {
      skipping = false;
      const payload = actionPayload<SongQueueActionOk>(result);
      if (isOk(result, payload)) {
        toast('success', t('spotify.queue.skipped'));
        setTimeout(() => void refreshQueue(false), SKIP_REFRESH_MS);
        return;
      }
      if (payload?.code === 'queue_changed') {
        queueRevision++;
        void refreshQueue(false);
      }
      const key = payload?.code ? SKIP_ERROR_KEYS[payload.code] : undefined;
      if (key) toast('danger', t(key));
      else reportFailure(payload, t('spotify.queue.skipFailed'));
    };
  };

  onMount(() => {
    const poll = setInterval(() => {
      if (!document.hidden && section === 'queue') void refreshQueue(false);
    }, QUEUE_POLL_MS);
    return () => clearInterval(poll);
  });

  function settle(opts: {
    fail: string;
    ok?: string;
    settled?: (ok: boolean) => boolean | void;
    onFail?: () => void;
    onOk?: () => void;
    refreshed?: () => void;
  }) {
    return async ({ result }: { result: ActionResult }) => {
      const payload = actionPayload<SongQueueActionOk>(result);
      const ok = isOk(result, payload);
      const refresh = opts.settled?.(ok) !== false;
      if (!ok) {
        opts.onFail?.();
        reportFailure(payload, opts.fail);
        return;
      }
      opts.onOk?.();
      if (!refresh) return;
      if (opts.ok) toast('success', opts.ok);
      await invalidateAll();
      opts.refreshed?.();
    };
  }

  const feedback = $derived(spotifyFeedback(data.errorSlug, t));
  const repair = $derived(grantRevoked || scopeGap.length > 0 || feedback.invalidClient);

  let selectedSection = $state<string | null>(null);
  const section = $derived(selectedSection ?? (repair ? 'connection' : 'queue'));
  const sections = $derived([
    { value: 'queue', label: t('spotify.queue.title') },
    { value: 'requests', label: t('spotify.sections.requests') },
    { value: 'limits', label: t('spotify.sections.limits') },
    { value: 'blocked', label: t('spotify.rules.section') },
    ...(songCommands.length ? [{ value: 'commands', label: t('nav.commands') }] : []),
    { value: 'connection', label: t('spotify.connection.title') }
  ]);

  function selectSection(value: string) {
    selectedSection = value;
    if (value === 'queue' && Date.now() - queueAt >= QUEUE_POLL_MS) void refreshQueue(false);
  }

  let connectionCard = $state<ReturnType<typeof SpotifyConnectionCard>>();
  let connectionAction = $state<'disconnect' | 'clearApp' | null>(null);
  let connectionBusy = $state(false);
  let connectionForm = $state<HTMLFormElement | null>(null);

  const connectionSubmit: SubmitFunction = ({ cancel }) => {
    if (!connectionAction || connectionBusy) return cancel();
    const clearing = connectionAction === 'clearApp';
    connectionBusy = true;
    return settle({
      fail: t(clearing ? 'spotify.app.removeFailed' : 'spotify.connection.disconnectFailed'),
      ok: t(clearing ? 'spotify.app.removed' : 'spotify.connection.disconnectedToast'),
      settled: () => {
        connectionBusy = false;
        connectionAction = null;
      },
      onOk: () => {
        if (clearing) app = { present: false, clientId: '' };
        connected = false;
      }
    });
  };

  function settingsSubmit(sync: ReturnType<typeof createPathSync>, opts: {
    fields: () => Record<string, string>;
    fail: string;
    ok?: string;
    revert: () => void;
  }): SubmitFunction {
    return ({ formData }) => {
      for (const [name, value] of Object.entries(opts.fields())) formData.set(name, value);
      return settle({
        fail: opts.fail,
        ok: opts.ok,
        settled: (ok) => sync.settle(ok),
        onFail: opts.revert
      });
    };
  }

  let srForm = $state<HTMLFormElement | null>(null);
  let redeemForm = $state<HTMLFormElement | null>(null);

  function createPathSync(getForm: () => HTMLFormElement | null) {
    let inFlight = false;
    let queued = false;
    function submit() {
      const form = getForm();
      if (!form) return false;
      inFlight = true;
      form.requestSubmit();
      return true;
    }
    return {
      get busy() { return inFlight || queued; },
      trigger() {
        if (inFlight) {
          queued = true;
          return;
        }
        submit();
      },
      settle(ok: boolean) {
        inFlight = false;
        if (ok && queued) {
          queued = false;
          return !submit();
        }
        queued = false;
        return true;
      }
    };
  }

  const srSync = createPathSync(() => srForm);
  const redeemSync = createPathSync(() => redeemForm);
  const srChanged = () => srSync.trigger();
  const redeemToggled = () => redeemSync.trigger();

  const srSubmit = settingsSubmit(srSync, {
    fields: () => ({
      sr_enabled: sr.enabled ? 'on' : '',
      sr_allow_offline: sr.allowOffline ? 'on' : '',
      perm: sr.perm
    }),
    fail: t('spotify.sr.saveFailed'),
    ok: t('spotify.sr.saved'),
    revert: () => (sr = data.sr ?? blankSpotifySr())
  });

  const redeemToggleSubmit = settingsSubmit(redeemSync, {
    fields: () => ({
      redeem_enabled: redeem.enabled ? 'on' : '',
      redeem_allow_offline: redeem.allowOffline ? 'on' : ''
    }),
    fail: t('spotify.masterFail'),
    revert: () => (redeem = data.redeem ?? blankSpotifyRedeem())
  });

  let quotaSaving = $state(false);
  const quotaSnapshot = () => JSON.stringify([quotaDraft, depthDraft, rulesDraft]);
  const quotasSubmit: SubmitFunction = () => {
    quotaSaving = true;
    const submitted = quotaSnapshot();
    return settle({
      fail: t('spotify.quota.saveFailed'),
      ok: t('spotify.quota.saved'),
      settled: () => {
        quotaSaving = false;
      },
      refreshed: () => {
        if (quotaSnapshot() === submitted) resetLimits(savedLimits());
      }
    });
  };

  const LIST_ACTIONS: Record<SongListEdit['action'], { ok: string; count: string }> = {
    block: { ok: 'spotify.rules.blocked', count: 'spotify.rules.blockedCount' },
    unblock: { ok: 'spotify.rules.unblocked', count: 'spotify.rules.unblocked' },
    ban: { ok: 'spotify.rules.banned', count: 'spotify.rules.bannedCount' },
    unban: { ok: 'spotify.rules.unbanned', count: 'spotify.rules.unbanned' }
  };
  const LIST_ERROR_KEYS: Record<string, string> = {
    conflict: 'spotify.rules.conflict',
    list_full: 'spotify.rules.listFull'
  };
  let listEdit = $state<SongListEdit | null>(null);
  let listForm = $state<HTMLFormElement | null>(null);

  async function editList(edit: SongListEdit) {
    if (listEdit) return;
    listEdit = edit;
    await tick();
    listForm?.requestSubmit();
  }

  const listSubmit: SubmitFunction = ({ cancel }) => {
    if (!listEdit) return cancel();
    const { action, entries } = listEdit;
    return async ({ result }) => {
      const payload = actionPayload<SongQueueActionOk>(result);
      listEdit = null;
      if (isOk(result, payload)) {
        const { ok, count } = LIST_ACTIONS[action];
        toast('success', entries.length > 1 ? t(count, { count: entries.length }) : t(ok, { name: entries[0].n || entries[0].id }));
        await invalidateAll();
        return;
      }
      const key = LIST_ERROR_KEYS[payload?.code ?? ''];
      if (key) toast('danger', t(key));
      else reportFailure(payload, t('spotify.rules.listFailed'));
      if (payload?.code === 'conflict') await invalidateAll();
    };
  };

  function enableSr() {
    sr.enabled = true;
    srChanged();
  }

  const inspector = createInspector<SpotifyRewardDraft>();
  let draft = $state<SpotifyRewardDraft | null>(null);
  let busy = $state(false);
  let validationAttempted = $state(false);
  let formEl = $state<HTMLFormElement | null>(null);

  $effect(() => {
    const snap = draft ? { ...draft } : null;
    if (snap) untrack(() => inspector.edit(snap));
  });

  const isNew = $derived(!redeem.rewardId);
  const canSave = $derived(isNew || inspector.dirty);

  function doClose() {
    validationAttempted = false;
    inspector.reset();
  }
  const discard = createDiscardGuard(() => inspector.dirty, doClose);

  function openReward() {
    if (inspector.isOpen) {
      discard.guard(doClose);
      return;
    }
    validationAttempted = false;
    const base = spotifyDraftFor(redeem, t('spotify.reward.defaultTitle'));
    inspector.open('reward', base);
    draft = { ...base };
  }
  const closeInspector = () => discard.guard(doClose);

  let statusRetrying = $state(false);
  async function retryStatus() {
    if (statusRetrying) return;
    statusRetrying = true;
    try {
      await invalidateAll();
    } finally {
      statusRetrying = false;
    }
  }

  const saveSubmit: SubmitFunction = (input) => {
    if (!draft) {
      input.cancel();
      return;
    }
    if (Object.keys(spotifyErrors(draft)).length) {
      validationAttempted = true;
      input.cancel();
      void focusFirstInvalid(formEl);
      return;
    }
    for (const [name, value] of Object.entries(spotifyFormFields(draft))) input.formData.set(name, value);
    const requestId = inspector.beginSave()?.requestId;
    busy = true;
    return settle({
      fail: t('spotify.toast.saveFailed'),
      ok: t('spotify.toast.saved'),
      settled: (ok) => {
        busy = false;
        if (requestId) inspector.resolved(requestId, { type: ok ? 'success' : 'error' });
      }
    });
  };

  let deletePending = $state(false);
  let deleting = $state(false);
  let deleteForm = $state<HTMLFormElement | null>(null);

  const deleteSubmit: SubmitFunction = () => {
    deleting = true;
    return settle({
      fail: t('spotify.toast.deleteFailed'),
      ok: t('spotify.toast.deleted'),
      settled: () => {
        deleting = false;
        deletePending = false;
      },
      onOk: doClose
    });
  };
</script>

{#snippet master()}
  <div class="master">
    <MasterToggle
      action="?/toggle"
      bind:enabled
      label={t('spotify.masterLabel')}
      hint={enabled ? t('spotify.masterHintOn') : t('spotify.masterHintOff')}
      ariaLabel={t('spotify.masterAria')}
      failMessage={t('spotify.masterFail')}
    />
  </div>
{/snippet}

{#snippet head()}
  <ModulePageHead id={MOD.songqueue} trailing={connected && !data.degraded && !data.grantUnknown ? master : undefined} description={connected ? undefined : t('spotify.description')}>
    {t('spotify.titlePre')} <em>{t('spotify.titleEm')}</em>
  </ModulePageHead>
{/snippet}

{#snippet spotifyScopeWarning(inEditor: boolean)}
  {#if missingSpotifyScope && (inEditor || scopeGap.length === 0)}
    <AlertBanner tone="warning">
      {t('spotify.connection.scopeGap')}
      {#snippet actions()}
        {#if !data.handoffUrl}
          <ButtonLink variant="primary" href="/spotify/connect" disabled={connectionCard?.connect.busy} data-sveltekit-reload>{t('spotify.connection.reconnectSpotify')}</ButtonLink>
        {/if}
      {/snippet}
    </AlertBanner>
  {/if}
{/snippet}

{#snippet enableRow(opts: { label: string; desc: string; descId: string; checked: boolean; disabled?: boolean; onchange: (on: boolean) => void })}
  <div class="enable-row">
    <SwitchRow
      control="end"
      checked={opts.checked}
      disabled={opts.disabled}
      onCheckedChange={opts.onchange}
      label={opts.label}
      hint={!opts.checked || opts.disabled ? opts.desc : undefined}
      title={opts.desc}
      hintId={opts.descId}
    />
  </div>
{/snippet}

{#if data.degraded}
<section class="screen active">
  {@render head()}
  <AlertBanner>{t('spotify.degraded')}</AlertBanner>
</section>
{:else if data.grantUnknown}
<section class="screen active">
  {@render head()}
  <AlertBanner tone="warning">
    {t('spotify.connection.statusUnknown')}
    {#snippet actions()}
      <Button variant="primary" type="button" busy={statusRetrying} onclick={retryStatus}>{t('common.retry')}</Button>
    {/snippet}
  </AlertBanner>
</section>
{:else if !connected || data.justConnected}
  <SpotifySetup
    name={data.displayName}
    {connected}
    setup={{
      app,
      redirectUri: data.redirectUri ?? '',
      handoffUrl: data.handoffUrl ?? '',
      ...feedback
    }}
  />
{:else}
<section class="screen active requests">
  {@render head()}

  {#if data.errorSlug === 'not_registered'}
    <AlertBanner tone="warning">
      {feedback.error}
      {#snippet actions()}
        <ButtonLink variant="primary" href="https://developer.spotify.com/dashboard" target="_blank" rel="noopener noreferrer">{t('spotifySetup.developer')} ↗</ButtonLink>
      {/snippet}
    </AlertBanner>
  {:else if feedback.error && !feedback.invalidClient}
    <AlertBanner tone="warning">{feedback.error}</AlertBanner>
  {/if}

  {#if missingScope}
    <AlertBanner tone="warning">
      {t('spotify.connection.twitchScopeGap')}
      {#snippet actions()}
        <ButtonLink variant="primary" href="/login?next=/songqueue" data-sveltekit-reload>{t('spotify.connection.reconnectTwitchCta')}</ButtonLink>
      {/snippet}
    </AlertBanner>
  {/if}

  {@render spotifyScopeWarning(false)}

  <div class="setup">
    <div class="song-nav">
      <SegmentedControl even plain label={t('nav.songqueue')} options={sections} value={section} onValueChange={selectSection} />
    </div>
    <div class="song-picker">
      <Select fill label={t('nav.songqueue')} options={sections} bind:value={() => section, selectSection} />
    </div>

    {#if repair && section !== 'connection'}
      <AlertBanner tone="warning">
        {t('spotify.connection.needsReconnectPill')}
        {#snippet actions()}
          <Button variant="secondary" onclick={() => selectSection('connection')}>{t('spotify.connection.title')}</Button>
        {/snippet}
      </AlertBanner>
    {/if}

    {#if section === 'queue'}
      <SpotifyQueueCard
        {queue}
        updatedAt={queueAt}
        refreshing={queueRefreshing}
        {skipping}
        srEnabled={sr.enabled}
        redeemEnabled={redeem.enabled}
        onRefresh={() => refreshQueue(true)}
        onSkip={() => skipForm?.requestSubmit()}
        onRemove={(requests) => (removal = [...requests])}
        onEdit={editList}
        editing={listEdit !== null}
        onEnableSr={enableSr}
      />
    {/if}

    <div hidden={section !== 'requests'}>
      <section class="settings-row">
        <div class="path-head">
          <Heading level={5} as="h2"><span class="path-title"><FlowIcon name="commands" size={20} />{t('spotify.sr.title')}</span></Heading>
          <Text size="sm" tone="muted">{t('spotify.sr.help')}</Text>
        </div>
        <form method="POST" action="?/sr" use:enhance={srSubmit} bind:this={srForm}>
          {@render enableRow({
            label: t('spotify.sr.enableLabel'),
            desc: sr.enabled ? t('spotify.sr.enableOn') : t('spotify.sr.enableOff'),
            descId: 'spotify-sr-desc',
            checked: sr.enabled,
            onchange: (on) => { sr.enabled = on; srChanged(); }
          })}
          {@render enableRow({
            label: t('spotify.liveOnlyLabel'),
            desc: sr.allowOffline ? t('spotify.sr.liveOnlyOff') : t('spotify.sr.liveOnlyOn'),
            descId: 'spotify-sr-live-desc',
            checked: !sr.allowOffline,
            onchange: (liveOnly) => { sr.allowOffline = !liveOnly; srChanged(); }
          })}
          <Field label={t('spotify.sr.permLabel')}>
            <Select
              fill
              disabled={!sr.enabled}
              options={SPOTIFY_SR_PERMS.map((p) => ({ value: p, label: t(PERM_LABEL_KEYS[p]) }))}
              bind:value={() => sr.perm, (value) => (sr.perm = value as SpotifySrPerm)}
              onchange={srChanged}
            />
          </Field>
          <Collapse open={!sr.enabled}>
            <div><div class="perm-hint"><Text size="xs" tone="muted">{t('spotify.sr.permOffHint')}</Text></div></div>
          </Collapse>
        </form>

      </section>

      <section class="settings-row">
        <div class="path-head">
          <Heading level={5} as="h2"><span class="path-title"><FlowIcon name="gem" size={20} />{t('spotify.redeem.title')}</span></Heading>
          <Text size="sm" tone="muted">{t('spotify.redeem.help')}</Text>
        </div>
        <form method="POST" action="?/redeemToggle" use:enhance={redeemToggleSubmit} bind:this={redeemForm}>
          {@render enableRow({
            label: t('spotify.redeem.enableLabel'),
            desc: redeem.enabled ? t('spotify.redeem.enableOn') : t('spotify.redeem.enableOff'),
            descId: 'spotify-redeem-desc',
            checked: redeem.enabled,
            onchange: (on) => { redeem.enabled = on; redeemToggled(); }
          })}
          {@render enableRow({
            label: t('spotify.liveOnlyLabel'),
            desc: !redeem.enabled
              ? t('spotify.redeem.liveOnlyDisabled')
              : redeem.allowOffline ? t('spotify.redeem.liveOnlyOff') : t('spotify.redeem.liveOnlyOn'),
            descId: 'spotify-redeem-live-desc',
            checked: !redeem.allowOffline,
            disabled: !redeem.enabled,
            onchange: (liveOnly) => { redeem.allowOffline = !liveOnly; redeemToggled(); }
          })}
        </form>
        <div class="reward-slot">
          <SpotifyRewardRow
            {redeem}
            expanded={inspector.isOpen}
            onExpand={openReward}
            onDelete={() => (deletePending = true)}
          />
        </div>
      </section>

      <div
        id="spotify-editor"
        class="bb-collapse reward-collapse"
        class:is-open={inspector.isOpen}
        inert={!inspector.isOpen}
      >
        <div>
          {#if draft}
            <form
              class="reward-form"
              method="POST"
              action="?/saveReward"
              novalidate
              use:enhance={saveSubmit}
              bind:this={formEl}
            >
              {@render spotifyScopeWarning(true)}
              <SpotifyRewardEditor bind:draft attempted={validationAttempted} />
              <EditorFooter
                status={inspector.status}
                dirty={inspector.dirty}
                canSave={canSave && !busy}
                saveLabel={isNew ? t('spotify.reward.create') : t('spotify.saveChanges')}
                cancelLabel={t('common.cancel')}
                savingLabel={t('spotify.saving')}
                savedLabel={t('spotify.saved')}
                errorLabel={t('spotify.toast.saveFailed')}
                dirtyLabel={t('spotify.unsavedChanges')}
                onCancel={closeInspector}
              />
            </form>
          {/if}
        </div>
      </div>
    </div>

    <div hidden={section !== 'limits'}>
      <form method="POST" action="?/quotas" class="quotas" use:enhance={quotasSubmit}>
        <section class="settings-row">
          <div class="path-head">
            <Heading level={5} as="h2"><span class="path-title"><FlowIcon name="lanes" size={20} />{t('spotify.quota.title')}</span></Heading>
            <Text size="sm" tone="muted">{t('spotify.quota.help')}</Text>
          </div>
          <div class="quota-grid">
            {#each SPOTIFY_QUOTA_TIERS as tier (tier)}
              <Field label={t(QUOTA_LABEL_KEYS[tier])}>
                <Input
                  fill
                  name={`quota_${tier}`}
                  type="number"
                  min={1}
                  step={1}
                  placeholder={t('spotify.quota.unlimited')}
                  bind:value={quotaDraft[tier]}
                />
              </Field>
            {/each}
          </div>
        </section>
        <section class="settings-row">
          <div class="path-head">
            <Heading level={5} as="h2">{t('spotify.quota.queueLength')}</Heading>
            <div id="queue-limit-hint">
              <Text size="sm" tone="muted">{t('spotify.quota.queueLengthHint')}</Text>
            </div>
          </div>
          <div class="quota-grid">
            <Input
              fill
              name="max_depth"
              aria-label={t('spotify.quota.queueLength')}
              aria-describedby="queue-limit-hint"
              type="number"
              min={1}
              step={1}
              placeholder={t('spotify.quota.unlimited')}
              bind:value={depthDraft}
            />
          </div>
        </section>
        <section class="settings-row">
          <div class="path-head">
            <Heading level={5} as="h2">{t('spotify.rules.title')}</Heading>
            <Text size="sm" tone="muted">{t('spotify.rules.help')}</Text>
          </div>
          <div class="rules">
            <div class="quota-grid rule-counts">
              <Field label={t('spotify.rules.perArtist')}>
                <Input fill name="max_per_artist" type="number" min={1} step={1} placeholder={t('spotify.quota.unlimited')} bind:value={rulesDraft.maxPerArtist} />
              </Field>
              <Field label={t('spotify.rules.minutes')}>
                <Input fill name="max_minutes" type="number" min={1} step={1} placeholder={t('spotify.quota.unlimited')} bind:value={rulesDraft.maxMinutes} />
              </Field>
            </div>
            <input type="hidden" name="refuse_explicit" value={rulesDraft.refuseExplicit ? 'on' : ''} />
            <input type="hidden" name="refuse_duplicates" value={rulesDraft.refuseDuplicates ? 'on' : ''} />
            <SwitchRow control="end" bind:checked={rulesDraft.refuseExplicit} label={t('spotify.rules.explicitLabel')} hint={t('spotify.rules.explicitHint')} hintId="rule-explicit-hint" />
            <SwitchRow control="end" bind:checked={rulesDraft.refuseDuplicates} label={t('spotify.rules.duplicateLabel')} hint={t('spotify.rules.duplicateHint')} hintId="rule-duplicate-hint" />
          </div>
        </section>
        <div class="limit-save">
          {#if quotaDirty}<Text size="sm" tone="muted">{t('spotify.unsavedChanges')}</Text>{/if}
          <Button variant="secondary" type="submit" busy={quotaSaving} disabled={!quotaDirty}>{t('spotify.quota.save')}</Button>
        </div>
      </form>
    </div>

    <div hidden={section !== 'blocked'}>
      <SpotifyBlockedCard {blocklist} {bannedViewers} busy={listEdit !== null} onEdit={editList} />
    </div>

    {#if songCommands.length}
      <div hidden={section !== 'commands'}>
        <DeckList plain>
          <ModuleCommandList
            moduleId={MOD.songqueue}
            commands={songCommands}
            sectionId="song-commands"
            headingId="spotify-cmds-h"
            disabledTriggers={triggers.value}
            status={triggers.status}
            onDisabledTriggersChange={triggers.save}
          />
        </DeckList>
      </div>
    {/if}

    <div hidden={section !== 'connection'}>
      <SpotifyConnectionCard
        bind:this={connectionCard}
        invalidClient={feedback.invalidClient}
        {app}
        {scopeGap}
        {grantRevoked}
        redirectUri={data.redirectUri ?? ''}
        handoffUrl={data.handoffUrl ?? ''}
        onRemoveApp={() => (connectionAction = 'clearApp')}
        onDisconnect={() => (connectionAction = 'disconnect')}
      />
    </div>
  </div>
</section>
{/if}

<ConfirmDialog
  open={discard.open}
  title={t('spotify.discardTitle')}
  body={t('spotify.discardBody')}
  confirmLabel={t('spotify.discard')}
  cancelLabel={t('spotify.keepEditing')}
  onCancel={discard.cancel}
  onConfirm={discard.confirm}
  tone="danger"
/>

<ConfirmDialog
  open={connectionAction !== null}
  title={t(connectionAction === 'clearApp' ? 'spotify.app.removeTitle' : 'spotify.connection.disconnectTitle')}
  body={t(connectionAction === 'clearApp' ? 'spotify.app.removeWarning' : 'spotify.connection.disconnectBody')}
  confirmLabel={t(connectionAction === 'clearApp' ? 'spotify.app.remove' : 'spotify.connection.disconnect')}
  cancelLabel={t('spotify.app.cancel')}
  busyLabel={t('spotify.saving')}
  busy={connectionBusy}
  onCancel={() => (connectionAction = null)}
  onConfirm={() => connectionForm?.requestSubmit()}
  tone="danger"
/>
<ConfirmDialog
  open={removal.length > 0}
  title={t('spotify.queue.removeTitle', { count: removal.length })}
  body={t('spotify.queue.removeBody')}
  confirmLabel={t('spotify.queue.remove')}
  busy={removing}
  onCancel={() => (removal = [])}
  onConfirm={() => removeForm?.requestSubmit()}
  tone="danger"
/>
<form method="POST" action="?/unqueue" use:enhance={removeSubmit} bind:this={removeForm} hidden>
  <input type="hidden" name="requests" value={JSON.stringify(removal)} />
</form>
<form method="POST" action={`?/${listEdit?.action ?? 'block'}`} use:enhance={listSubmit} bind:this={listForm} hidden>
  <input type="hidden" name="entries" value={JSON.stringify(listEdit?.entries ?? [])} />
</form>
<form method="POST" action="?/skip" use:enhance={skipSubmit} bind:this={skipForm} hidden></form>
<form method="POST" action={connectionAction === 'clearApp' ? '?/clearApp' : '?/disconnect'} use:enhance={connectionSubmit} bind:this={connectionForm} hidden></form>

<ConfirmDialog
  open={deletePending}
  title={t('spotify.delete.title')}
  body={t('spotify.delete.body', { name: redeem.reward?.title || t('spotify.reward.thisReward') })}
  confirmLabel={t('spotify.delete.confirm')}
  cancelLabel={t('spotify.delete.cancel')}
  busy={deleting}
  onCancel={() => (deletePending = false)}
  onConfirm={() => deleteForm?.requestSubmit()}
  tone="danger"
/>
<form method="POST" action="?/deleteReward" use:enhance={deleteSubmit} bind:this={deleteForm} hidden></form>

<style>
  .requests {
    container-type: inline-size;
    --song-gap: clamp(32px, 4vw, 64px);
    --song-rule: 1px solid rgba(var(--bb-white-rgb), .12);
  }
  .master { width: min(100cqw, 390px); }
  .setup { padding-top: 12px; display: grid; grid-template-columns: minmax(0, 1fr); gap: 28px; }
  .path-head { display: grid; gap: 8px; margin-bottom: 24px; }
  .path-title { display: inline-flex; align-items: center; gap: 12px; }
  .enable-row { margin-bottom: 20px; }
  .song-picker { display: none; }
  .settings-row + .settings-row {
    margin-top: 28px;
    padding-top: 28px;
    border-top: var(--song-rule);
  }
  .settings-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 2fr);
    column-gap: var(--song-gap);
    align-items: start;
  }
  .settings-row .path-head { grid-row: 1 / span 3; }
  .reward-collapse { grid-column: 1 / -1; }
  .reward-form { display: grid; grid-template-columns: minmax(0, 1fr); gap: 20px; padding-top: 24px; min-height: 0; }
  .reward-slot { padding-top: 4px; }
  .perm-hint { padding-block: 8px 14px; }
  .quotas { --field-mb: 0; }
  .quota-grid {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 16px;
    align-items: end;
  }
  .rules { display: grid; grid-template-columns: minmax(0, 1fr); gap: 20px; }
  .rule-counts { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .limit-save { display: flex; align-items: center; justify-content: end; gap: 16px; margin-top: 24px; }
  @container (max-width: 900px) {
    .settings-row { grid-template-columns: minmax(0, 1fr); }
    .settings-row .path-head { grid-row: auto; }
  }
  @container (max-width: 700px) {
    .quota-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
    .song-nav { display: none; }
    .song-picker { display: block; }
  }
</style>
