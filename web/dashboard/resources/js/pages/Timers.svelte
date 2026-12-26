<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { enhance, type SubmitFunction } from '$app/forms';
  import { invalidateAll } from '$app/navigation';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import EditorFooter from '@bagel/ui/svelte/EditorFooter.svelte';
  import InspectorSurface from '@bagel/ui/svelte/InspectorSurface.svelte';
  import ModulePageHead from '#lib/components/modules/ModulePageHead.svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import DeckLayout from '@bagel/ui/svelte/DeckLayout.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import { createDiscardGuard } from '@bagel/ui/svelte/discard-guard';
  import { toast } from '@bagel/ui/svelte/toast';
  import {
    type ActionOk,
    getI18n,
    blankTimer,
    type TimerDef,
    MasterToggle,
    actionPayload,
    toastFailure
  } from '@bagel/kit';
  import { MOD } from '@bagel/kit/catalog';
  import { untrack } from 'svelte';
  import { createInspector } from '@bagel/ui/svelte/inspector';
  import TimerRow from '#lib/components/timers/TimerRow.svelte';
  import { focusFirstInvalid } from '@bagel/ui/svelte/forms';
  import { firstTimerError } from '#lib/timer-validation';
  import { postAction, reseedOnChange } from '#lib/client-actions.svelte';
  import { rebaseFields } from '#lib/changed-fields';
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
  let validationAttempted = $state(false);
  let formEl = $state<HTMLFormElement | null>(null);
  let editorSession = $state(0);

  $effect(() => {
    const snap = draft ? { ...draft } : null;
    if (snap) untrack(() => inspector.edit(snap));
  });

  const creating = $derived(inspector.selectedId === NEW);
  let toggling = $state<string[]>([]);
  const canSave = $derived(creating || (inspector.dirty && !toggling.includes(inspector.selectedId ?? '')));

  const discard = createDiscardGuard(() => inspector.dirty, () => {
    inspector.reset();
    draft = null;
  });
  const guarded = discard.guard;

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
  async function keepEditsOnLatest(opened: TimerDef) {
    await invalidateAll();
    const latest = (data.timers as TimerDef[] | undefined)?.find((x) => x.id === opened.id);
    if (!latest || !draft || inspector.selectedId !== opened.id) return;
    const next = rebaseFields(opened, $state.snapshot(draft), latest);
    inspector.open(latest.id, { ...latest });
    draft = next;
    editorSession++;
  }

  const saveSubmit: SubmitFunction = (input) => {
    if (!draft || firstTimerError(draft)) {
      validationAttempted = true;
      input.cancel();
      void focusFirstInvalid(formEl);
      return;
    }
    const opened = inspector.state.committed;
    const started = inspector.beginSave();
    const wasCreating = creating;
    busy = true;
    return async ({ result }) => {
      busy = false;
      const payload = actionPayload<ActionOk & { code?: string }>(result);
      const ok = result.type === 'success' && payload?.ok === true;
      const applied = started ? inspector.resolved(started.requestId, { type: ok ? 'success' : 'error' }) : false;
      if (ok) {
        toast('success', t(wasCreating ? 'timers.toastCreated' : 'timers.toastSaved'));
        const created = wasCreating && applied ? started : null;
        if (created) settleCreated(created.snapshot);
        await invalidateAll();
      } else if (opened && payload?.code === 'conflict') {
        toast('danger', t('timers.errChanged'));
        await keepEditsOnLatest(opened);
      } else {
        failed(payload, t('timers.toastSaveFailed'));
      }
    };
  };

  const toggleSubmit =
    (tmr: TimerDef): SubmitFunction =>
    () => {
      const was = tmr.enabled;
      const setEnabled = (value: boolean) => {
        timers = timers.map((x) => (x.id === tmr.id ? { ...x, enabled: value } : x));
        if (draft && inspector.selectedId === tmr.id) {
          draft = { ...draft, enabled: value };
          inspector.rebase({ enabled: value });
        }
      };
      setEnabled(!was);
      toggling = [...toggling, tmr.id];
      return async ({ result }) => {
        toggling = toggling.filter((id) => id !== tmr.id);
        const payload = actionPayload(result);
        if (result.type === 'success' && payload?.ok) return;
        setEnabled(was);
        failed(payload, t('timers.toastToggleFailed'));
      };
    };

  async function onDelete(tmr: TimerDef) {
    timers = timers.filter((x) => x.id !== tmr.id);
    if (inspector.selectedId === tmr.id) {
      inspector.reset();
      draft = null;
    }
    const fd = new FormData();
    fd.set('id', tmr.id);
    const res = await postAction('delete', fd);
    if (!res?.ok) {
      timers = [...timers, tmr];
      failed(res ?? undefined, t('timers.toastDeleteFailed'));
      return;
    }
    toast('success', t('timers.toastDeleted'), {
      undoLabel: t('timers.undo'),
      onUndo: () => undoDelete(tmr)
    });
  }
  async function undoDelete(tmr: TimerDef) {
    const fd = new FormData();
    fd.set('timer', JSON.stringify(tmr));
    fd.set('restore', '1');
    const res = await postAction('create', fd, '/timers');
    if (!res?.ok) {
      failed(res ?? undefined, t('timers.toastSaveFailed'));
      return;
    }
    timers = [...timers.filter((x) => x.id !== tmr.id), tmr];
    await invalidateAll();
  }
</script>

<section class="screen active timers" aria-label={t('timers.eyebrow')} use:warmOnIntent={[loadTimerEditor]}>
  <ModulePageHead id={MOD.timers} description={t('timers.description')}>
    {t('timers.titlePre')}<em>{t('timers.titleEm')}</em>
    {#snippet trailing()}
      <MasterToggle
        action="?/toggle"
        bind:enabled
        label={t('timers.botOn')}
        hint={t('timers.botOnHint')}
        failMessage={t('timers.toastToggleFailed')}
      />
    {/snippet}
  </ModulePageHead>

  {#if data.degraded}
    <AlertBanner>{t('timers.degraded')}</AlertBanner>
  {/if}

  {#snippet newTimer()}
    <Button variant="primary" onclick={openNew} disabled={creating}>
      <Icon name="plus" size={16} />
      <bb-fit>{t('timers.newTimer')}</bb-fit>
    </Button>
  {/snippet}

  <DeckLayout easeOpen inspecting={inspector.isOpen}>
    <DeckList plain>
      <div>
        {#if rows.length}
          <CardHead variant="list" headingLevel={2} title={t('modules.catalog.timers.label')} count={rows.length} actions={newTimer} />
        {/if}
        {#each rows as tmr, i (tmr.id)}
          <TimerRow
            timer={tmr}
            index={i + 1}
            expanded={inspector.selectedId === tmr.id}
            onExpand={() => openEdit(tmr)}
            onDelete={() => onDelete(tmr)}
            toggleSubmit={toggleSubmit(tmr)}
          />
        {:else}
          <EmptyState title={t('timers.emptyTitle')} body={t('timers.emptySub')}>
            {@render newTimer()}
          </EmptyState>
        {/each}
      </div>
    </DeckList>

    {#if inspector.isOpen && draft}
      <InspectorSurface
        open
        title={creating ? t('timers.newTimer') : t('timers.editing')}
        controls="timer-editor"
        style="--bb-chat-entry: none"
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
          <input type="hidden" name="before" value={creating ? '' : JSON.stringify(inspector.state.committed)} />
          <Scroller fill padding="16px" smooth>
            {#key editorSession}
              {#await loadTimerEditor() then { default: TimerEditor }}
                <TimerEditor bind:draft attempted={validationAttempted} />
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
  .timers { container-type: inline-size; }
  .inspector-form { display: flex; flex-direction: column; min-height: 0; flex: 1; }
</style>
