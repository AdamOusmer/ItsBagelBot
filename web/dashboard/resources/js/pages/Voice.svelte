<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import BetaLabel from '#lib/components/shared/BetaLabel.svelte';
  import { untrack } from 'svelte';
  import { type SubmitFunction } from '$app/forms';
  import { beforeNavigate, invalidateAll } from '$app/navigation';
  import { getI18n } from '@bagel/kit/i18n/context';
  import {
    alertVoiceKeys, DEFAULT_VOICE, MAX_CLIP_SECONDS, type CloudVoice, type VoiceAlertKind
  } from '@bagel/kit/voice-plan';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import type { SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import PageNotice from '#lib/components/shared/PageNotice.svelte';
  import { VOICE_SETTLE_MS, voiceOptions } from '#lib/components/voice/voice-options';
  import { Autosave } from '#lib/autosave.svelte';
  import VoiceBlocksCard from '#lib/routes/voice/VoiceBlocksCard.svelte';
  import { utcDateTime } from '#lib/routes/voice/voice-settings';
  import VoiceAlertsCard from '#lib/routes/voice/VoiceAlertsCard.svelte';
  import VoiceChannelPointsCard from '#lib/routes/voice/VoiceChannelPointsCard.svelte';
  import VoiceChatCommandCard from '#lib/routes/voice/VoiceChatCommandCard.svelte';
  import VoiceOverlayCard from '#lib/routes/voice/VoiceOverlayCard.svelte';
  import VoiceSettingsCard from '#lib/routes/voice/VoiceSettingsCard.svelte';
  import VoiceStage from '#lib/routes/voice/VoiceStage.svelte';
  import VoiceLocked from '#lib/routes/voice/VoiceLocked.svelte';
  import { page } from '$app/state';
  import type { VoiceActionData, VoicePageData } from '#lib/wire/voice';

  let data: VoicePageData = $props();
  const form: VoiceActionData = $derived(page.form as VoiceActionData);
  const { t } = getI18n();
  const options = voiceOptions(t);

  const allowance = $derived(data.readOnly ? null : data.allowance);
  const overlay = $derived(data.readOnly ? null : data.overlay);
  const safety = $derived(data.readOnly ? null : data.safety);
  const sections = $derived([
    { value: 'setup', label: t('voice.sections.setup') },
    { value: 'alerts', label: t('voice.sections.alerts') },
    ...(data.command ? [{ value: 'chat', label: t('voice.sections.chat') }] : []),
    ...(safety ? [{ value: 'safety', label: t('voice.sections.safety') }] : [])
  ]);
  let selected = $state('setup');
  const section = $derived(data.alerts && sections.some(item => item.value === selected) ? selected : 'setup');
  const pausedUntil = $derived(safety?.pausedUntil ?? 0);
  const paused = $derived(pausedUntil > Date.now());
  const pausedTimes = utcDateTime(getI18n().locale);
  const pausedCopy = $derived(paused ? t('voice.paused', { time: pausedTimes.format(new Date(pausedUntil)) }) : '');

  function loadedValues(): Record<string, string> & { voice: CloudVoice } {
    return {
      ...data.alerts?.config,
      voice: overlay?.settings.voice || DEFAULT_VOICE,
      max_seconds: String(overlay?.settings.max_seconds ?? MAX_CLIP_SECONDS)
    };
  }

  let values = $state(untrack(loadedValues));

  let savedVoice = untrack(() => values.voice);

  function loadedCommand(): Record<string, string> {
    const command = data.readOnly ? null : data.command;
    return { ...command?.config, enabled: String(command?.enabled ?? false) };
  }

  let commandValues = $state(untrack(loadedCommand));
  type VoiceAction = 'rotateOverlay' | 'testAlert';
  let pending = $state<VoiceAction | null>(null);
  let overlayUrl = $state(untrack(() => form?.overlayUrl));
  let overlayError = $state(untrack(() => form?.overlayError));

  const alertsRevision = $derived(data.alerts?.revision ?? 0);
  const commandRevision = $derived((data.readOnly ? null : data.command)?.revision ?? 0);

  function loadAlerts() {
    values = loadedValues();
    savedVoice = values.voice;
  }

  function loadCommand() {
    commandValues = loadedCommand();
  }

  const autosave = new Autosave({
    revision: untrack(() => alertsRevision),
    onConflict: async () => {
      await invalidateAll();
      loadAlerts();
      autosave.reset(alertsRevision);
    },
    text: { failed: () => t('voice.saveFailed'), conflict: () => t('voice.conflict') },
    detail: (reply) => reply.error
  });

  const commandSave = new Autosave({
    action: 'saveCommand',
    revision: untrack(() => commandRevision),
    onConflict: async () => {
      await invalidateAll();
      loadCommand();
      commandSave.reset(commandRevision);
    },
    text: { failed: () => t('voice.saveFailed'), conflict: () => t('voice.conflict') },
    detail: (reply) => reply.error
  });

  $effect(() => {
    const [alerts, command] = [alertsRevision, commandRevision];
    untrack(() => {
      autosave.adopt(alerts, loadAlerts);
      commandSave.adopt(command, loadCommand);
    });
  });

  async function changeCommand(key: string, value: string) {
    const before = commandValues[key] ?? '';
    if (value === before) return;
    await commandSave.change(key, { value, before, apply: (next) => (commandValues[key] = next) });
  }

  const overrides = $derived([{ value: '', label: t('voice.useDefault', { voice: values.voice }) }, ...options]);

  async function change(key: string, value: string) {
    const before = values[key] ?? '';
    if (value === before) return;
    await autosave.change(key, { value, before, apply: (next) => (values[key] = next) });
  }

  function selectVoice(voice: CloudVoice) {
    values.voice = voice;
    const unchanged = savedVoice === voice && autosave.status.voice !== 'saving';
    autosave.schedule('voice', unchanged ? null : { voice }, VOICE_SETTLE_MS, (outcome) => {
      if (outcome === 'saved') savedVoice = voice;
      if (outcome === 'failed' && values.voice === voice) values.voice = savedVoice;
    });
  }

  function alertStatus(kind: VoiceAlertKind): SaveState {
    const states = Object.values(alertVoiceKeys(kind)).map((key) => autosave.status[key] ?? 'idle');
    return (['saving', 'error', 'saved'] as const).find((state) => states.includes(state)) ?? 'idle';
  }

  const PAUSED_REASONS = ['inactive', 'banned'];
  const ready = $derived(!!allowance && !PAUSED_REASONS.includes(allowance.reason));

  let side = $state<HTMLElement>();
  let sideTop = $state(0);

  $effect(() => {
    if (!side) return;
    const element = side;
    const measure = () => {
      element.style.position = 'static';
      sideTop = element.getBoundingClientRect().top + scrollY;
      element.style.position = '';
    };
    measure();
    addEventListener('resize', measure);
    return () => removeEventListener('resize', measure);
  });

  beforeNavigate(() => {
    void autosave.flush();
    void commandSave.flush();
  });

  $effect(() => {
    if (form?.testAlertSent) toast('success', untrack(() => t('voice.testSent')));
    if (form?.testAlertError) toast('danger', form.testAlertError);
  });

  async function voiceReady() {
    const selected = values.voice;
    await autosave.flush();
    return selected === values.voice && selected === savedVoice;
  }

  const submitVoice = (action: VoiceAction): SubmitFunction => async ({ cancel }) => {
    if (pending) return cancel();
    pending = action;
    if (action === 'rotateOverlay') overlayError = undefined;
    if (action === 'testAlert' && !await voiceReady()) {
      pending = null;
      return cancel();
    }
    return async ({ update, result }) => {
      try {
        if (result.type === 'success' && typeof result.data?.overlayUrl === 'string') overlayUrl = result.data.overlayUrl;
        if (result.type === 'failure' && typeof result.data?.overlayError === 'string') overlayError = result.data.overlayError;
        if (result.type === 'error' && action === 'testAlert') {
          toast('danger', t('voice.testFailed'));
          return;
        }
        await update({ reset: false, invalidateAll: false });
      } finally {
        pending = null;
      }
    };
  };
  const submitOverlay = submitVoice('rotateOverlay');
  const submitTestAlert = submitVoice('testAlert');
</script>

<svelte:head><title>{t('nav.voice')}</title></svelte:head>

{#snippet title()}
  <PageHead>
    <span class="page-title">
      <bb-fit class="page-title-copy"><span data-fit="">{t('nav.voice')}</span></bb-fit>
      <BetaLabel premium />
    </span>
  </PageHead>
{/snippet}

{#if data.locked}
  <VoiceLocked />
{:else if ready && allowance}
  <section class="screen active split">
    <aside class="split-side" bind:this={side} style="--side-top: {sideTop}px">
      <div class="voice-title">{@render title()}</div>
      <div class="voice-stage" class:away={section !== 'setup'}>
        <VoiceStage {allowance} voice={values.voice} onVoice={selectVoice} />
      </div>
    </aside>
    <div class="split-main">
      <div class="voice-nav">
        <PageNotice tone="warning" visible={paused} gap="var(--bb-space-4)">{pausedCopy}</PageNotice>
        {#if data.alerts}
          <SegmentedControl even plain options={sections} label={t('nav.voice')} value={section}
            onValueChange={(value) => (selected = value)} />
        {/if}
      </div>
      <div hidden={section !== 'setup'}>
        {#if data.alerts}
          <VoiceSettingsCard {values} status={autosave.status} onChange={change} />
        {/if}
        {#if allowance.limit_tokens > 0 && overlay}
          <VoiceOverlayCard configured={!!overlayUrl || overlay.configured} url={overlayUrl}
            error={overlayError} busy={pending === 'rotateOverlay'} disabled={pending !== null} submit={submitOverlay}
            testBusy={pending === 'testAlert'} {submitTestAlert} />
        {/if}
        {#if !data.alerts}
          <PageNotice tone="warning">{t('voice.unavailable')}</PageNotice>
        {/if}
      </div>
      {#if data.alerts}
        <div hidden={section !== 'alerts'}>
          <VoiceAlertsCard {values} options={overrides} status={autosave.status} statusOf={alertStatus} onChange={change} />
          <VoiceChannelPointsCard />
        </div>
        {#if data.command}
          <div hidden={section !== 'chat'}>
            <VoiceChatCommandCard values={commandValues} status={commandSave.status} onChange={changeCommand} />
          </div>
        {/if}
        {#if safety}
          <div hidden={section !== 'safety'}>
            <VoiceBlocksCard manual={safety.manual} error={form?.blockError} />
          </div>
        {/if}
      {/if}
    </div>
  </section>
{:else}
  <section class="screen active">
    {@render title()}
    {#if data.readOnly}
      <PageNotice tone="info" role="note">{t('voice.readOnly')}</PageNotice>
    {:else if !allowance}
      <PageNotice tone="warning">{t('voice.unavailable')}</PageNotice>
    {:else}
      {@const inactive = allowance.reason === 'inactive'}
      <Card as="section" aria-labelledby="voice-status">
        <div class="status-head">
          <Heading level={6} as="h2" id="voice-status">
            <bb-fit><span data-fit="">{t('voice.settingsTitle')}</span></bb-fit>
          </Heading>
          <div class="status-tag">
            <Tag tone={inactive ? 'inactive' : 'banned'} bare contain>
              <bb-fit><span data-fit="">{inactive ? t('voice.inactiveLabel') : t('voice.bannedLabel')}</span></bb-fit>
            </Tag>
          </div>
        </div>
        <div class="status-copy bb-fit-box">
          <Text as="div" size="sm" tone="muted">
            <bb-fit mode="block">{inactive ? t('voice.inactive') : t('voice.banned')}</bb-fit>
          </Text>
        </div>
      </Card>
    {/if}
  </section>
{/if}

<style>
  .page-title { display: flex; align-items: center; gap: var(--bb-space-3); white-space: nowrap; }
  .page-title-copy { min-inline-size: 0; }
  .status-head { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 48%); align-items: center; gap: var(--bb-space-3); }
  .status-tag { justify-self: end; min-inline-size: 0; max-inline-size: 100%; }
  .status-copy { block-size: 2.75rem; min-inline-size: 0; align-content: center; }
  .split { display: grid; grid-template-columns: minmax(260px, 32%) minmax(0, 1fr); gap: clamp(40px, 6vw, 112px); align-items: start; }
  .split-side {
    position: sticky;
    top: var(--side-top);
    block-size: calc(100dvh - var(--side-top) - var(--bb-dock-clearance));
    display: grid;
    grid-template-rows: auto minmax(140px, 1fr) auto auto;
    max-block-size: 820px;
    min-block-size: 0;
    gap: var(--bb-space-4);
    min-inline-size: 0;
    overflow: auto;
  }
  .split-main { display: grid; min-inline-size: 0; padding-top: var(--bb-space-2); }
  .voice-stage { display: contents; }
  .voice-nav { min-width: 0; margin-bottom: var(--bb-space-5); }
  .split-main :global(.voice-section + .voice-section) {
    border-top: 1px solid var(--bb-border);
    margin-top: var(--bb-space-6);
    padding-top: var(--bb-space-6);
  }
  @media (min-width: 901px) and (max-height: 780px) {
    .split-side { --wheel-rows: 3; gap: var(--bb-space-2); grid-template-rows: auto minmax(100px, 1fr) auto auto; }
  }
  @media (max-width: 900px) {
    .split { grid-template-columns: minmax(0, 1fr); gap: var(--bb-space-4); }
    .split-side, .split-main { display: contents; }
    .voice-title { order: -2; }
    .voice-nav { order: -1; margin-bottom: 0; }
    .voice-stage.away { display: none; }
  }
</style>
