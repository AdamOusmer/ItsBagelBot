<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconTile from '@bagel/ui/svelte/IconTile.svelte';
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { csrfHeaders } from '@bagel/kit/inertia';
  import { ensureCatalog, isLocale, localeName, LOCALES, type Locale } from '@bagel/kit/i18n';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { localeFlag } from '@bagel/kit/site-links';
  import LanguageSwitcher from '@bagel/ui/svelte/LanguageSwitcher.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { toast } from '@bagel/ui/svelte/toast';

  const { t, locale } = getI18n();
  const options = LOCALES.map((code) => ({
    code,
    label: code.toUpperCase(),
    title: localeName(code),
    flag: localeFlag(code),
    current: code === locale
  }));
  const next = $derived.by(() => {
    const url = new URL(page.url.href);
    url.searchParams.delete('lang');
    return url.pathname + url.search + url.hash;
  });

  let pending = $state(false);

  async function postLanguage(action: string, body: FormData, choice: Locale) {
    if (!(await ensureCatalog(choice))) throw new Error();
    const response = await fetch(action, { method: 'POST', body, redirect: 'manual', headers: csrfHeaders() });
    if (response.type !== 'opaqueredirect') throw new Error();
  }

  async function saveLanguage(event: SubmitEvent) {
    event.preventDefault();
    if (pending) return;
    const form = event.currentTarget as HTMLFormElement;
    const body = new FormData(form, event.submitter);
    const choice = body.get('to');
    if (!isLocale(choice)) return;
    const returnTo = next;
    const pathname = page.url.pathname;
    pending = true;
    try {
      await postLanguage(form.action, body, choice);
      if (page.url.pathname !== pathname) return;
      await goto(returnTo, { refreshAll: true, reset: false, replace: true });
      if (page.url.pathname === pathname && page.data.locale !== choice) throw new Error();
    } catch {
      toast('danger', t('admin.settings.languageSaveError'));
    } finally {
      pending = false;
    }
  }
</script>

<section class="screen active">
  <PageHead compact title={t('admin.settings.title')} />

  <div class="preferences">
    <section aria-labelledby="language-title">
      <div class="setting-row language-row">
        <IconTile size="lg" tone="success"><Icon name="settings" size={20} /></IconTile>
        <Stack gap={1} style="min-inline-size: 0">
          <Heading id="language-title" level={5} as="h2"><bb-fit>{t('admin.settings.language')}</bb-fit></Heading>
          <Text size="sm" tone="muted"><bb-fit><span data-fit>{t('admin.settings.languageHint')}</span></bb-fit></Text>
        </Stack>
        <div class="language-choice">
          <LanguageSwitcher
            action="/lang"
            name="to"
            fields={{ next }}
            {options}
            label={t('admin.settings.language')}
            variant="field"
            aria-busy={pending}
            onsubmit={saveLanguage}
          />
        </div>
      </div>
    </section>
  </div>
</section>

<style>
  .preferences {
    max-inline-size: 48rem;
  }

  .setting-row {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    align-items: center;
    gap: var(--bb-space-4);
    min-block-size: var(--btn-min-h);
  }

  @media (max-width: 600px) {
    .language-row {
      grid-template-columns: auto minmax(0, 1fr);
      gap: var(--bb-space-3);
    }

    .language-choice {
      grid-column: 2;
      justify-self: start;
    }
  }
</style>
