<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { enhance, type SubmitFunction } from '$app/forms';
  import { beforeNavigate, invalidateAll } from '$app/navigation';
  import { page } from '$app/state';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import EditorFooter from '@bagel/ui/svelte/EditorFooter.svelte';
  import InspectorSurface from '@bagel/ui/svelte/InspectorSurface.svelte';
  import PageToolbar from '@bagel/ui/svelte/PageToolbar.svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import DeckLayout from '@bagel/ui/svelte/DeckLayout.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import { createDiscardGuard } from '@bagel/ui/svelte/discard-guard';
  import { toast } from '@bagel/ui/svelte/toast';
  import {
    getI18n,
    blankTimer,
    type TimerDef,
    MasterToggle,
    actionPayload,
    toastFailure
  } from '@bagel/kit';
  import { untrack } from 'svelte';
  import { createInspector } from '@bagel/ui/svelte/inspector';
  import TimerRow from '#lib/components/timers/TimerRow.svelte';
  import { focusFirstInvalid } from '@bagel/ui/svelte/forms';
  import { firstTimerError } from '#lib/timer-validation';
  import { timerEnabledForSave } from '#lib/components/timers/timer-draft';
  import { postAction, reseedOnChange } from '#lib/client-actions.svelte';
  import { warmOnIntent } from '#lib/warm-on-intent';
  const loadTimerEditor = () => import('#lib/components/timers/TimerEditor.svelte');

  let data = $props();
  const { t } = getI18n();

  // svelte-ignore state_referenced_locally
  let timers = $state<TimerDef[]>(data.timers ?? []);
  // svelte-ignore state_referenced_locally
  let enabled = $state<boolean>(data.enabled ?? false);
  reseedOnChange(() => data.timers, (next) => {
    timers = next ?? [];
  });
  reseedOnChange(() => data.enabled, (next) => {
    enabled = next ?? false;
  });

  const rows = $derived(timers.toSorted((a, b) => a.intervalSeconds - b.intervalSeconds));

  const NEW = '__new__';
  const inspector = createInspector<TimerDef>();
  let draft = $state<TimerDef | null>(null);
  let busy = $state(false);
  let toggling = $state<string | null>(null);
  const pendingUndos: { timer: TimerDef; board: string }[] = [];
  let validationAttempted = $state(false);
  let formEl = $state<HTMLFormElement | null>(null);
  let editorSession = $state(0);

  $effect(() => {
    const snap = draft ? { ...draft } : null;
    if (snap) untrack(() => inspector.edit(snap));
  });

  const creating = $derived(inspector.selectedId === NEW);
  const canSave = $derived(!busy && (creating || inspector.dirty));

  const discard = createDiscardGuard(() => inspector.dirty, () => {
    inspector.reset();
    draft = null;
  });
  const guarded = discard.guard;

  beforeNavigate(({ cancel, resume, willUnload }) => {
    if (!inspector.dirty) return;
    cancel();
    if (!willUnload) guarded(resume);
  });

  function openNew() {
    guarded(() => {
      validationAttempted = false;
      const b = { ...blankTimer(), id: crypto.randomUUID() };
      inspector.open(NEW, b);
      draft = { ...b };
      editorSession++;
    });
  }
  function settleCreated(saved: TimerDef) {
    const latest = inspector.dirty ? draft : null;
    if (latest) {
      inspector.open(saved.id, saved);
      inspector.edit({ ...latest });
      return;
    }
    inspector.reset();
    draft = null;
  }
  function openEdit(tmr: TimerDef) {
    if (inspector.selectedId === tmr.id) {
      closeInspector();
      return;
    }
    guarded(() => {
      validationAttempted = false;
      inspector.open(tmr.id, { ...tmr });
      draft = { ...tmr };
      editorSession++;
    });
  }
  function closeInspector() {
    guarded(() => {
      validationAttempted = false;
      inspector.reset();
      draft = null;
    });
  }
  const failed = toastFailure(toast);

  const saveSubmit: SubmitFunction = (input) => {
    if (busy) return input.cancel();
    if (!draft || firstTimerError(draft)) {
      validationAttempted = true;
      input.cancel();
      void focusFirstInvalid(formEl);
      return;
    }
    const live = timers.find((timer) => timer.id === draft?.id);
    const enabled = timerEnabledForSave(draft.enabled, inspector.state.committed?.enabled, live?.enabled);
    if (draft.enabled !== enabled) {
      draft.enabled = enabled;
      inspector.rebase({ enabled });
    }
    input.formData.set('timer', JSON.stringify(draft));
    inspector.edit({ ...draft });
    const started = inspector.beginSave();
    const wasCreating = creating;
    busy = true;
    return async ({ result }) => {
      const payload = actionPayload(result);
      const ok = result.type === 'success' && payload?.ok === true;
      const applied = started ? inspector.resolved(started.requestId, { type: ok ? 'success' : 'error' }) : false;
      if (ok) {
        toast('success', t(wasCreating ? 'timers.toastCreated' : 'timers.toastSaved'));
        const created = wasCreating && applied ? started : null;
        if (created) settleCreated(created.snapshot);
        await invalidateAll().catch(() => {});
      } else {
        failed(payload, t('timers.toastSaveFailed'));
      }
      finishWrite();
    };
  };

  function setTimerEnabled(id: string, next: boolean) {
    timers = timers.map((timer) => (timer.id === id ? { ...timer, enabled: next } : timer));
    if (draft?.id !== id) return;
    draft.enabled = next;
    inspector.rebase({ enabled: next });
  }

  const toggleSubmit =
    (tmr: TimerDef): SubmitFunction =>
    ({ cancel }) => {
      if (busy) return cancel();
      const next = !tmr.enabled;
      toggling = tmr.id;
      busy = true;
      return async ({ result }) => {
        const payload = actionPayload(result);
        if (result.type === 'success' && payload?.ok) setTimerEnabled(tmr.id, next);
        else failed(payload, t('timers.toastToggleFailed'));
        toggling = null;
        finishWrite();
      };
    };

  async function onDelete(tmr: TimerDef) {
    if (busy) return;
    busy = true;
    const board = data.board as string;
    const fd = new FormData();
    fd.set('id', tmr.id);
    const res = await postAction('delete', fd);
    if (!res?.ok) {
      failed(res ?? undefined, t('timers.toastDeleteFailed'));
      finishWrite();
      return;
    }
    timers = timers.filter((x) => x.id !== tmr.id);
    if (inspector.selectedId === tmr.id) {
      inspector.reset();
      draft = null;
    }
    toast('success', t('timers.toastDeleted'), {
      undoLabel: t('timers.undo'),
      onUndo: () => {
        pendingUndos.push({ timer: tmr, board });
        if (!busy) finishWrite();
      }
    });
    finishWrite();
  }

  function finishWrite() {
    busy = false;
    const next = pendingUndos.shift();
    if (next) void undoDelete(next.timer, next.board);
  }

  async function undoDelete(tmr: TimerDef, board: string) {
    if (page.data.board !== board) {
      toast('danger', t('common.boardChanged'));
      finishWrite();
      return;
    }
    busy = true;
    const fd = new FormData();
    fd.set('timer', JSON.stringify(tmr));
    fd.set('restore', '1');
    const res = await postAction('create', fd, '/timers');
    if (!res?.ok) {
      failed(res ?? undefined, t('timers.toastDeleteFailed'));
      finishWrite();
      return;
    }
    timers = [...timers.filter((timer) => timer.id !== tmr.id), tmr];
    if (location.pathname === '/timers') await invalidateAll().catch(() => {});
    finishWrite();
  }
</script>

<section class="screen active" use:warmOnIntent={[loadTimerEditor]}>
  <PageHead eyebrow={t('timers.eyebrow')} description={t('timers.description')}>
    {t('timers.titlePre')}<em>{t('timers.titleEm')}</em>
  </PageHead>

  {#if data.degraded}
    <AlertBanner>{t('timers.degraded')}</AlertBanner>
  {/if}

  <PageToolbar>
    {#snippet leading()}
      <MasterToggle
        action="?/toggle"
        bind:enabled
        label={t('timers.botOn')}
        hint={t('timers.botOnHint')}
        ariaLabel={t('timers.botOn')}
        failMessage={t('timers.toastToggleFailed')}
      />
    {/snippet}
    {#snippet trailing()}
      <Button variant="primary" onclick={openNew} disabled={creating}>
        {t('timers.newTimer')}
      </Button>
    {/snippet}
  </PageToolbar>

  <DeckLayout inspecting={inspector.isOpen}>
    <DeckList>
      <div>
        {#each rows as tmr, i (tmr.id)}
          <TimerRow
            timer={tmr}
            index={i + 1}
            expanded={inspector.selectedId === tmr.id}
            {busy}
            onExpand={() => openEdit(tmr)}
            onDelete={() => onDelete(tmr)}
            toggleSubmit={toggleSubmit(tmr)}
          />
        {/each}
        {#if rows.length === 0}
          <EmptyState title={t('timers.emptyTitle')} body={t('timers.emptySub')}>
            <Button variant="primary" onclick={openNew}>{t('timers.newTimer')}</Button>
          </EmptyState>
        {/if}
      </div>
    </DeckList>

    {#if inspector.isOpen && draft}
      <InspectorSurface
        open
        title={creating ? t('timers.newTimer') : t('timers.editing')}
        controls="timer-editor"
        closeLabel={t('common.cancel')}
        onClose={closeInspector}
      >
        <form
          method="POST"
          action={creating ? '?/create' : '?/update'}
          novalidate
          use:enhance={saveSubmit}
          class="inspector-form"
          bind:this={formEl}
        >
          <input type="hidden" name="timer" value={JSON.stringify(draft)} />
          <Scroller fill padding="16px" smooth>
            {#key editorSession}
              {#await loadTimerEditor() then { default: TimerEditor }}
                <TimerEditor bind:draft attempted={validationAttempted} activeLocked={toggling === draft.id} />
              {/await}
            {/key}
          </Scroller>
          <EditorFooter
            status={inspector.status}
            dirty={inspector.dirty}
            {canSave}
            saveLabel={creating ? t('timers.create') : t('timers.saveChanges')}
            cancelLabel={t('common.cancel')}
            savingLabel={t('timers.saving')}
            savedLabel={t('timers.saved')}
            errorLabel={t('timers.toastSaveFailed')}
            dirtyLabel={t('timers.unsavedChanges')}
            onCancel={closeInspector}
          />
        </form>
      </InspectorSurface>
    {/if}
  </DeckLayout>
</section>

<ConfirmDialog
  open={discard.open}
  title={t('timers.discardTitle')}
  body={t('timers.discardBody')}
  confirmLabel={t('timers.discard')}
  cancelLabel={t('timers.keepEditing')}
  onCancel={discard.cancel}
  onConfirm={discard.confirm}
  tone="danger"
/>

<style>
  .inspector-form { display: flex; flex-direction: column; min-height: 0; flex: 1; }
</style>
