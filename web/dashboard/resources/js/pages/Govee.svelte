<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { enhance, type SubmitFunction } from '$app/forms';
  import { invalidateAll } from '$app/navigation';
  import { deferred } from '@bagel/kit/inertia';
  import { actionPayload, getI18n, type ActionOk } from '@bagel/kit';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import GoveeSetup from '#lib/components/govee/GoveeSetup.svelte';
  import LightsPage from '#lib/components/lights/LightsPage.svelte';

  let data = $props();
  const { t } = getI18n();

  // svelte-ignore state_referenced_locally
  let setupOpen = $state(!(data.keyPresent || data.keyUnknown));
  $effect(() => {
    if (!data.keyPresent && !data.keyUnknown) setupOpen = true;
  });
  const showSetup = $derived(!data.degraded && !data.keyUnknown && (!data.keyPresent || setupOpen));

  let saving = $state(false);
  const saveKey: SubmitFunction = () => {
    saving = true;
    return async ({ result }) => {
      saving = false;
      const payload = actionPayload<ActionOk & { code?: string }>(result);
      if (result.type !== 'success' || payload?.ok === false) {
        toast('danger', payload?.code === 'key_invalid' ? t('govee.keyInvalid') : (payload?.error ?? t('govee.keySaveFailed')));
        return;
      }
      if (payload?.code === 'key_unchecked') toast('info', t('govee.keyUnchecked'));
      else toast('success', t('govee.keySaved'));
      await invalidateAll();
    };
  };
</script>

{#if showSetup}
  <GoveeSetup name={data.displayName} devices={deferred(data.devices)} onFinish={() => (setupOpen = false)} />
{:else}
  <LightsPage brand="govee" {data}>
    {#snippet connect()}
      <Heading level={6} as="h2" id="lights-connection">{t('govee.keyTitle')}</Heading>
      <Text size="sm" tone="muted">
        {t('govee.keyHelpPre')} <strong class="key-path">{t('govee.keyPath')}</strong>. {t('govee.keyHelpPost')}
      </Text>
      <form method="POST" action="?/saveKey" use:enhance={saveKey} class="key-form">
        <span class="key-input">
          <Input fill type="password" name="key" placeholder={t('govee.keyPlaceholder')} aria-label={t('govee.keyFieldLabel')} autocomplete="off" required />
        </span>
        <Button variant="primary" type="submit" busy={saving}>{t('govee.keySave')}</Button>
      </form>
    {/snippet}
  </LightsPage>
{/if}

<style>
  .key-path { color: var(--bb-tan-light); font-weight: 600; }
  .key-form { display: flex; gap: 10px; align-items: center; flex-wrap: wrap; margin-top: 8px; }
  .key-input { min-width: min(100%, 13rem); flex: 1; max-width: 26rem; }
</style>
