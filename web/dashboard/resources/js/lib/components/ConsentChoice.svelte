<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import SetupActions from '@bagel/ui/svelte/SetupActions.svelte';
  import { applyAction, enhance, type SubmitFunction } from '$app/forms';
  import { translate, type Locale } from '@bagel/kit/i18n';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import SetupStep from '@bagel/ui/svelte/SetupStep.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { SITE } from '@bagel/kit/site-links';

  type Props = {
    standalone?: boolean;
    topic: 'emails' | 'improve';
    locale: Locale;
    kicker: string;
    action: string;
    dir?: number;
    instant?: boolean;
    heading?: HTMLHeadingElement | null;
    onsaved?: (data: Record<string, unknown> | undefined) => void;
  };

  let { standalone = false, topic, locale, kicker, action, dir = 1, instant = false, heading = $bindable(null), onsaved }: Props = $props();
  const t = (key: string) => translate(locale, key);
  const COPY = Object.freeze({
    emails: Object.freeze({ title: 'onboarding.emailsTitle', body: 'onboarding.emailsBody', decline: 'onboarding.emailsDecline', accept: 'onboarding.emailsAccept' }),
    improve: Object.freeze({ title: 'onboarding.improveTitle', body: 'onboarding.improveBody', decline: 'onboarding.improveDecline', accept: 'onboarding.improveAccept' })
  });
  let pending = $state<'yes' | 'no' | null>(null);
  const busy = $derived(pending !== null);
  let error = $state('');

  const submit: SubmitFunction = ({ cancel, formData }) => {
    if (busy) return cancel();
    pending = formData.get('answer') === 'yes' ? 'yes' : 'no';
    error = '';
    return async ({ result }) => {
      pending = null;
      if (result.type === 'success') return onsaved?.(result.data);
      if (result.type === 'redirect') return applyAction(result);
      const detail = result.type === 'failure' ? result.data?.error : undefined;
      error = typeof detail === 'string' ? detail : t('consent.saveError');
    };
  };
</script>

<SetupStep {kicker} title={t(COPY[topic].title)} body={t(COPY[topic].body)} {dir} {instant} bind:heading>
  <form method="POST" {action} use:enhance={submit}>
    {#if topic === 'emails'}
      <div class="disclosure"><Text size={standalone ? 'sm' : 'xs'} tone="muted" id="marketing-disclosure">{translate(locale, 'marketing.optIn', { contact: SITE.supportEmail })}</Text></div>
    {/if}
    {#if standalone}
      <div class="choices">
        <Button block variant="secondary" type="submit" name="answer" value="no" disabled={busy} busy={pending === 'no'}>
          <bb-fit>{t(COPY[topic].decline)}</bb-fit>
        </Button>
        <Button block variant="secondary" type="submit" name="answer" value="yes" disabled={busy} busy={pending === 'yes'}>
          <bb-fit>{t(COPY[topic].accept)}</bb-fit>
        </Button>
      </div>
    {:else}
      <SetupActions>
        <Button variant="ghost" type="submit" name="answer" value="no" disabled={busy}>{t(COPY[topic].decline)}</Button>
        <Button type="submit" name="answer" value="yes" {busy}>{t(COPY[topic].accept)}</Button>
      </SetupActions>
    {/if}
  </form>
  {#snippet status()}{#if error}<AlertBanner tone="danger" flush>{error}</AlertBanner>{/if}{/snippet}
</SetupStep>

<style>
  .disclosure { max-width: 52ch; margin: 0 auto 16px; text-align: center; }
  .choices {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
    max-width: 400px;
    margin: clamp(8px, 2svh, 20px) auto 0;
  }
  @media (max-width: 420px) {
    .choices { grid-template-columns: minmax(0, 1fr); gap: 8px; }
  }
</style>
