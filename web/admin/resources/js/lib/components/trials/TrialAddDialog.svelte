<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { enhance, type SubmitFunction } from '$app/forms';
  import { getI18n } from '@bagel/kit/i18n/context';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import Modal from '@bagel/ui/svelte/Modal.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';

  let { open = $bindable(), busy, atCapacity, submit }: {
    open: boolean;
    busy: boolean;
    atCapacity: boolean;
    submit: SubmitFunction;
  } = $props();

  const { t } = getI18n();
</script>

<Modal bind:open title={t('admin.trials.addTitle')} {busy} describedBy="trial-add-help">
  <form method="POST" action="?/add" use:enhance={submit} class="trial-add">
    <Stack gap={3}>
      {#if atCapacity}
        <AlertBanner flush>{t('admin.trials.action.full')}</AlertBanner>
      {/if}
      <Field fit label={t('admin.trials.idLabel')}>
        <Input
          id="trial-broadcaster-id"
          name="broadcaster_id"
          inputmode="numeric"
          pattern="[1-9][0-9]*"
          maxlength={20}
          autocomplete="off"
          aria-describedby="trial-add-help"
          readonly={busy}
          fill
          mono
          required
        />
      </Field>
      <Text id="trial-add-help" size="xs" tone="muted">{t('admin.trials.note')}</Text>
      <Button type="submit" aria-disabled={busy || atCapacity} block>{t('admin.trials.add')}</Button>
    </Stack>
  </form>
</Modal>

<style>
  .trial-add {
    margin-block-start: var(--bb-space-2);
  }
</style>
