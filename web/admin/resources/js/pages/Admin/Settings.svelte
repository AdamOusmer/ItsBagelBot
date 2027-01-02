<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { Snippet } from 'svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { csrfHeaders, deferred } from '@bagel/kit/inertia';
  import { ensureCatalog, isLocale, localeName, LOCALES, type Locale } from '@bagel/kit/i18n';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { localeFlag } from '@bagel/kit/site-links';
  import LanguageSwitcher from '@bagel/ui/svelte/LanguageSwitcher.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import BotAccount from '#lib/components/BotAccount.svelte';

  let data = $props();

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

{#snippet setting(id: string, title: string, hint: string, control: Snippet)}
  <section {id} tabindex="-1" aria-labelledby="{id}-title">
    <Stack gap={1} style="min-inline-size: 0">
      <Heading id="{id}-title" level={5} as="h2"><bb-fit>{title}</bb-fit></Heading>
      <Text size="sm" tone="muted"><bb-fit><span data-fit>{hint}</span></bb-fit></Text>
    </Stack>
    <div class="control">{@render control()}</div>
  </section>
{/snippet}

{#snippet languageControl()}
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
{/snippet}

{#snippet botControl()}
  <BotAccount connected={deferred<boolean | null>(data.botConnected)} link={data.botLink} />
{/snippet}

<section class="screen active">
  <PageHead compact title={t('admin.settings.title')} />

  {@render setting('language', t('admin.settings.language'), t('admin.settings.languageHint'), languageControl)}
  {#if data.botLink}
    {@render setting('bot', t('admin.overview.system.bot'), t('admin.settings.botHint'), botControl)}
  {/if}
</section>

<style>
  section > section {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    gap: var(--bb-space-5);
    max-inline-size: 60rem;
    padding-block: var(--bb-space-5);
    border-block-end: 1px solid rgba(var(--bb-white-rgb), .1);
  }

  .control {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--bb-space-3);
  }

  @media (max-width: 1200px) {
    section > section {
      grid-template-columns: minmax(0, 1fr);
      gap: var(--bb-space-3);
    }
  }
</style>
