<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { enhance, type SubmitFunction } from '$app/forms';
  import '@bagel/ui/styles/elements/collapse.css';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { SITE } from '@bagel/kit/site-links';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Section from '@bagel/ui/svelte/Section.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import CopySurface from '@bagel/ui/svelte/CopySurface.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import StepList, { type StepItem } from '@bagel/ui/svelte/StepList.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';

  let { configured, url, error, busy, disabled, submit, testBusy, submitTestAlert }: {
    configured: boolean;
    url?: string;
    error?: string;
    busy: boolean;
    disabled: boolean;
    submit: SubmitFunction;
    testBusy: boolean;
    submitTestAlert: SubmitFunction;
  } = $props();

  const { t } = getI18n();
  const steps: StepItem[] = $derived([
    { id: 'create', label: t('voice.overlayStepCreate'), state: configured ? 'succeeded' : 'pending' },
    { id: 'add', label: t('voice.overlayStepAdd'), state: 'pending' },
    { id: 'keep', label: t('voice.overlayStepKeep'), state: 'pending' }
  ]);
  let failedUrl = $state<string>();
  let rotateForm = $state<HTMLFormElement>();
  let confirmReplace = $state(false);

  function replaceLink() {
    confirmReplace = false;
    rotateForm?.requestSubmit();
  }
  const status = $derived(error ?? (failedUrl && failedUrl === url ? t('voice.overlayCopyFailed') : ''));
</script>

<Section class="voice-section" size="flush" aria-labelledby="voice-overlay-title">
  <div class="overlay">
    <div class="source-head">
      <Heading level={5} as="h2" id="voice-overlay-title">
        <bb-fit><span data-fit="">{t('voice.overlayTitle')}</span></bb-fit>
      </Heading>
      <TextLink href={`${SITE.web}/guides/premium-voice`} variant="quiet" label={t('voice.overlayGuide')} fit />
    </div>
    {#if !configured || url}
      <StepList {steps} fitCopy checklist />
    {/if}
    <div class="overlay-actions">
      <form method="POST" action="?/rotateOverlay" use:enhance={submit} bind:this={rotateForm}>
        <Button variant="secondary" size="sm" type={configured ? 'button' : 'submit'} {busy} {disabled}
          onclick={configured ? () => (confirmReplace = true) : undefined}>
          <bb-fit class="overlay-action-label"><span data-fit="">{configured ? t('voice.overlayReplace') : t('voice.overlayCreate')}</span></bb-fit>
        </Button>
      </form>
      <form method="POST" action="?/testAlert" use:enhance={submitTestAlert}>
        <Button variant={configured ? 'primary' : 'secondary'} size="sm" type="submit" busy={testBusy} disabled={disabled || !configured}>
          <bb-fit class="overlay-action-label"><span data-fit="">{t('voice.testAlert')}</span></bb-fit>
        </Button>
      </form>
    </div>
    <div class="bb-collapse nr-block" class:is-open={!!url} aria-hidden={!url} inert={!url}>
      <div>
        <CopySurface variant="well" text={url ?? ''} aria-label={t('voice.overlayLink')}
          disabled={busy} legacyFallback onCopy={(copied) => (failedUrl = copied ? undefined : url)} />
      </div>
    </div>
    <Text as="div" size="sm" tone="muted"><bb-fit mode="block">{t('voice.overlayHint')}</bb-fit></Text>
    <div class="bb-collapse" class:is-open={!busy && !!status} aria-hidden={busy || !status} role="status">
      <div>
        <Text as="div" size="sm" tone="danger"><bb-fit mode="block">{status}</bb-fit></Text>
      </div>
    </div>
  </div>
</Section>

<ConfirmDialog bind:open={confirmReplace} title={t('voice.overlayReplaceTitle')} body={t('voice.overlayReplaceBody')}
  confirmLabel={t('voice.overlayReplace')} tone="danger" onConfirm={replaceLink} />

<style>
  .source-head { display: flex; justify-content: space-between; align-items: baseline; gap: var(--bb-space-3); }
  .overlay {
    --bb-collapse-gap: var(--bb-space-2);
    display: flex;
    flex-direction: column;
    gap: var(--bb-space-4);
  }
  .overlay-actions {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 11rem));
    gap: var(--bb-space-2);
    --btn-w: 100%;
    --btn-justify: center;
  }
  .overlay-action-label { line-height: 1.4; }
</style>
