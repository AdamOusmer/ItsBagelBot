<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { enhance, type SubmitFunction } from '$app/forms';
  import { invalidate } from '$app/navigation';
  import { actionPayload, getI18n, type ActionOk } from '@bagel/kit';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';

  let { id, rejected, onSaved }: { id: string; rejected: boolean; onSaved: (unchecked: boolean) => void } = $props();

  const { t } = getI18n();

  let saving = $state(false);
  let error = $state('');

  const submit: SubmitFunction = () => {
    saving = true;
    error = '';
    return async ({ result }) => {
      saving = false;
      const payload = actionPayload<ActionOk & { code?: string }>(result);
      if (result.type !== 'success' || payload?.ok === false) {
        error = payload?.code === 'key_invalid' ? t('govee.keyInvalid') : (payload?.error ?? t('govee.keySaveFailed'));
        return;
      }
      onSaved(payload?.code === 'key_unchecked');
      await invalidate('flows:lights');
    };
  };
</script>

<form method="POST" action="/govee?/saveKey" use:enhance={submit}>
  {#if rejected}
    <AlertBanner tone="warning">{t('goveeSetup.devicesKeyRejected')}</AlertBanner>
  {:else}
    <Text size="sm">{t('flows.lightKeyBody')}</Text>
  {/if}
  <Text size="sm" tone="muted">{t('flows.lightKeyPath', { path: t('govee.keyPath') })}</Text>
  <Field fit label={t('govee.keyFieldLabel')} for="{id}-key">
    <Input id="{id}-key" fill mono name="key" type="password" placeholder={t('govee.keyPlaceholder')} autocomplete="off" spellcheck="false" required />
  </Field>
  <Text size="xs" tone="muted">{t('goveeSetup.keyStored')}</Text>
  {#if error}<AlertBanner tone="danger">{error}</AlertBanner>{/if}
  <Button type="submit" busy={saving}>{t('flows.lightKeySave')}</Button>
</form>

<style>
  form {
    display: flex;
    flex-direction: column;
    align-items: stretch;
    gap: 12px;
  }
</style>
