<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import SetupActions from '@bagel/ui/svelte/SetupActions.svelte';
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
  import CrossfadeLine from '../shared/CrossfadeLine.svelte';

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

{#snippet linkedLine()}<Icon name="check" size={14} /><Text as="span" size="sm">{t('onboarding.linked', { name: linked })}</Text>{/snippet}
{#snippet hintLine()}<Text as="span" size="xs" tone="muted">{t(COPY[feature].hint)}</Text>{/snippet}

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
  <CrossfadeLine states={[{ on: linked !== '', content: linkedLine }, { on: linked === '', content: hintLine }]} />
  <div class="how" class:hidden={!ladders} inert={!ladders}>
    <Button variant="ghost" size="sm" onclick={() => (more = !more)}>{t(more ? 'onboarding.backToAccount' : 'onboarding.moreOptions')}</Button>
  </div>
  <SetupActions>
    <Button variant="ghost" onclick={onback} disabled={saving}>{t('onboarding.back')}</Button>
    <Button variant="secondary" onclick={onskip} disabled={saving}>{t('onboarding.skipForNow')}</Button>
    {#if linked}
      <Button onclick={onlinked}>{t('spotifySetup.continue')}</Button>
    {:else}
      <Button busy={saving} onclick={() => form?.requestSubmit()} disabled={!account.trim()}>{t('onboarding.linkCta')}</Button>
    {/if}
  </SetupActions>
  {#snippet status()}
    {#if error}<AlertBanner tone="danger" flush>{error}</AlertBanner>{/if}
  {/snippet}
</SetupStep>

<style>
  .one { --field-mb: 0; display: grid; gap: 8px; }
  .how { justify-self: center; transition: opacity var(--bb-dur-fast) ease; }
  .how.hidden { opacity: 0; visibility: hidden; }
  @media (prefers-reduced-motion: reduce) {
    .how { transition: none; }
  }
</style>
