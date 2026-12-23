<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import { goto, invalidate } from '$app/navigation';
  import { enhance, type SubmitFunction } from '$app/forms';
  import { actionPayload } from '@bagel/kit';
  import { getI18n } from '@bagel/kit/i18n/context';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import { giveawayNotice } from '#lib/giveaway-workflow';
  import { CAMPAIGN_NAME_MAX, type CampaignCreatedPayload } from '#lib/campaign-workflow';

  let { result }: { result?: unknown } = $props();
  const { t } = getI18n();

  let name = $state('');
  let busy = $state(false);
  const notice = $derived(giveawayNotice(result));

  const submit: SubmitFunction = ({ cancel }) => {
    if (busy) return cancel();
    busy = true;
    return async ({ result, update }) => {
      try {
        await update({ reset: false, refreshAll: false, navigate: false });
        const created = actionPayload<CampaignCreatedPayload>(result);
        if (!created?.action?.ok) return;
        await invalidate('admin:campaigns');
        await goto(`/campaigns/${created.campaign?.id}`);
      } finally {
        busy = false;
      }
    };
  };
</script>

<Scroller fill padding="var(--bb-space-4)">
  <Stack as="section" gap={3}>
    <form method="POST" action="?/create" use:enhance={submit} aria-busy={busy} style="--field-mb: 0">
      <Stack gap={3}>
        <Field label={t('admin.campaigns.fieldName')} fit>
          <Input fill name="name" bind:value={name} required maxlength={CAMPAIGN_NAME_MAX} />
        </Field>
        <Button type="submit" block {busy}>
          <Icon name="plus" size={16} />
          <bb-fit><span data-fit>{t('admin.campaigns.create')}</span></bb-fit>
        </Button>
      </Stack>
    </form>
    <div class="action-feedback" aria-live="polite">
      {#if notice}
        <AlertBanner tone={notice.failed ? 'danger' : 'success'} role="note" flush>{notice.text}</AlertBanner>
      {/if}
    </div>
  </Stack>
</Scroller>

<style>
  .action-feedback:empty { position: absolute; }
</style>
