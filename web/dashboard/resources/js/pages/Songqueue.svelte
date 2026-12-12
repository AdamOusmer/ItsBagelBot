<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { enhance, type ActionResult, type SubmitFunction } from '$app/forms';
  import { reloadPage } from '$app/navigation';
  import { onMount, untrack } from 'svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import PageToolbar from '@bagel/ui/svelte/PageToolbar.svelte';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import EditorFooter from '@bagel/ui/svelte/EditorFooter.svelte';
  import InspectorSurface from '@bagel/ui/svelte/InspectorSurface.svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import DeckLayout from '@bagel/ui/svelte/DeckLayout.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import TwitchReconnect from '#lib/components/shared/TwitchReconnect.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import SwitchRow from '@bagel/ui/svelte/SwitchRow.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { focusFirstInvalid } from '@bagel/ui/svelte/forms';
  import { guardEdits } from '@bagel/kit/inertia';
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
  import { createInspector } from '@bagel/ui/svelte/inspector';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import type { QueueView } from '#lib/wire/songqueue';
  import SpotifySetup from '#lib/components/spotify/SpotifySetup.svelte';
  import { SPOTIFY_ERROR_KEYS, SPOTIFY_WARNING_KEYS } from '#lib/components/spotify/spotify-setup';
  import SpotifyConnectionCard from '#lib/components/spotify/SpotifyConnectionCard.svelte';
  import SpotifyQueueCard from '#lib/components/spotify/SpotifyQueueCard.svelte';
  import SpotifyRewardRow from '#lib/components/spotify/SpotifyRewardRow.svelte';
  import ModuleCommandList from '#lib/components/modules/ModuleCommandList.svelte';
  import { createTriggerToggle, reseedOnChange } from '#lib/client-actions.svelte';
  import { rebaseSongqueueDraft } from '#lib/songqueue-drafts';
  import { warmOnIntent } from '#lib/warm-on-intent';
  import Divider from '@bagel/ui/svelte/Divider.svelte';
  import '@bagel/ui/styles/elements/collapse.css';
  const loadSpotifyRewardEditor = () => import('#lib/components/spotify/SpotifyRewardEditor.svelte');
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

  type Limits = Record<(typeof SPOTIFY_QUOTA_TIERS)[number] | 'maxDepth', number | string | null>;
  const limitFields = { everyone: 'quota_everyone', sub: 'quota_sub', vip: 'quota_vip', mod: 'quota_mod', maxDepth: 'max_depth' } as const;
  const limitsFrom = (quotas: SpotifyQuotas, maxDepth: number | null): Limits => ({
    everyone: quotas.everyone ?? null,
    sub: quotas.sub ?? null,
    vip: quotas.vip ?? null,
    mod: quotas.mod ?? null,
    maxDepth
  });

  // svelte-ignore state_referenced_locally
  let enabled = $state<boolean>(data.enabled ?? false);
  // svelte-ignore state_referenced_locally
  let connected = $state<boolean>(data.connected ?? false);
  const scopeGap = $derived<string[]>(data.scopeGap ?? []);
  const grantRevoked = $derived<boolean>(data.needsReconnect ?? false);
  // svelte-ignore state_referenced_locally
  let sr = $state<SpotifySrConfig>(data.sr ?? blankSpotifySr());
  // svelte-ignore state_referenced_locally
  let redeem = $state<SpotifyRedeemConfig>(data.redeem ?? blankSpotifyRedeem());
  const redeemHint = $derived(!redeem.rewardId
    ? 'spotify.reward.noRewardBody'
    : !enabled ? 'spotify.masterHintOff' : redeem.enabled ? 'spotify.redeem.enableOn' : 'spotify.redeem.enableOff');
  // svelte-ignore state_referenced_locally
  let savedSr = $state<SpotifySrConfig>(data.sr ?? blankSpotifySr());
  // svelte-ignore state_referenced_locally
  let savedRedeemPath = $state(redeemPath(data.redeem ?? blankSpotifyRedeem()));
  // svelte-ignore state_referenced_locally
  let savedLimits = $state(limitsFrom(data.quotas ?? blankSpotifyQuotas(), data.maxDepth ?? null));
  // svelte-ignore state_referenced_locally
  let limits = $state<Limits>({ ...savedLimits });
  // svelte-ignore state_referenced_locally
  let app = $state<{ present: boolean; clientId: string }>(data.app ?? { present: false, clientId: '' });
  // svelte-ignore state_referenced_locally
  let queue = $state<QueueView | null>(data.queue ?? null);
  // svelte-ignore state_referenced_locally
  let queueAt = $state(Date.now());
  const quotaDirty = $derived(Object.keys(limitFields).some((key) => {
    const field = key as keyof Limits;
    return String(limits[field] ?? '') !== String(savedLimits[field] ?? '');
  }));

  function applyLimits(next: Limits, baseline = savedLimits) {
    limits = rebaseSongqueueDraft(limits, baseline, next);
    savedLimits = next;
  }

  reseedOnChange(() => data.enabled, (next) => { enabled = next ?? false; });
  reseedOnChange(() => data.connected, (next) => { connected = next ?? false; });
  reseedOnChange(() => data.app, (next) => { app = next ?? { present: false, clientId: '' }; });
  reseedOnChange(() => data.sr, (next) => untrack(() => {
    savedSr = next ?? blankSpotifySr();
    if (!srSync.busy) sr = { ...savedSr };
  }));
  reseedOnChange(() => data.redeem, (next) => untrack(() => {
    const incoming = next ?? blankSpotifyRedeem();
    savedRedeemPath = redeemPath(incoming);
    redeem = redeemSync.busy ? { ...incoming, ...redeemPath(redeem) } : incoming;
    rebaseReward(incoming);
  }));
  reseedOnChange(() => data.quotas, (next) => untrack(() => {
    applyLimits(limitsFrom(next ?? blankSpotifyQuotas(), data.maxDepth ?? null));
  }));
  reseedOnChange(() => data.maxDepth, (next) => untrack(() => {
    applyLimits({ ...savedLimits, maxDepth: next ?? null });
  }));
  reseedOnChange(() => data.queue, (next) => {
    queue = next ?? null;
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

  type SongQueueActionOk = ActionOk & { missingScope?: boolean; missingSpotifyScope?: boolean };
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

  let queueBusy = false;
  let queueRefreshing = $state(false);
  async function refreshQueue(manual: boolean) {
    if (queueBusy) return;
    queueBusy = true;
    queueRefreshing = manual;
    try {
      const res = await fetch('/songqueue/queue', { headers: { accept: 'application/json' } });
      if (!res.ok) throw new Error(String(res.status));
      const body = (await res.json()) as { queue: QueueView | null };
      if (body.queue) {
        queue = body.queue;
        queueAt = Date.now();
      }
    } catch {
      if (manual) toast('danger', t('spotify.degraded'));
    } finally {
      queueBusy = false;
      queueRefreshing = false;
    }
  }

  const SKIP_ERROR_KEYS: Record<string, string> = {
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
      const payload = actionPayload<SongQueueActionOk & { code?: string }>(result);
      if (isOk(result, payload)) {
        toast('success', t('spotify.queue.skipped'));
        setTimeout(() => void refreshQueue(false), SKIP_REFRESH_MS);
        return;
      }
      const key = payload?.code ? SKIP_ERROR_KEYS[payload.code] : undefined;
      if (key) toast('danger', t(key));
      else reportFailure(payload, t('spotify.queue.skipFailed'));
    };
  };

  onMount(() => {
    const poll = setInterval(() => {
      if (!document.hidden) void refreshQueue(false);
    }, QUEUE_POLL_MS);
    return () => clearInterval(poll);
  });

  function settle(opts: {
    fail: string;
    ok?: string;
    settled?: (ok: boolean) => boolean | void;
    onFail?: () => void;
    onOk?: () => void;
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
      await reloadPage();
    };
  }

  function rememberApp(clientId: string) {
    app = { present: true, clientId };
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

  function settingsSubmit<T>(sync: ReturnType<typeof createPathSync>, opts: {
    snapshot: () => T;
    fields: (value: T) => Record<string, string>;
    acknowledge: (value: T) => void;
    fail: string;
    ok?: string;
    revert: () => void;
  }): SubmitFunction {
    return ({ formData }) => {
      const submitted = opts.snapshot();
      for (const [name, value] of Object.entries(opts.fields(submitted))) formData.set(name, value);
      return settle({
        fail: opts.fail,
        ok: opts.ok,
        settled: (ok) => {
          if (ok) opts.acknowledge(submitted);
          return sync.settle();
        },
        onFail: () => { if (!sync.busy) opts.revert(); }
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
      settle() {
        inFlight = false;
        const needsSubmit = queued;
        queued = false;
        return !needsSubmit || !submit();
      }
    };
  }

  const srSync = createPathSync(() => srForm);
  const redeemSync = createPathSync(() => redeemForm);
  const srChanged = () => srSync.trigger();
  const redeemToggled = () => redeemSync.trigger();

  const srSubmit = settingsSubmit(srSync, {
    snapshot: () => ({ ...sr }),
    fields: (sr) => ({
      sr_enabled: sr.enabled ? 'on' : '',
      sr_allow_offline: sr.allowOffline ? 'on' : '',
      perm: sr.perm
    }),
    acknowledge: (value) => { savedSr = value; },
    fail: t('spotify.sr.saveFailed'),
    ok: t('spotify.sr.saved'),
    revert: () => { sr = { ...savedSr }; }
  });

  function redeemPath({ enabled, allowOffline }: SpotifyRedeemConfig) {
    return { enabled, allowOffline };
  }

  const redeemToggleSubmit = settingsSubmit(redeemSync, {
    snapshot: () => redeemPath(redeem),
    fields: (redeem) => ({
      redeem_enabled: redeem.enabled ? 'on' : '',
      redeem_allow_offline: redeem.allowOffline ? 'on' : ''
    }),
    acknowledge: (value) => { savedRedeemPath = value; },
    fail: t('spotify.masterFail'),
    revert: () => { redeem = { ...redeem, ...savedRedeemPath }; }
  });

  let quotaSaving = $state(false);
  const quotasSubmit: SubmitFunction = ({ cancel, formData }) => {
    if (quotaSaving || !quotaDirty) return cancel();
    const submitted = { ...limits };
    const saved = { ...submitted };
    for (const key of Object.keys(limitFields) as (keyof Limits)[]) {
      const value = formData.get(limitFields[key]);
      saved[key] = value ? Number(value) : null;
    }
    quotaSaving = true;
    return settle({
      fail: t('spotify.quota.saveFailed'),
      ok: t('spotify.quota.saved'),
      settled: () => { quotaSaving = false; },
      onOk: () => applyLimits(saved, submitted)
    });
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
    draft = null;
  }
  const discard = guardEdits(() => inspector.dirty, { onDiscard: doClose });

  function rebaseReward(incoming: SpotifyRedeemConfig) {
    if (busy) return;
    const committed = inspector.state.committed;
    if (!draft || !committed) return;
    const next = spotifyDraftFor(incoming, t('spotify.reward.defaultTitle'));
    const rebased = rebaseSongqueueDraft(draft, committed, next);
    inspector.rebase(next);
    draft = rebased;
    inspector.edit(rebased);
  }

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
      await reloadPage();
    } finally {
      statusRetrying = false;
    }
  }

  const saveSubmit: SubmitFunction = (input) => {
    if (!draft || busy) {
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
    const complete = settle({
      fail: t('spotify.toast.saveFailed'),
      ok: t('spotify.toast.saved'),
      settled: (ok) => {
        if (requestId) inspector.resolved(requestId, { type: ok ? 'success' : 'error' });
      }
    });
    return async (result) => {
      await complete(result);
      busy = false;
      if (isOk(result.result, actionPayload(result.result))) rebaseReward(data.redeem ?? blankSpotifyRedeem());
    };
  };

  let deletePending = $state(false);
  let deleting = $state(false);
  let deleteForm = $state<HTMLFormElement | null>(null);

  const deleteSubmit: SubmitFunction = ({ cancel }) => {
    if (deleting || busy) return cancel();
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

{#snippet head()}
  <PageHead eyebrow={t('spotify.eyebrow')} description={t('spotify.description')}>
    {t('spotify.titlePre')} <em>{t('spotify.titleEm')}</em>
  </PageHead>
{/snippet}

{#snippet authorizationWarnings(inEditor: boolean)}
  {#if missingScope}
    <TwitchReconnect message={t('spotify.connection.twitchScopeGap')} label={t('spotify.connection.reconnectTwitchCta')} />
  {/if}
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
      hint={opts.desc}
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
    onAppSaved={rememberApp}
    name={data.displayName}
    {connected}
    setup={{
      app,
      redirectUri: data.redirectUri ?? '',
      handoffUrl: data.handoffUrl ?? '',
      error: data.errorSlug ? t(SPOTIFY_ERROR_KEYS[data.errorSlug] ?? 'spotify.errors.oauth') : '',
      warning: data.connectWarning ? t(SPOTIFY_WARNING_KEYS[data.connectWarning]) : ''
    }}
  />
{:else}
<section class="screen active" use:warmOnIntent={[loadSpotifyRewardEditor]}>
  {@render head()}

  {#if data.errorSlug && SPOTIFY_ERROR_KEYS[data.errorSlug]}
    <AlertBanner tone="warning">{t(SPOTIFY_ERROR_KEYS[data.errorSlug])}</AlertBanner>
  {/if}

  {#if data.connectWarning === 'owner_premium'}
    <AlertBanner tone="warning">{t('spotify.errors.connectOwnerPremium')}</AlertBanner>
  {:else if data.connectWarning === 'not_registered'}
    <AlertBanner tone="warning">
      {t('spotify.errors.connectNotRegistered')}
      {#snippet actions()}
        <ButtonLink variant="primary" href="https://developer.spotify.com/dashboard" target="_blank" rel="noopener noreferrer">{t('spotifySetup.developer')} ↗</ButtonLink>
      {/snippet}
    </AlertBanner>
  {/if}

  {#if !inspector.isOpen}
    {@render authorizationWarnings(false)}
  {/if}

  <PageToolbar>
    {#snippet leading()}
      <MasterToggle
        action="?/toggle"
        bind:enabled
        label={t('spotify.masterLabel')}
        hint={enabled ? t('spotify.masterHintOn') : t('spotify.masterHintOff')}
        ariaLabel={t('spotify.masterAria')}
        failMessage={t('spotify.masterFail')}
      />
    {/snippet}
  </PageToolbar>

  <div class="setup">
    <SpotifyConnectionCard
      bind:this={connectionCard}
      onAppSaved={rememberApp}
      {app}
      {scopeGap}
      {grantRevoked}
      redirectUri={data.redirectUri ?? ''}
      handoffUrl={data.handoffUrl ?? ''}
      onRemoveApp={() => (connectionAction = 'clearApp')}
      onDisconnect={() => (connectionAction = 'disconnect')}
    />

    <SpotifyQueueCard
      {queue}
      updatedAt={queueAt}
      refreshing={queueRefreshing}
      {skipping}
      requestsEnabled={enabled}
      srEnabled={sr.enabled}
      redeemEnabled={redeem.enabled && !!redeem.rewardId}
      onRefresh={() => refreshQueue(true)}
      onSkip={() => skipForm?.requestSubmit()}
      onEnableSr={enableSr}
    />

    <div class="paths" class:inspecting={inspector.isOpen}>
      <Card>
        <div class="path-head">
          <Heading level={6} as="h2">{t('spotify.sr.title')}</Heading>
          <Text size="sm" tone="muted">{t('spotify.sr.help')}</Text>
        </div>
        <form method="POST" action="?/sr" use:enhance={srSubmit} bind:this={srForm}>
          {@render enableRow({
            label: t('spotify.sr.enableLabel'),
            desc: enabled && sr.enabled ? t('spotify.sr.enableOn') : t(enabled ? 'spotify.sr.enableOff' : 'spotify.masterHintOff'),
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
          <div class="bb-collapse" class:is-open={!sr.enabled} aria-hidden={sr.enabled} inert={sr.enabled}>
            <div><div class="perm-hint"><Text size="xs" tone="muted">{t('spotify.sr.permOffHint')}</Text></div></div>
          </div>
        </form>

        <form method="POST" action="?/quotas" use:enhance={quotasSubmit}>
          <div class="path-head quota-head">
            <Heading level={6} as="h3">{t('spotify.quota.title')}</Heading>
            <Text size="sm" tone="muted">{t('spotify.quota.help')}</Text>
          </div>
          <div class="quota-grid">
            {#each SPOTIFY_QUOTA_TIERS as tier (tier)}
              <Field label={t(QUOTA_LABEL_KEYS[tier])}>
                <Input
                  fill
                  name={limitFields[tier]}
                  type="number"
                  min={1}
                  step={1}
                  placeholder={t('spotify.quota.unlimited')}
                  bind:value={() => limits[tier], (value) => (limits[tier] = value ?? null)}
                />
              </Field>
            {/each}
          </div>
          <div class="quota-grid depth-grid">
            <Field label={t('spotify.quota.queueLength')} hint={t('spotify.quota.queueLengthHint')}>
              <Input
                fill
                name="max_depth"
                type="number"
                min={1}
                step={1}
                placeholder={t('spotify.quota.unlimited')}
                bind:value={() => limits.maxDepth, (value) => (limits.maxDepth = value ?? null)}
              />
            </Field>
          </div>
          <Button variant="secondary" type="submit" busy={quotaSaving} disabled={!quotaDirty}>{t('spotify.quota.save')}</Button>
        </form>
      </Card>

      <DeckLayout inspecting={inspector.isOpen} width="440px">
        <Card>
          <div class="path-head">
            <Heading level={6} as="h2">{t('spotify.redeem.title')}</Heading>
            <Text size="sm" tone="muted">{t('spotify.redeem.help')}</Text>
          </div>
          <form method="POST" action="?/redeemToggle" use:enhance={redeemToggleSubmit} bind:this={redeemForm}>
            {@render enableRow({
              label: t('spotify.redeem.enableLabel'),
              desc: t(redeemHint),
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
          <Divider flush />
          <div class="reward-slot">
            <SpotifyRewardRow
              {redeem}
              expanded={inspector.isOpen}
              onExpand={openReward}
              onDelete={() => (deletePending = true)}
            />
          </div>
        </Card>

        {#if inspector.isOpen && draft}
          <InspectorSurface
            open
            title={redeem.reward?.title || t('spotify.reward.thisReward')}
            controls="spotify-editor"
            closeLabel={t('spotify.reward.closeEditor')}
            onClose={closeInspector}
          >
            <form
              method="POST"
              action="?/saveReward"
              novalidate
              use:enhance={saveSubmit}
              class="inspector-form"
              bind:this={formEl}
            >
              <Scroller fill padding="16px" smooth>
                {@render authorizationWarnings(true)}
                {#await loadSpotifyRewardEditor() then { default: SpotifyRewardEditor }}
                  <SpotifyRewardEditor
                    bind:draft
                    canDelete={!isNew}
                    {busy}
                    attempted={validationAttempted}
                    onRequestDelete={() => (deletePending = true)}
                  />
                {/await}
              </Scroller>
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
          </InspectorSurface>
        {/if}
      </DeckLayout>
    </div>
  </div>

  {#if songCommands.length}
    <div class="cmd-block">
      <DeckList>
        <ModuleCommandList
          moduleId="songqueue"
          commands={songCommands}
          headingId="spotify-cmds-h"
          disabledTriggers={triggers.value}
          status={triggers.status}
          onDisabledTriggersChange={triggers.save}
        />
      </DeckList>
    </div>
  {/if}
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
  .quota-head {
    margin-top: 18px;
  }
  .quota-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
    gap: 10px;
    margin-bottom: 10px;
  }
  .depth-grid {
    grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
  }

  .setup { display: grid; gap: 16px; }

  .path-head { display: grid; gap: 6px; margin: 0 0 14px; }

  .enable-row { margin-bottom: 14px; }

  .paths {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 16px;
    align-items: start;
  }
  .reward-slot {
    margin: 0 -4px;
    padding-top: 4px;
  }
  @media (min-width: 1080px) {
    .paths { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); }
    .paths.inspecting { grid-template-columns: minmax(0, 1fr); }
  }

  .perm-hint { padding-block: 8px 14px; }

  .inspector-form { display: flex; flex-direction: column; min-height: 0; flex: 1; }

  .cmd-block { margin-top: 32px; }
</style>
