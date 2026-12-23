<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { enhance, type SubmitFunction } from '$app/forms';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { contentComplete } from '#lib/campaign-workflow';
  import type { CampaignWire } from '#lib/wire/campaigns';

  let { campaign, dirty, canApprove, busy, submit }: {
    campaign: CampaignWire;
    dirty: boolean;
    canApprove: boolean;
    busy?: string;
    submit: SubmitFunction;
  } = $props();

  const { t } = getI18n();
  const NEXT_STEP = { draft: 'approve', approved: 'pause', sending: 'pause', paused: 'resume', done: null } as const;

  let confirming = $state(false);
  let approveForm = $state<HTMLFormElement>();

  const step = $derived(NEXT_STEP[campaign.status]);
  const englishReady = $derived(contentComplete(campaign.content?.en));
  const canSend = $derived(canApprove && englishReady && !dirty);
  const hint = $derived.by(() => {
    if (step !== 'approve') return 'admin.campaigns.readOnly';
    if (dirty) return 'admin.campaigns.unsaved';
    if (!canApprove) return 'admin.campaigns.approveOwnerOnly';
    if (!englishReady) return 'admin.campaigns.approveNeedsEnglish';
    return 'admin.campaigns.testNote';
  });

  function approve() {
    confirming = false;
    approveForm?.requestSubmit();
  }
</script>

<div class="controls">
  <div class="hint">
    <Text as="p" size="sm" tone="muted">{t(hint)}</Text>
  </div>
  <form method="POST" action="?/test" use:enhance={submit}>
    <Button type="submit" variant="secondary" block busy={busy === 'test'} disabled={dirty || Boolean(busy)}>
      <bb-fit><span data-fit>{t('admin.campaigns.sendTest')}</span></bb-fit>
    </Button>
  </form>
  <div>
    {#if step === 'approve'}
      <form method="POST" action="?/approve" bind:this={approveForm} use:enhance={submit}>
        <input type="hidden" name="revision" value={campaign.revision} />
        <Button type="button" block busy={busy === 'approve'} disabled={!canSend || Boolean(busy)} onclick={() => (confirming = true)}>
          <bb-fit><span data-fit>{t('admin.campaigns.approve')}</span></bb-fit>
        </Button>
      </form>
    {:else if step}
      <form method="POST" action={`?/${step}`} use:enhance={submit}>
        <Button type="submit" block busy={busy === step} disabled={Boolean(busy)}>
          <bb-fit><span data-fit>{t(`admin.campaigns.${step}`)}</span></bb-fit>
        </Button>
      </form>
    {/if}
  </div>
</div>

<ConfirmDialog
  bind:open={confirming}
  title={t('admin.campaigns.approveTitle')}
  body={t('admin.campaigns.approveBody')}
  confirmLabel={t('admin.campaigns.approve')}
  onConfirm={approve}
/>

<style>
  .controls {
    display: grid;
    grid-template-columns: minmax(0, 1fr) repeat(2, 12rem);
    align-items: center;
    gap: var(--bb-space-3);
  }

  @media (max-width: 1000px) {
    .controls { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .hint { grid-column: 1 / -1; min-block-size: 2lh; }
  }
</style>
