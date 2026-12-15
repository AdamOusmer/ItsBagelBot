<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { SITE_LOGO } from '@bagel/kit/site-links';
  import '@bagel/kit/styles/ui-console.css';
  import { page } from '$app/state';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Brand from '@bagel/ui/svelte/Brand.svelte';
  import SetupStage from '@bagel/ui/svelte/SetupStage.svelte';
  import DashboardAurora from '#lib/components/DashboardAurora.svelte';
  import CategoryArt from '#lib/components/modules/CategoryArt.svelte';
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

<SetupStage label={title} orbs={false} fill={data.screen !== 'terms'}>
  {#snippet start()}
    {#if data.screen !== 'terms'}
      <div class="backdrop" aria-hidden="true"><DashboardAurora full /></div>
    {/if}
    <Brand title="ItsBagelBot" sub={t('common.console')} logoSrc={SITE_LOGO.standard} logoAlt="" size="md" />
  {/snippet}
  {#key data.screen}
    {#if data.screen === 'terms' && data.consent}
      <TermsStep {...data.consent} kicker="" locale={i18n.locale} action={actionFor('terms')} serverError={form?.error} instant />
    {:else}
      {@const email = data.screen === 'emails'}
      <div class="permission">
        <div class="drawing"><CategoryArt category={email ? 'Email' : 'Stats'} /></div>
        <ConsentChoice
          standalone
          topic={email ? 'emails' : 'improve'}
          locale={i18n.locale}
          kicker=""
          action={actionFor(email ? 'marketing' : 'replay')}
          instant
        />
      </div>
    {/if}
  {/key}
</SetupStage>

<style>
  .backdrop {
    position: absolute;
    inset: 0;
    z-index: -1;
    pointer-events: none;
    background: var(--bb-bg-0);
    isolation: isolate;
  }
  .backdrop::after {
    content: '';
    position: absolute;
    inset: 0;
    background: linear-gradient(transparent, rgba(var(--bb-black-rgb), .9) 52%, var(--bb-bg-0));
  }
  .permission {
    --bb-muted: #c7c7cf;
    align-self: center;
    display: grid;
    min-width: 0;
    grid-template-columns: minmax(0, 1fr);
    gap: clamp(4px, 1.6svh, 18px);
    padding-bottom: min(5svh, 56px);
  }
  .drawing { justify-self: center; }
  @media (max-height: 680px) {
    .drawing { display: none; }
    .permission { padding-bottom: 0; }
  }
</style>
