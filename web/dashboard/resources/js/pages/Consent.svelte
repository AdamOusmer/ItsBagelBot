<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { SITE_LOGO } from '@bagel/kit/site-links';
  import '@bagel/kit/styles/ui-console.css';
  import { page } from '$app/state';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Brand from '@bagel/ui/svelte/Brand.svelte';
  import SetupStage from '@bagel/ui/svelte/SetupStage.svelte';
  import ConsentChoice from '#lib/components/ConsentChoice.svelte';
  import TermsStep from '#lib/components/TermsStep.svelte';
  import type { ConsentPageData } from '#lib/wire/public';

  let data: ConsentPageData = $props();
  const form = $derived(page.form as { error?: string } | null);
  const i18n = getI18n();
  const { t } = i18n;
  const TITLES = Object.freeze({ terms: 'onboarding.consentTitle', emails: 'onboarding.emailsTitle', improve: 'onboarding.improveTitle' });
  const title = $derived(t(TITLES[data.screen]));
  const actionFor = (name: string) => `?/${name}&${new URLSearchParams({ next: data.next })}`;
</script>

<svelte:head>
  <title>{title} · ItsBagelBot</title>
  <meta name="robots" content="noindex, nofollow" />
</svelte:head>

<SetupStage label={title} orbs={false}>
  {#snippet start()}<Brand title="ItsBagelBot" sub={t('common.console')} logoSrc={SITE_LOGO.standard} logoAlt="" size="md" />{/snippet}
  {#key data.screen}
    {#if data.screen === 'terms' && data.consent}
      <TermsStep {...data.consent} kicker="" locale={i18n.locale} action={actionFor('terms')} serverError={form?.error} instant />
    {:else if data.screen === 'emails'}
      <ConsentChoice topic="emails" locale={i18n.locale} kicker="" action={actionFor('marketing')} instant />
    {:else}
      <ConsentChoice topic="improve" locale={i18n.locale} kicker="" action={actionFor('replay')} instant />
    {/if}
  {/key}
</SetupStage>
