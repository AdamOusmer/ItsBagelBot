<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { enhance, type SubmitFunction } from '$app/forms';
  import { actionPayload, moduleDef, type ActionOk } from '@bagel/kit';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import SetupStep from '@bagel/ui/svelte/SetupStep.svelte';
  import SwapStack from '@bagel/ui/svelte/SwapStack.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { translate, type Locale } from '@bagel/kit/i18n';
  import type { LinkFeature } from '#lib/onboarding-features';

  let { feature, dir = 1, locale, onback, onlinked, onskip }: {
    feature: LinkFeature;
    dir?: number;
    locale: Locale;
    onback: () => void;
    onlinked: () => void;
    onskip: () => void;
  } = $props();

  const t = (key: string, params?: Record<string, string>) => translate(locale, key, params);
  const COPY = Object.freeze({
    mcsr: Object.freeze({ field: 'onboarding.fieldMinecraft', hint: 'onboarding.linkHintMinecraft' }),
    valorant: Object.freeze({ field: 'onboarding.fieldRiot', hint: 'onboarding.linkHintRiot' })
  });
  const PLACEHOLDERS: Record<LinkFeature, string> = { mcsr: 'Feinberg', valorant: 'Frosty#EUW1' };

  const def = $derived(moduleDef(feature));
  const game = $derived(def?.label ?? feature);
  const command = $derived(def?.replies[0]?.label ?? '');
  const ladders = $derived(feature === 'valorant');

  let account = $state('');
  let platform = $state('pc');
  let more = $state(false);
  let saving = $state(false);
  let linked = $state('');
  let error = $state('');
  let form = $state<HTMLFormElement | null>(null);

  const submit: SubmitFunction = ({ cancel }) => {
    if (!account.trim()) return cancel();
    saving = true;
    error = '';
    return async ({ result }) => {
      saving = false;
      const payload = actionPayload<ActionOk>(result);
      if (result.type === 'success' && payload?.ok === true) linked = account.trim();
      else error = t('onboarding.linkError');
    };
  };

  function edit() {
    linked = '';
    error = '';
  }
</script>

<SetupStep kicker={game} title={t('onboarding.linkTitle', { game })} body={t('onboarding.linkBody', { command })} {dir}>
  <form method="POST" action="?/link" use:enhance={submit} bind:this={form}>
    <input type="hidden" name="feature" value={feature} />
    <input type="hidden" name="platform" value={platform} />
    <SwapStack alternate={more}>
      {#snippet primary()}
        <div class="one">
          <Field label={t(COPY[feature].field)}>
            <Input fill name="account" bind:value={account} oninput={edit} placeholder={PLACEHOLDERS[feature]} autocomplete="off" spellcheck="false" />
          </Field>
        </div>
      {/snippet}
      {#snippet secondary()}
        <div class="one">
          <Text as="span" size="sm">{t('onboarding.ladder')}</Text>
          <SegmentedControl even label={t('onboarding.ladder')} bind:value={platform} options={[{ value: 'pc', label: t('onboarding.ladderPc') }, { value: 'console', label: t('onboarding.ladderConsole') }]} />
          <Text size="xs" tone="muted">{t('onboarding.regionNote')}</Text>
        </div>
      {/snippet}
    </SwapStack>
  </form>
  <div class="state" aria-live="polite">
    <span class="fade" class:on={linked !== ''}><Icon name="check" size={14} /><Text as="span" size="sm">{t('onboarding.linked', { name: linked })}</Text></span>
    <span class="fade" class:on={linked === ''}><Text as="span" size="xs" tone="muted">{t(COPY[feature].hint)}</Text></span>
  </div>
  <button type="button" class="how" class:hidden={!ladders} aria-hidden={!ladders} tabindex={ladders ? 0 : -1} onclick={() => (more = !more)}>
    <Text as="span" size="sm">{t(more ? 'onboarding.backToAccount' : 'onboarding.moreOptions')}</Text>
  </button>
  <div class="bb-setup-actions">
    <Button variant="ghost" onclick={onback} disabled={saving}>{t('onboarding.back')}</Button>
    <Button variant="secondary" onclick={onskip} disabled={saving}>{t('onboarding.skipForNow')}</Button>
    {#if linked}
      <Button onclick={onlinked}>{t('spotifySetup.continue')}</Button>
    {:else}
      <Button busy={saving} onclick={() => form?.requestSubmit()} disabled={!account.trim()}>{t('onboarding.linkCta')}</Button>
    {/if}
  </div>
  {#snippet status()}
    {#if error}<AlertBanner tone="danger" flush>{error}</AlertBanner>{/if}
  {/snippet}
</SetupStep>

<style>
  .one { --field-mb: 0; display: grid; gap: 8px; }
  .state { display: grid; min-height: 24px; }
  .fade { grid-area: 1 / 1; display: flex; align-items: center; justify-content: center; gap: 8px; opacity: 0; visibility: hidden; transition: opacity var(--bb-dur-fast) ease, visibility var(--bb-dur-fast); }
  .fade.on { opacity: 1; visibility: visible; }
  .how { justify-self: center; padding: 4px 8px; border: 0; border-radius: var(--bb-radius-sm); background: none; color: var(--bb-tan-pale); cursor: pointer; font: inherit; transition: opacity var(--bb-dur-fast) ease; }
  .how.hidden { opacity: 0; visibility: hidden; }
  @media (prefers-reduced-motion: reduce) {
    .fade, .how { transition: none; }
  }
</style>
