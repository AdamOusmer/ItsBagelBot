<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import type { Snippet } from 'svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Brand from '@bagel/ui/svelte/Brand.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import StudioScene from '@bagel/ui/svelte/StudioScene.svelte';
  import '@bagel/ui/styles/elements/login-hero.css';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import { getI18n } from '../lib/i18n/context';
  import { SITE, SITE_LOGO } from '../lib/site-links';

  let { title, lede, notice, loginHref, label, children }: {
    title: string;
    lede: string;
    notice?: string;
    loginHref: string;
    label: string;
    children: Snippet;
  } = $props();
  const { t } = getI18n();
</script>

<header class="bb-studio-hero login-hero">
  <div class="material">
    <div class="announcement"><bb-fit>{t('login.topText')}</bb-fit></div>
    <div class="eyebrow">
      <Brand title="ItsBagelBot" logoSrc={SITE_LOGO.standard} wordmark gradient size="lg" class="wordmark" />
    </div>
    <Heading level={1} class="headline"><bb-fit>{title}</bb-fit></Heading>
    <div class="summary" id="signin-description">
      {#if notice}
        <AlertBanner tone="danger" strong flush><bb-fit mode="block">{notice}</bb-fit></AlertBanner>
      {:else}
        <bb-fit mode="block">{lede}</bb-fit>
      {/if}
    </div>
    <div class="actions">
      <ButtonLink class="cta" href={loginHref} variant="twitch" data-sveltekit-reload aria-describedby="signin-description">
        <bb-fit>{label}</bb-fit>
      </ButtonLink>
      <TextLink class="secondary" href={SITE.web} variant="quiet"><bb-fit>{t('login.back')}</bb-fit></TextLink>
    </div>
    <p class="consent"><bb-fit mode="block">{@render children()}</bb-fit></p>
  </div>
  <StudioScene />
</header>
