<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { untrack } from 'svelte';
  import { getI18n, type ActionOk } from '@bagel/kit';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import Collapse from '@bagel/ui/svelte/Collapse.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import EditorFooter from '@bagel/ui/svelte/EditorFooter.svelte';
  import { createDiscardGuard } from '@bagel/ui/svelte/discard-guard';
  import { focusFirstInvalid } from '@bagel/ui/svelte/forms';
  import { createInspector } from '@bagel/ui/svelte/inspector';
  import { toast } from '@bagel/ui/svelte/toast';
  import { postAction } from '#lib/client-actions.svelte';
  import ModuleRewardRow from '#lib/components/channelpoints/ModuleRewardRow.svelte';
  import RewardCoreFields from '#lib/components/channelpoints/RewardCoreFields.svelte';
  import SettingsRow from '#lib/components/modules/SettingsRow.svelte';
  import { rewardCoreErrors, type RewardCoreDraft } from '#lib/reward-fields';
  import type { QueueReward } from '#lib/wire/playqueue';

  type RewardReply = ActionOk & { code?: string; missingScope?: boolean; duplicateTitle?: boolean; notAffiliate?: boolean };

  let { reward, disabled, refresh }: { reward: QueueReward | null; disabled: boolean; refresh: () => Promise<void> } = $props();

  const { t } = getI18n();
  const EDITOR_ID = 'play-queue-reward';
  const SWATCH = '#c9a26b';
  const ERROR_KEYS = Object.freeze({ title: 'spotify.errors.titleRequired', cost: 'spotify.errors.cost', cooldown: 'spotify.errors.cooldown' });

  const inspector = createInspector<RewardCoreDraft>();
  let draft = $state<RewardCoreDraft | null>(null);
  let attempted = $state(false);
  let working = $state(false);
  let removing = $state(false);
  let missingScope = $state(false);
  let form = $state<HTMLFormElement | null>(null);

  $effect(() => {
    const edited = draft ? { ...draft } : null;
    if (edited) untrack(() => inspector.edit(edited));
  });

  const failed = $derived(draft ? rewardCoreErrors(draft, ERROR_KEYS) : {});
  const shown = (key: string | undefined) => (attempted && key ? t(key) : undefined);
  const errors = $derived({ title: shown(failed.title), cost: shown(failed.cost), cooldown: shown(failed.cooldown) });

  function close() {
    attempted = false;
    inspector.reset();
  }
  const discard = createDiscardGuard(() => inspector.dirty, close);

  async function toggle() {
    if (inspector.isOpen) return discard.guard(close);
    if (reward && !reward.title) await refresh();
    const saved: RewardCoreDraft = {
      title: reward ? reward.title : t('playQueue.reward.defaultTitle'),
      cost: reward ? reward.cost : 1000,
      color: reward?.color || SWATCH,
      cooldown: reward?.cooldown ?? 0,
      onRedeem: 'fulfill',
      replyMessage: ''
    };
    inspector.open('reward', saved);
    draft = { ...saved };
  }

  function explain(reply: RewardReply | null) {
    if (reply?.missingScope) toast('danger', t('channelpoints.reconnect'));
    else if (reply?.duplicateTitle) toast('danger', t('channelpoints.toastDuplicateTitle'));
    else if (reply?.notAffiliate) toast('danger', t('channelpoints.toastNotAffiliate'));
    else if (reply?.code === 'not_found') toast('danger', t('playQueue.refused.changed'));
    else toast('danger', reply?.error ?? t('playQueue.actionFailed'));
  }

  async function send(action: 'saveReward' | 'deleteReward', fields: Record<string, string>): Promise<boolean> {
    working = true;
    const body = new FormData();
    for (const [name, value] of Object.entries(fields)) body.set(name, value);
    try {
      const reply = await postAction<RewardReply>(action, body);
      missingScope = !!reply?.missingScope;
      if (reply?.ok) await refresh();
      else explain(reply);
      return !!reply?.ok;
    } finally {
      working = false;
    }
  }

  async function save(event: SubmitEvent) {
    event.preventDefault();
    if (!draft || working) return;
    if (Object.keys(failed).length) {
      attempted = true;
      void focusFirstInvalid(form);
      return;
    }
    const request = inspector.beginSave();
    const saved = await send('saveReward', {
      reward_id: reward?.id ?? '',
      title: draft.title,
      cost: String(draft.cost),
      color: draft.color,
      cooldown: String(draft.cooldown)
    });
    if (request) inspector.resolved(request.requestId, { type: saved ? 'success' : 'error' });
    if (saved) toast('success', t('playQueue.reward.saved'));
  }

  async function remove() {
    const removed = await send('deleteReward', { reward_id: reward?.id ?? '' }).finally(() => { removing = false; });
    if (!removed) return;
    close();
    toast('success', t('playQueue.reward.removed'));
  }
</script>

<SettingsRow icon="gem" title={t('playQueue.reward.title')} help={t('playQueue.reward.hint')}>
  {#if missingScope}
    <AlertBanner tone="warning">
      {t('channelpoints.reconnect')}
      {#snippet actions()}
        <ButtonLink variant="primary" href="/login?next=/playqueue" data-sveltekit-reload>{t('channelpoints.reconnectCta')}</ButtonLink>
      {/snippet}
    </AlertBanner>
  {/if}
  <ModuleRewardRow
    label={t('playQueue.reward.defaultTitle')}
    {reward}
    bound={reward !== null}
    swatch={SWATCH}
    controls={EDITOR_ID}
    expanded={inspector.isOpen}
    onExpand={toggle}
    onDelete={() => (removing = true)}
  />
  <Collapse id={EDITOR_ID} open={inspector.isOpen}>
    <div>
      {#if draft}
        <form novalidate onsubmit={save} bind:this={form}>
          <RewardCoreFields
            bind:draft
            {errors}
            idPrefix="play-queue"
            withReply={false}
            labels={{
              title: t('spotify.fields.title'),
              cost: t('spotify.fields.cost'),
              color: t('spotify.fields.color'),
              cooldown: t('spotify.fields.cooldown'),
              cooldownTag: t('spotify.fields.cooldownTag')
            }}
          />
          <EditorFooter
            status={inspector.status}
            dirty={inspector.dirty}
            canSave={(reward === null || inspector.dirty) && !working && !disabled}
            saveLabel={reward ? t('common.save') : t('playQueue.reward.create')}
            onCancel={() => discard.guard(close)}
          />
        </form>
      {/if}
    </div>
  </Collapse>
</SettingsRow>

<ConfirmDialog
  open={discard.open}
  title={t('spotify.discardTitle')}
  body={t('spotify.discardBody')}
  confirmLabel={t('spotify.discard')}
  cancelLabel={t('spotify.keepEditing')}
  tone="danger"
  onConfirm={discard.confirm}
  onCancel={discard.cancel}
/>

<ConfirmDialog
  open={removing}
  title={t('playQueue.reward.deleteTitle')}
  body={t('playQueue.reward.deleteBody')}
  confirmLabel={t('common.delete')}
  cancelLabel={t('common.cancel')}
  tone="danger"
  busy={working}
  onConfirm={remove}
  onCancel={() => (removing = false)}
/>

<style>
  form { --field-mb: 0; display: grid; grid-template-columns: minmax(0, 1fr); gap: 20px; padding-top: 24px; min-height: 0; }
</style>
