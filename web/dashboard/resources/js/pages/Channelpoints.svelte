<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
	import '@bagel/ui/styles/elements/layout.css';
  import { enhance, type ActionResult, type SubmitFunction } from '$app/forms';
  import { beforeNavigate, invalidateAll } from '$app/navigation';
  import { untrack } from 'svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import EditorFooter from '@bagel/ui/svelte/EditorFooter.svelte';
  import InspectorSurface from '@bagel/ui/svelte/InspectorSurface.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import PageToolbar from '@bagel/ui/svelte/PageToolbar.svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import DeckLayout from '@bagel/ui/svelte/DeckLayout.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { focusFirstInvalid } from '@bagel/ui/svelte/forms';
  import { createDiscardGuard } from '@bagel/ui/svelte/discard-guard';
  import {
    getI18n,
    blankReward,
    type ChannelPointReward,
    MasterToggle,
    actionPayload,
    type ActionOk
  } from '@bagel/kit';
  import { createInspector } from '@bagel/ui/svelte/inspector';
  import RewardRow from '#lib/components/channelpoints/RewardRow.svelte';
  import { namespaceRewardMessage, rewardDraftFrom, rewardErrors } from '#lib/components/channelpoints/reward-draft';
  import { reseedOnChange } from '#lib/client-actions.svelte';
  import { warmOnIntent } from '#lib/warm-on-intent';
  const loadRewardEditor = () => import('#lib/components/channelpoints/RewardEditor.svelte');

  let data = $props();
  const { t } = getI18n();

  // svelte-ignore state_referenced_locally
  let rewards = $state<ChannelPointReward[]>(data.rewards ?? []);
  // svelte-ignore state_referenced_locally
  let enabled = $state<boolean>(data.enabled ?? false);
  reseedOnChange(() => data.rewards, (value) => { rewards = value ?? []; });
  reseedOnChange(() => data.enabled, (value) => { enabled = value ?? false; });

  const rows = $derived(rewards.toSorted((a, b) => a.title.localeCompare(b.title)));

  let missingScope = $state(false);

  const NEW = '__new__';
  const inspector = createInspector<ChannelPointReward>();
  let draft = $state<ChannelPointReward | null>(null);
  let counterOn = $state(false);
  let pointsOn = $state(false);
  let busy = $state(false);
  let toggling = $state<Record<string, boolean>>({});
  let validationAttempted = $state(false);
  let formEl = $state<HTMLFormElement | null>(null);

  $effect(() => {
    const snap = draft ? { ...draft } : null;
    if (snap) untrack(() => inspector.edit(snap));
  });

  const creating = $derived(inspector.selectedId === NEW);
  const canSave = $derived(creating || inspector.dirty);

  function doClose() {
    validationAttempted = false;
    inspector.reset();
    draft = null;
  }

  const discard = createDiscardGuard(() => inspector.dirty, doClose);

  beforeNavigate(({ cancel, resume, type }) => {
    if (type === 'goto' || !inspector.dirty) return;
    cancel();
    if (type !== 'leave') discard.guard(resume);
  });

  function openDraft(id: string, reward: ChannelPointReward) {
    validationAttempted = false;
    const base = rewardDraftFrom(reward);
    counterOn = !!base.counter.trim();
    pointsOn = base.points > 0;
    inspector.open(id, base);
    draft = { ...base };
  }
  function openNew() {
    discard.guard(() => openDraft(NEW, blankReward()));
  }
  function openEdit(r: ChannelPointReward) {
    if (inspector.selectedId === r.id) {
      closeEditor();
      return;
    }
    discard.guard(() => openDraft(r.id, r));
  }
  function closeEditor() {
    discard.guard(doClose);
  }

  type RewardActionOk = ActionOk & { missingScope?: boolean; duplicateTitle?: boolean; notAffiliate?: boolean };

  function failed(payload: RewardActionOk | undefined, fallback: string) {
    if (payload?.missingScope) {
      missingScope = true;
      doClose();
      return;
    }
    if (payload?.duplicateTitle) {
      toast('danger', t('channelpoints.toastDuplicateTitle'));
      return;
    }
    if (payload?.notAffiliate) {
      toast('danger', t('channelpoints.toastNotAffiliate'));
      return;
    }
    toast('danger', payload?.error ?? fallback);
  }

  const saveSubmit: SubmitFunction = (input) => {
    if (!draft || busy) {
      input.cancel();
      return;
    }
    if (toggling[draft.id]) return input.cancel();
    if (Object.keys(rewardErrors(draft, counterOn, pointsOn)).length) {
      validationAttempted = true;
      input.cancel();
      void focusFirstInvalid(formEl);
      return;
    }
    const message = namespaceRewardMessage(draft.message);
    const payload = { ...draft, message };
    input.formData.set('reward', JSON.stringify(payload));
    input.formData.set('counter_enabled', counterOn ? 'true' : 'false');
    const started = inspector.beginSave();
    const requestId = started?.requestId;
    const wasCreating = creating;
    busy = true;
    return ({ result }) => finishSave(result, requestId, wasCreating, payload.title);
  };

  function rewardSaved(requestId: string | undefined, ok: boolean) {
    if (!requestId) return false;
    return inspector.resolved(requestId, { type: ok ? 'success' : 'error' });
  }

  async function finishSave(result: ActionResult, requestId: string | undefined, wasCreating: boolean, name: string) {
    busy = false;
    const reply = actionPayload<RewardActionOk>(result);
    const ok = result.type === 'success' && reply?.ok === true;
    const applied = rewardSaved(requestId, ok);
    if (!ok) {
      failed(reply, t('channelpoints.toastSaveFailed'));
      return;
    }
    toast('success', t(wasCreating ? 'channelpoints.toastCreated' : 'channelpoints.toastSaved', { name }));
    if (wasCreating && applied) doClose();
    await invalidateAll();
  }

  const toggleSubmit =
    (r: ChannelPointReward): SubmitFunction =>
    (input) => {
      const was = r.isEnabled;
      if (rewardPending(r.id)) return input.cancel();
      toggling[r.id] = true;
      const setEnabled = (isEnabled: boolean) => {
        rewards = rewards.map((x) => (x.id === r.id ? { ...x, isEnabled } : x));
        if (draft && inspector.selectedId === r.id) {
          draft = { ...draft, isEnabled };
          inspector.rebase({ isEnabled });
        }
      };
      setEnabled(!was);
      return async ({ result }) => {
        delete toggling[r.id];
        const payload = actionPayload<RewardActionOk>(result);
        if (result.type === 'success' && payload?.ok) return;
        setEnabled(was);
        failed(payload, t('channelpoints.toastToggleFailed'));
      };
    };

  function rewardPending(id: string): boolean {
    const saving = busy && inspector.selectedId === id;
    return !!toggling[id] || saving;
  }

  let deleteTarget = $state<ChannelPointReward | null>(null);
  let deleting = $state(false);
  let deleteForm = $state<HTMLFormElement | null>(null);

  const deleteSubmit: SubmitFunction = () => {
    deleting = true;
    return async ({ result }) => {
      deleting = false;
      const target = deleteTarget;
      deleteTarget = null;
      const payload = actionPayload<RewardActionOk>(result);
      if (result.type === 'success' && payload?.ok) {
        if (target) {
          rewards = rewards.filter((x) => x.id !== target.id);
          if (inspector.selectedId === target.id) doClose();
          toast('success', t('channelpoints.toastDeleted', { name: target.title }));
        }
        await invalidateAll();
        return;
      }
      failed(payload, t('channelpoints.toastDeleteFailed'));
    };
  };

  const selected = $derived(
    inspector.selectedId && !creating ? rewards.find((r) => r.id === inspector.selectedId) : undefined
  );
</script>

<section class="screen active" use:warmOnIntent={[loadRewardEditor]}>
  <PageHead eyebrow={t('channelpoints.eyebrow')} description={t('channelpoints.description')}>
    {t('channelpoints.titlePre')}<em>{t('channelpoints.titleEm')}</em>
  </PageHead>

  {#if data.degraded}
    <AlertBanner>{t('channelpoints.degraded')}</AlertBanner>
  {/if}

  {#if missingScope}
    <AlertBanner tone="warning">
      {t('channelpoints.reconnect')}
      {#snippet actions()}
        <ButtonLink variant="primary" href="/login?next=/channelpoints" data-sveltekit-reload>{t('channelpoints.reconnectCta')}</ButtonLink>
      {/snippet}
    </AlertBanner>
  {/if}

  <PageToolbar>
    {#snippet leading()}
      <MasterToggle
        action="?/toggle"
        bind:enabled
        label={t('channelpoints.botOn')}
        hint={t('channelpoints.botOnHint')}
        ariaLabel={t('channelpoints.botOn')}
        failMessage={t('channelpoints.toastToggleFailed')}
      />
    {/snippet}
    {#snippet trailing()}
      <Button variant="primary" onclick={openNew} disabled={creating}>
        {t('channelpoints.newReward')}
      </Button>
    {/snippet}
  </PageToolbar>

  <DeckLayout inspecting={inspector.isOpen}>
    <DeckList>
      {#if rows.length}
        <ul class="bb-list" aria-label={t('channelpoints.listLabel')}>
          {#each rows as r, i (r.id)}
            <RewardRow
              reward={r}
              index={i + 1}
              expanded={inspector.selectedId === r.id}
              onExpand={() => openEdit(r)}
              onDelete={() => (deleteTarget = r)}
              pending={rewardPending(r.id)}
              toggleSubmit={toggleSubmit(r)}
            />
          {/each}
        </ul>
      {:else}
        <EmptyState title={t('channelpoints.emptyTitle')} body={t('channelpoints.emptySub')}>
          <Button variant="primary" onclick={openNew}>{t('channelpoints.newReward')}</Button>
        </EmptyState>
      {/if}
    </DeckList>

    {#if inspector.isOpen && draft}
      <InspectorSurface
        open
        title={creating ? t('channelpoints.newReward') : t('channelpoints.editing', { name: selected?.title ?? '' })}
        controls="reward-editor"
        closeLabel={t('common.cancel')}
        onClose={closeEditor}
      >
        <form
          method="POST"
          action={creating ? '?/create' : '?/update'}
          novalidate
          use:enhance={saveSubmit}
          class="inspector-form"
          bind:this={formEl}
        >
          <Scroller fill padding="16px" smooth inert={busy && creating}>
            {#key inspector.selectedId}
              {#await loadRewardEditor() then { default: RewardEditor }}
                <RewardEditor bind:draft bind:counterOn bind:pointsOn attempted={validationAttempted} />
                {#if selected?.counter && !inspector.dirty}
                  <ButtonLink variant="secondary" block href={`/counters?c=${encodeURIComponent(selected.counter)}&reward=${encodeURIComponent(selected.id)}`}>
                    {t('counters.manageValues')}
                  </ButtonLink>
                {/if}
              {/await}
            {/key}
          </Scroller>
          <EditorFooter
            status={inspector.status}
            dirty={inspector.dirty}
            canSave={canSave && !busy && !toggling[draft.id]}
            saveLabel={creating ? t('channelpoints.create') : t('channelpoints.saveChanges')}
            cancelLabel={t('common.cancel')}
            savingLabel={t('channelpoints.saving')}
            savedLabel={t('channelpoints.saved')}
            errorLabel={t('channelpoints.toastSaveFailed')}
            dirtyLabel={t('channelpoints.unsavedChanges')}
            onCancel={closeEditor}
          />
        </form>
      </InspectorSurface>
    {/if}
  </DeckLayout>
</section>

<ConfirmDialog
  open={discard.open}
  title={t('channelpoints.discardTitle')}
  body={t('channelpoints.discardBody')}
  confirmLabel={t('channelpoints.discard')}
  cancelLabel={t('channelpoints.keepEditing')}
  onCancel={discard.cancel}
  onConfirm={discard.confirm}
  tone="danger"
/>

<ConfirmDialog
  open={deleteTarget !== null}
  title={t('channelpoints.deleteTitle')}
  body={t('channelpoints.deleteBody', { name: deleteTarget?.title ?? '' })}
  confirmLabel={t('channelpoints.del')}
  cancelLabel={t('common.cancel')}
  busy={deleting}
  onCancel={() => (deleteTarget = null)}
  onConfirm={() => deleteForm?.requestSubmit()}
  tone="danger"
/>
<form method="POST" action="?/delete" use:enhance={deleteSubmit} bind:this={deleteForm} hidden>
  <input type="hidden" name="id" value={deleteTarget?.id ?? ''} />
</form>

<style>
  .inspector-form { display: flex; flex-direction: column; min-height: 0; flex: 1; }
</style>
