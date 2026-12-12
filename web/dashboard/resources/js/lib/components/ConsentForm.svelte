<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { enhance, type SubmitFunction } from '$app/forms';
  import { onMount } from 'svelte';
  import { TERMS_VERSION } from '@bagel/kit/consent';
  import { translate, type Locale } from '@bagel/kit/i18n';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Checkbox from '@bagel/ui/svelte/Checkbox.svelte';

  type Props = {
    locale: Locale;
    requestId: string;
    onback?: () => void;
    action?: string;
    serverError?: string;
    onaccepted?: () => void;
  };

  let { locale, requestId, onback, action, serverError, onaccepted }: Props = $props();
  const t = (key: string) => translate(locale, key);
  let accepted = $state(false);
  let busy = $state(false);
  let error = $state('');
  let retryId = $state('');
  let mounted = $state(false);
  const status = $derived(error || serverError);

  onMount(() => { mounted = true; });

  const submit: SubmitFunction = ({ cancel }) => {
    if (busy || !accepted) return cancel();
    busy = true;
    error = '';
    return async ({ result, update }) => {
      try {
        if (result.type === 'success') return onaccepted?.();
        if (result.type === 'redirect') return await update();
        retryId = crypto.randomUUID();
        const detail = result.type === 'failure' ? result.data?.error : undefined;
        error = typeof detail === 'string' ? detail : t('consent.saveError');
      } finally {
        busy = false;
      }
    };
  };
</script>

<form method="POST" {action} use:enhance={submit} class="consent-form">
  <input type="hidden" name="request_id" value={retryId || requestId} />
  <input type="hidden" name="terms_version" value={TERMS_VERSION} />
  <input type="hidden" name="locale" value={locale} />

  <Checkbox class="bb-setup-row choice terms" name="consent" value="yes" bind:checked={accepted} required disabled={busy}>
    <bb-fit mode="block"><span class="terms-copy bb-prose bb-prose-inline">{@html t('onboarding.consentLabel')}</span></bb-fit>
  </Checkbox>

  <div class="bb-setup-actions">
    {#if onback}<Button variant="ghost" onclick={onback} disabled={busy}>{t('onboarding.back')}</Button>{/if}
    <Button type="submit" disabled={mounted && !accepted} {busy}>{t('consent.continue')}</Button>
  </div>
  <div class="status" role="status">{status ?? ''}</div>
</form>

<style>
  .consent-form { display: grid; justify-items: center; gap: clamp(14px, 2.6svh, 24px); }
  .consent-form :global(.choice) { --bb-check-label-flex: 1; --bb-check-label-min-width: 0; display: flex; align-items: center; gap: 12px; padding-block: 8px; font-size: var(--bb-text-sm); line-height: 1.35; color: var(--bb-muted); }
  .consent-form :global(.terms) { block-size: 56px; }
  .terms-copy { position: relative; z-index: 1; }
  .status { block-size: 2.8em; color: var(--bb-status-danger); font-size: var(--bb-text-xs); text-align: center; }

  @media (max-height: 480px) {
    .consent-form :global(.choice) { padding-block: 4px; }
    .consent-form :global(.terms) { block-size: 40px; }
    .status { block-size: 1.4em; }
  }
</style>
