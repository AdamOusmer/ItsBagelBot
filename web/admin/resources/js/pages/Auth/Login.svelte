<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { page } from '$app/state';
  import LoginHero from '@bagel/kit/components/LoginHero.svelte';
  import PublicShell from '@bagel/kit/components/PublicShell.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { SITE } from '@bagel/kit/site-links';
  import SkipLink from '@bagel/ui/svelte/SkipLink.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';

  const { locale, t } = getI18n();
  const notices = new Map([
    ['denied', 'admin.login.errDenied'],
    ['state', 'admin.login.errState'],
    ['oauth', 'admin.login.errOauth'],
    ['scope', 'admin.login.errScope']
  ]);

  const consent = $derived(t('admin.login.consent').split(/(\{terms\}|\{privacy\})/));
  const consentLinks = $derived(new Map([
    ['{terms}', { href: `${SITE.web}/terms`, label: t('admin.login.terms') }],
    ['{privacy}', { href: `${SITE.web}/privacy`, label: t('admin.login.privacy') }]
  ]));

  const notice = $derived(notices.get(page.url.searchParams.get('e') ?? ''));
  const next = $derived(page.url.searchParams.get('next'));
  const loginHref = $derived(next ? `/auth/login?next=${encodeURIComponent(next)}` : '/auth/login');
</script>

<svelte:head>
  <title>{t('admin.login.sub')} · ItsBagelBot</title>
</svelte:head>

<div lang={locale}>
  <SkipLink href="#main-content" />
  <PublicShell loginPath={loginHref} footer={false}>
    <main id="main-content" tabindex="-1">
      <LoginHero
        title={t('admin.login.sub')}
        lede={t('admin.login.lede')}
        label={t('admin.login.cta')}
        notice={notice ? t(notice) : undefined}
        {loginHref}
      >
        {#each consent as part, index (index)}
          {@const link = consentLinks.get(part)}
          {#if link}<TextLink {...link} variant="inline" external />{:else}{part}{/if}
        {/each}
      </LoginHero>
    </main>
  </PublicShell>
</div>
