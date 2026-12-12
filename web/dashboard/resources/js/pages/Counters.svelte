<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import Select from '@bagel/ui/svelte/Select.svelte';
  import { enhance, type ActionResult, type SubmitFunction } from '$app/forms';
  import { afterNavigate, goto, reloadPage, trackPage } from '$app/navigation';
  import { tick, untrack } from 'svelte';
  import { SvelteMap, SvelteSet } from 'svelte/reactivity';
  import { createInspector } from '@bagel/ui/svelte/inspector';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import PageToolbar from '@bagel/ui/svelte/PageToolbar.svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import DeckLayout from '@bagel/ui/svelte/DeckLayout.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import InspectorSurface from '@bagel/ui/svelte/InspectorSurface.svelte';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import FieldError from '@bagel/ui/svelte/FieldError.svelte';
  import EditorFooter from '@bagel/ui/svelte/EditorFooter.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import Disclosure from '@bagel/ui/svelte/Disclosure.svelte';
  import Divider from '@bagel/ui/svelte/Divider.svelte';
  import Label from '@bagel/ui/svelte/Label.svelte';
  import Table from '@bagel/ui/svelte/Table.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import { guardEdits } from '@bagel/kit/inertia';
  import { toast } from '@bagel/ui/svelte/toast';
  import {
    getI18n,
    COUNTER_SCOPES,
    type CounterDef,
    type CounterEntryView,
    type CounterScope,
    actionPayload,
    toastFailure
  } from '@bagel/kit';
  import CounterRow from '#lib/components/counters/CounterRow.svelte';
  import { postAction, reseedOnChange } from '#lib/client-actions.svelte';
  import { focusFirstInvalid } from '@bagel/ui/svelte/forms';
  import { formatCounterValue, normalizeCounterName, parseCounterValue } from '@bagel/kit/validation';

  let data = $props();
  const { t } = getI18n();
  const failed = toastFailure(toast);

  // svelte-ignore state_referenced_locally
  let items = $state<CounterDef[]>(data.counters ?? []);
  reseedOnChange(() => data.counters, (next) => {
    items = next ?? [];
  });

  let search = $state('');
  const scopeOptions = $derived([
    t('counters.filterAll'),
    ...COUNTER_SCOPES.map((s) => scopeTag[s]),
  ]);
  let scopeLabelPicked = $state(t('counters.filterAll'));
  const scopeFilter = $derived<CounterScope | 'all'>(
    COUNTER_SCOPES.find((s) => scopeTag[s] === scopeLabelPicked) ?? 'all',
  );
  const rows = $derived(
    items
      .filter((c) => c.name.toLowerCase().includes(search.toLowerCase()))
      .filter((c) => scopeFilter === 'all' || c.scope === scopeFilter)
      .toSorted((a, b) => a.name.localeCompare(b.name))
  );

  const scopeTag: Record<CounterScope, string> = {
    channel: t('counters.tagChannel'),
    viewer: t('counters.tagViewer'),
    command: t('counters.tagCommand'),
    viewer_command: t('counters.tagViewerCommand')
  };

  const scopeLabel: Record<CounterScope, string> = {
    channel: t('counters.scopeChannel'),
    viewer: t('counters.scopeViewer'),
    command: t('counters.scopeCommand'),
    viewer_command: t('counters.scopeViewerCommand')
  };

  function postSet(name: string, value: string, entry: CounterEntryView) {
    const fields: Record<string, string> = { name, value };
    if (entry.viewerId && entry.viewerId !== '0') fields.viewer_id = entry.viewerId;
    if (entry.command) fields.command = entry.command;
    return postAction('set', fields);
  }

  function focusSelect(node: HTMLElement) {
    const input = node.querySelector('input');
    input?.focus();
    input?.select();
  }

  const NEW = '__new__';
  type CounterDraft = { name: string; scope: CounterScope; value: string };
  const inspector = createInspector<CounterDraft>();
  let expanded = $state<string | null>(untrack(() => items.find((c) => c.name === data.selected && c.scope !== 'channel')?.name ?? null));
  let draft = $state<CounterDraft | null>(null);
  let attempted = $state(false);
  let saving = $state(false);
  let createForm = $state<HTMLFormElement | null>(null);
  let setForm = $state<HTMLFormElement | null>(null);

  $effect(() => {
    const snap = draft ? { ...draft } : null;
    if (snap) untrack(() => inspector.edit(snap));
  });

  const creating = $derived(expanded === NEW);
  const canSave = $derived(creating || inspector.dirty);
  const selected = $derived(expanded && expanded !== NEW ? items.find((c) => c.name === expanded) : undefined);
  const entriesReady = $derived(!!selected && data.selected === selected.name);
  const sources = $derived<{ value: string; label: string }[]>(entriesReady ? data.sources ?? [] : []);
  const canAdd = $derived(entriesReady && !data.sourcesUnavailable);
  let importOpen = $state(false);
  let importMounted = $state(false);
  let importDirty = $state(false);
  const canImport = $derived(canAdd && data.canImport);
  const loadImport = () => import('#lib/components/counters/CounterImport.svelte');

  const nameError = $derived(
    creating && attempted && !normalizeCounterName(draft?.name ?? '') ? t('counters.errName') : undefined
  );
  const valueError = $derived(
    selected?.scope === 'channel' && attempted && draft && parseCounterValue(draft.value) === null
      ? t('counters.errValue')
      : undefined
  );

  async function focusNameError() {
    await tick();
    document.getElementById('counter-name')?.focus();
  }

  const blankSub = () => ({
    renameValue: '',
    renameError: '',
    addUser: '',
    sourceID: '',
    addCommand: '',
    savedCommand: '',
    addValue: '0',
    adding: false,
    entryEdits: {} as Record<string, string>,
    addAttempted: false
  });
  let sub = $state(blankSub());
  const sourceID = $derived(sources.length > 1 && sub.sourceID ? sub.sourceID : data.sourceID ?? '');
  const source = $derived(sources.find((s) => s.value === sourceID));
  const command = $derived(sources.length ? source?.label ?? '' : sub.addCommand);

  function present(id: string | null, next: CounterDraft | null) {
    expanded = id;
    attempted = false;
    sub = blankSub();
    importOpen = false;
    importMounted = false;
    importDirty = false;
    if (id && next) {
      inspector.open(id, { ...next });
      draft = { ...next };
    } else {
      inspector.reset();
      draft = null;
    }
  }

  const dirty = $derived(
    inspector.dirty ||
    importDirty ||
    sub.addValue !== '0' ||
    Object.keys(sub.entryEdits).length > 0 ||
    sub.addCommand.trim() !== sub.savedCommand ||
    [sub.renameValue, sub.addUser].some((value) => value.trim() !== '')
  );
  const discard = guardEdits(() => dirty, { onDiscard: () => present(null, null) });

  afterNavigate(({ type }) => {
    if (type !== 'popstate' || expanded === data.selected) return;
    const counters: CounterDef[] = data.counters ?? [];
    const restored = counters.find((c) => c.name === data.selected && c.scope !== 'channel');
    present(restored?.name ?? null, null);
  });

  function syncSelection(name: string | null) {
    if (name) void goto(`/counters?c=${encodeURIComponent(name)}`, { reset: false });
    else if (data.selected) void goto('/counters', { reset: false });
  }

  function openNew() {
    discard.guard(() => {
      present(NEW, { name: '', scope: 'channel', value: '0' });
      syncSelection(null);
    });
  }

  function openCounter(c: CounterDef) {
    if (expanded === c.name) {
      closeEditor();
      return;
    }
    const next: CounterDraft | null = c.scope === 'channel' ? { name: c.name, scope: c.scope, value: c.value } : null;
    discard.guard(() => {
      present(c.name, next);
      syncSelection(next ? null : c.name);
    });
  }

  function closeEditor() {
    discard.guard(() => {
      present(null, null);
      syncSelection(null);
    });
  }

  function clearFilters() {
    search = '';
    scopeLabelPicked = t('counters.filterAll');
  }

  $effect(() => {
    if (!expanded || expanded === NEW) return;
    if (!items.some((c) => c.name === expanded)) present(null, null);
  });

  const inspectorTitle = $derived(
    expanded === NEW
      ? t('counters.newTitle')
      : selected && selected.scope !== 'channel'
        ? t('counters.entriesTitle', { name: selected.name })
        : (selected?.name ?? '')
  );

  function beginSaveRequest() {
    saving = true;
    return inspector.beginSave()?.requestId;
  }
  function endSaveRequest(requestId: string | undefined, ok: boolean): boolean {
    saving = false;
    return requestId ? inspector.resolved(requestId, { type: ok ? 'success' : 'error' }) : false;
  }

  async function finishAction(result: ActionResult, successText: string, onOk?: () => void): Promise<boolean> {
    const payload = actionPayload(result);
    if (result.type !== 'success' || !payload?.ok) {
      failed(payload, t('counters.toastFailed'));
      return false;
    }
    toast('success', successText);
    onOk?.();
    await reloadPage();
    return true;
  }

  const createSubmit: SubmitFunction = (input) => {
    attempted = true;
    if (!normalizeCounterName(draft?.name ?? '')) {
      input.cancel();
      void focusNameError();
      return;
    }
    const requestId = beginSaveRequest();
    return async ({ result }) => {
      const ok = result.type === 'success' && actionPayload(result)?.ok === true;
      const applied = endSaveRequest(requestId, ok);
      await finishAction(result, t('counters.toastCreated'), () => {
        if (applied) present(null, null);
      });
    };
  };

  const setSubmit: SubmitFunction = (input) => {
    attempted = true;
    if (!draft || parseCounterValue(draft.value) === null) {
      input.cancel();
      void focusFirstInvalid(setForm);
      return;
    }
    const requestId = beginSaveRequest();
    return async ({ result }) => {
      const ok = result.type === 'success' && actionPayload(result)?.ok === true;
      endSaveRequest(requestId, ok);
      await finishAction(result, t('counters.toastSet'));
    };
  };

  function counterMessage(name: string, message: string) {
    return expanded === name ? message : `${name} · ${message}`;
  }

  let renameForm = $state<HTMLFormElement | null>(null);
  const renaming = new SvelteSet<string>();

  function finishRename(result: ActionResult, name: string, next: string) {
    renaming.delete(name);
    const payload = actionPayload(result);
    if (result.type !== 'success' || !payload?.ok) {
      toast('danger', counterMessage(name, payload?.error ?? t('counters.toastFailed')));
      return;
    }
    toast('success', counterMessage(name, t('counters.toastRenamed')));
    items = items.map((c) => c.name === name ? { ...c, name: next } : c);
    if (expanded !== name) return;
    present(null, null);
    syncSelection(null);
  }

  const renameSubmit: SubmitFunction = (input) => {
    const target = selected?.name;
    if (!target || renaming.has(target)) return input.cancel();
    const next = normalizeCounterName(sub.renameValue);
    sub.renameError = !next ? t('counters.errName') : next === target ? t('counters.errRenameSame') : '';
    if (sub.renameError) {
      input.cancel();
      void focusFirstInvalid(document);
      return;
    }
    renaming.add(target);
    return ({ result }) => finishRename(result, target, next);
  };

  let resetTarget = $state<CounterDef | null>(null);
  let resetForm = $state<HTMLFormElement | null>(null);
  let resetting = $state(false);
  const resetSubmit: SubmitFunction = () => {
    resetting = true;
    return async ({ result }) => {
      resetting = false;
      resetTarget = null;
      await finishAction(result, t('counters.toastReset'));
    };
  };

  let addForm = $state<HTMLFormElement | null>(null);
  const badValue = $derived(sub.addAttempted && parseCounterValue(sub.addValue) === null);
  const addUserError = $derived(
    sub.addAttempted && selected?.scope !== 'command' && !sub.addUser.trim() ? t('counters.errAddUser') : undefined
  );
  const addCommandError = $derived(
    sub.addAttempted && selected?.scope !== 'viewer' && !normalizeCounterName(command)
      ? t('counters.errAddCommand')
      : undefined
  );
  type SubmittedValue = Pick<typeof sub, 'addUser' | 'addValue' | 'addCommand'> & { name: string };

  async function reportEntry(name: string, kind: 'success' | 'danger', message: string) {
    toast(kind, counterMessage(name, message));
    if (data.selected === name && kind === 'success') await reloadPage();
  }

  function entryAdded(result: ActionResult, submitted: typeof sub, value: SubmittedValue) {
    submitted.adding = false;
    const payload = actionPayload(result);
    if (result.type === 'success' && payload?.ok) {
      if (submitted.addUser === value.addUser) submitted.addUser = '';
      if (submitted.addValue === value.addValue) submitted.addValue = '0';
      submitted.savedCommand = value.addCommand.trim();
      submitted.addAttempted = false;
      return reportEntry(value.name, 'success', t('counters.toastAdded'));
    }
    const error = payload?.error;
    const message = error === 'unknown_user' ? t('counters.errUnknownUser') : (error ?? t('counters.toastFailed'));
    return reportEntry(value.name, 'danger', message);
  }

  const addSubmit: SubmitFunction = (input) => {
    if (sub.adding) return input.cancel();
    sub.addAttempted = true;
    const invalid = addUserError || addCommandError || badValue;
    if (!canAdd || invalid) {
      input.cancel();
      void focusFirstInvalid(addForm);
      return;
    }
    input.formData.set('command', command);
    input.formData.set('scope', selected?.scope ?? '');
    if (source) input.formData.set('source_id', source.value);
    input.keepQueryChanges = true;
    sub.adding = true;
    const name = String(input.formData.get('name'));
    const submitted = sub;
    const { addUser, addValue, addCommand } = sub;
    return ({ result }) => entryAdded(result, submitted, { name, addUser, addValue, addCommand });
  };

  const savingEntries = new SvelteMap<string, string>();

  function entryKey(e: CounterEntryView): string {
    return e.viewerId + ':' + e.command;
  }

  function editEntry(e: CounterEntryView, value: string) {
    const key = entryKey(e);
    if (value === e.value && savingEntries.get(data.selected) !== key) delete sub.entryEdits[key];
    else sub.entryEdits[key] = value;
  }

  function entryEditable(scope: CounterScope, e: CounterEntryView): boolean {
    return scope === 'command' ? e.command !== '' : e.viewerId !== '0';
  }

  function entryDraftValue(e: CounterEntryView): string | null {
    const raw = sub.entryEdits[entryKey(e)];
    if (raw === undefined || raw.trim() === '') return null;
    return parseCounterValue(raw);
  }

  function entryInvalid(e: CounterEntryView): boolean {
    const raw = sub.entryEdits[entryKey(e)];
    return raw !== undefined && raw.trim() !== '' && parseCounterValue(raw) === null;
  }

  const entryError = $derived(
    (data.entries ?? []).some(entryInvalid) ? t('counters.errValue') : ''
  );

  function entryDirty(e: CounterEntryView): boolean {
    const n = entryDraftValue(e);
    return n !== null && n !== e.value;
  }

  async function saveEntry(c: CounterDef, e: CounterEntryView) {
    const key = entryKey(e);
    const next = entryDraftValue(e);
    if (savingEntries.has(c.name)) return;
    if (next === null || next === e.value) return;
    const active = trackPage();
    const edits = sub.entryEdits;
    const submitted = edits[key];
    savingEntries.set(c.name, key);
    const payload = await postSet(c.name, next, e);
    savingEntries.delete(c.name);
    if (!(await active('path'))) return;
    if (!payload?.ok) return reportEntry(c.name, 'danger', payload?.error ?? t('counters.toastFailed'));
    if (edits[key] === submitted) delete edits[key];
    await reportEntry(c.name, 'success', t('counters.toastSet'));
  }

  function entryLabel(e: CounterEntryView): string {
    return e.viewerName || e.viewerLogin || e.command || e.viewerId;
  }

  let entryDeleteTarget = $state<CounterEntryView | null>(null);
  let entryDeleteForm = $state<HTMLFormElement | null>(null);
  let entryDeleting = $state(false);
  const entryDeleteSubmit: SubmitFunction = () => {
    entryDeleting = true;
    return async ({ result }) => {
      entryDeleting = false;
      entryDeleteTarget = null;
      await finishAction(result, t('counters.toastEntryRemoved'));
    };
  };

  let deleteTarget = $state<CounterDef | null>(null);
  let deleteForm = $state<HTMLFormElement | null>(null);
  let deleting = $state(false);
  async function finishDelete(result: ActionResult, target: CounterDef) {
    deleting = false;
    const payload = actionPayload(result);
    if (result.type !== 'success' || !payload?.ok) {
      items = [...items.filter((c) => c.name !== target.name), target];
      failed(payload, t('counters.toastFailed'));
      return;
    }
    toast('success', t('counters.toastDeleted'));
    if (data.selected === target.name) await goto('/counters', { reset: false });
  }

  const deleteSubmit: SubmitFunction = (input) => {
    const target = deleteTarget;
    if (!target) return input.cancel();
    deleting = true;
    items = items.filter((c) => c.name !== target.name);
    if (expanded === target.name) present(null, null);
    deleteTarget = null;
    return ({ result }) => finishDelete(result, target);
  };
</script>

{#snippet footer(saveLabel: string)}
  <EditorFooter
    status={inspector.status}
    dirty={inspector.dirty}
    {canSave}
    {saveLabel}
    cancelLabel={t('common.cancel')}
    savingLabel={t('counters.saving')}
    savedLabel={t('counters.saved')}
    errorLabel={t('counters.toastFailed')}
    dirtyLabel={t('counters.unsavedChanges')}
    onCancel={closeEditor}
  />
{/snippet}

{#snippet secHead(label: string)}
  <div class="sec-head"><Label mono as="span">{label}</Label></div>
{/snippet}

{#snippet renameBlock()}
  <div class="rename-row">
    <Input
      fill
      name="new_name"
      form="counter-rename-form"
      placeholder={t('counters.renamePh')}
      aria-label={t('counters.rename')}
      required
      invalid={!!sub.renameError}
      aria-invalid={sub.renameError ? 'true' : undefined}
      aria-describedby={sub.renameError ? 'counter-rename-err' : undefined}
      maxlength={64}
      bind:value={sub.renameValue}
    />
    <Button variant="ghost" busy={expanded !== null && renaming.has(expanded)} onclick={() => renameForm?.requestSubmit()}>
      {t('counters.rename')}
    </Button>
  </div>
  <FieldError id="counter-rename-err" message={sub.renameError} />
{/snippet}

<section class="screen active">
  <PageHead eyebrow={t('counters.eyebrow')} description={t('counters.description')}>
    {t('counters.titlePre')}<em>{t('counters.titleEm')}</em>
  </PageHead>

  {#if data.degraded}
    <AlertBanner>{t('counters.degraded')}</AlertBanner>
  {/if}

  <PageToolbar>
    {#snippet leading()}
      <SegmentedControl
        options={scopeOptions}
        bind:value={scopeLabelPicked}
        label={t('counters.filterAria')}
      />
    {/snippet}
    {#snippet trailing()}
      <div class="toolbar-search">
        <SearchInput fill placeholder={t('counters.searchPlaceholder')} bind:value={search} debounceMs={200} />
      </div>
      <Button variant="primary" onclick={openNew} disabled={expanded === NEW}>
        {t('counters.create')}
      </Button>
    {/snippet}
  </PageToolbar>

  <DeckLayout inspecting={expanded !== null}>
    <DeckList>
      {#if rows.length}
        <div role="list" aria-label={t('counters.listTitle')}>
          {#each rows as c, i (c.name)}
            <CounterRow
              counter={c}
              index={i + 1}
              expanded={expanded === c.name}
              onExpand={() => openCounter(c)}
              onDelete={() => (deleteTarget = c)}
            />
          {/each}
        </div>
      {:else if items.length === 0}
        <EmptyState title={t('counters.emptyTitle')} body={t('counters.emptySub')}>
          <Button variant="primary" onclick={openNew}>{t('counters.create')}</Button>
        </EmptyState>
      {:else}
        <EmptyState title={t('counters.noneMatch')}>
          <Button variant="secondary" onclick={clearFilters}>{t('counters.clearFilters')}</Button>
        </EmptyState>
      {/if}
    </DeckList>

    {#if expanded !== null}
      <InspectorSurface
        open
        title={inspectorTitle}
        controls="counter-inspector"
        closeLabel={t('common.cancel')}
        onClose={closeEditor}
      >
        {#if creating && draft}
          <form
            method="POST"
            action="?/create"
            class="ins-form"
            novalidate
            use:enhance={createSubmit}
            bind:this={createForm}
          >
            <Scroller fill padding="16px" smooth>
              <Field label={t('counters.fieldName')} error={nameError} errorId="counter-name-err">
                <Input
                  id="counter-name"
                  name="name"
                  placeholder={t('counters.fieldNamePh')}
                  maxlength={64}
                  bind:value={draft.name}
                  invalid={!!nameError}
                  aria-invalid={nameError ? 'true' : undefined}
                  aria-describedby={nameError ? 'counter-name-err' : undefined}
                  required
                />
              </Field>

              <Field label={t('counters.fieldScope')}>
                <Select
                  fill
                  name="scope" bind:value={draft.scope}
                  options={COUNTER_SCOPES.map((s) => ({ value: s, label: scopeLabel[s] }))}
                />
              </Field>
              <div class="hints">
                <Text size="xs" tone="muted">{t('counters.scopeHint')}</Text>
                <Text size="xs" tone="muted">{t('counters.scopeLocked')}</Text>
              </div>
            </Scroller>
            {@render footer(t('counters.create'))}
          </form>
        {:else if selected?.scope === 'channel' && draft}
          <form
            method="POST"
            action="?/set"
            class="ins-form"
            novalidate
            use:enhance={setSubmit}
            bind:this={setForm}
          >
            <input type="hidden" name="name" value={selected.name} />
            <Scroller fill padding="16px" smooth>
              <div class="ins-sub"><Text size="xs" tone="muted">{scopeLabel[selected.scope]}</Text></div>

              <div class="sec">
                <Field label={t('counters.colValue')} error={valueError} errorId="counter-value-err">
                  <span class="big-num" use:focusSelect>
                    <Input
                      fill
                      type="text"
                      inputmode="numeric"
                      name="value"
                      bind:value={draft.value}
                      invalid={!!valueError}
                      aria-invalid={valueError ? 'true' : undefined}
                      aria-describedby={valueError ? 'counter-value-err' : undefined}
                    />
                  </span>
                </Field>
              </div>

              <div class="sec sec-util">
                {@render secHead(t('counters.rename'))}
                {@render renameBlock()}
              </div>
            </Scroller>
            {@render footer(t('counters.set'))}
          </form>
        {:else if selected}
          {@const showViewer = selected.scope !== 'command'}
          {@const showSource = selected.scope !== 'viewer'}
          <div class="ins-form">
            <Scroller fill padding="16px" smooth>
              <div class="ins-sub"><Text size="xs" tone="muted">{scopeLabel[selected.scope]}</Text></div>

              <div class="sec">
                {@render secHead(t('counters.addTitle'))}
                <form
                  method="POST"
                  action="?/addEntry"
                  class="add"
                  novalidate
                  use:enhance={addSubmit}
                  bind:this={addForm}
                >
                  <input type="hidden" name="name" value={selected.name} />
                  {#if showViewer}
                    <Field label={t('counters.addUser')} error={addUserError} errorId="counter-add-user-err">
                      <Input
                        name="username"
                        placeholder={t('counters.addUserPh')}
                        maxlength={32}
                        required
                        invalid={!!addUserError}
                        aria-invalid={addUserError ? 'true' : undefined}
                        aria-describedby={addUserError ? 'counter-add-user-err' : undefined}
                        bind:value={sub.addUser}
                      />
                    </Field>
                  {/if}
                  {#if entriesReady && data.sourcesUnavailable}
                    <AlertBanner>{t('counters.sourcesUnavailable')}</AlertBanner>
                  {:else if sources.length > 1}
                    <Field label={t('counters.addCommand')} error={addCommandError} errorId="counter-add-command-err">
                      <Select
                        fill
                        required
                        bind:value={() => sourceID, (id: string) => sub.sourceID = id}
                        options={sources}
                        invalid={!!addCommandError}
                        aria-invalid={addCommandError ? 'true' : undefined}
                        aria-describedby={addCommandError ? 'counter-add-command-err' : undefined}
                      />
                    </Field>
                  {:else if showSource && canAdd && !sources.length}
                    <Field label={t('counters.addCommand')} error={addCommandError} errorId="counter-add-command-err">
                      <Input
                        name="command"
                        placeholder={t('counters.addCommandPh')}
                        maxlength={64}
                        required
                        invalid={!!addCommandError}
                        aria-invalid={addCommandError ? 'true' : undefined}
                        aria-describedby={addCommandError ? 'counter-add-command-err' : undefined}
                        bind:value={sub.addCommand}
                      />
                    </Field>
                  {/if}
                  <div class="add-foot">
                    <div class="add-val">
                      <Field label={t('counters.colValue')} error={badValue ? t('counters.errValue') : undefined}>
                        <Input fill type="text" inputmode="numeric" name="value" bind:value={sub.addValue} invalid={badValue} />
                      </Field>
                    </div>
                    <Button variant="secondary" type="submit" busy={sub.adding} disabled={!canAdd}>
                      {t('counters.add')}
                    </Button>
                  </div>
                </form>
              </div>

              {#if showViewer && canImport}
                <div class="sec">
                  <Disclosure summary={t('counters.importTitle')} bind:open={importOpen} onOpenChange={(open) => { if (open) importMounted = true; }}>
                    {#if importMounted}
                      {#key selected.name}
                        {#await loadImport() then { default: CounterImport }}
                          <CounterImport bind:dirty={importDirty} counter={selected} {command} sourceID={source?.value ?? ''}
                            onApplied={({ name, command, source_id }) => {
                              if (expanded !== name || source_id) return;
                              sub.savedCommand = command.trim();
                            }} />
                        {/await}
                      {/key}
                    {/if}
                  </Disclosure>
                </div>
              {/if}

              <div class="sec">
                <div class="sec-head">
                  <Label mono as="span">{t('counters.valuesTitle')}</Label>
                  {#if entriesReady && (data.entries ?? []).length}
                    <span class="sec-count"><Tag tone="bare">{(data.entries ?? []).length}</Tag></span>
                  {/if}
                </div>
                {#if !entriesReady}
                  <Text size="xs" tone="muted" role="status">{t('common.loading')}</Text>
                {:else if (data.entries ?? []).length === 0}
                  <Text size="xs" tone="muted">{t('counters.entriesEmpty')}</Text>
                {:else}
                  <Table label={t('counters.entriesTitle', { name: selected.name })}>
                    <caption class="bb-sr-only">{t('counters.entriesTitle', { name: selected.name })}</caption>
                    <thead>
                      <tr>
                        {#if showViewer}<th scope="col">{t('counters.colViewer')}</th>{/if}
                        {#if showSource}<th scope="col">{t('counters.colSource')}</th>{/if}
                        <th scope="col" class="r val-col">{t('counters.colValue')}</th>
                        <th scope="col" class="act-col"><span class="bb-sr-only">{t('counters.colActions')}</span></th>
                      </tr>
                    </thead>
                    <tbody>
                      {#each data.entries ?? [] as e (e.viewerId + ':' + e.command)}
                        <tr>
                          {#if showViewer}<th scope="row">{e.viewerName || e.viewerLogin || e.viewerId}</th>{/if}
                          {#if showSource}<td class="mut">{e.command || '·'}</td>{/if}
                          <td class="r val-col">
                            <span class="entry-edit">
                              {#if entryEditable(selected.scope, e)}
                                <Input
                                  align="end"
                                  inputmode="numeric"
                                  aria-label={t('counters.colValue')}
                                  invalid={entryInvalid(e)}
                                  aria-invalid={entryInvalid(e) ? 'true' : undefined}
                                  aria-describedby="counter-entry-err"
                                  value={sub.entryEdits[entryKey(e)] ?? e.value}
                                  oninput={(ev: Event & { currentTarget: HTMLInputElement }) => editEntry(e, ev.currentTarget.value)}
                                  onkeydown={(ev: KeyboardEvent) => {
                                    if (ev.key === 'Enter') void saveEntry(selected, e);
                                  }}
                                />
                                <span class="entry-check" class:off={!entryDirty(e)}>
                                  <IconButton
                                    size="sm"
                                    label={t('counters.set')}
                                    disabled={!entryDirty(e) || savingEntries.has(selected.name)}
                                    onclick={() => saveEntry(selected, e)}
                                  ><Icon name="check" size={15} /></IconButton>
                                </span>
                              {:else}
                                <span class="entry-ro">{formatCounterValue(e.value)}</span>
                                <span class="entry-slot" aria-hidden="true"></span>
                              {/if}
                            </span>
                          </td>
                          <td class="act-col">
                            {#if entryEditable(selected.scope, e)}
                              <IconButton
                                size="sm"
                                label={t('counters.entryDeleteAria', { name: entryLabel(e) })}
                                onclick={() => (entryDeleteTarget = e)}
                                tone="danger"
                              ><Icon name="trash" size={15} /></IconButton>
                            {/if}
                          </td>
                        </tr>
                      {/each}
                    </tbody>
                  </Table>
                  <div class="entry-err"><FieldError id="counter-entry-err" message={entryError} /></div>
                {/if}
              </div>

              <div class="sec sec-util">
                {@render secHead(t('counters.rename'))}
                {@render renameBlock()}
              </div>
            </Scroller>
            <Divider flush />
            <div class="ins-foot">
              <Button variant="ghost" onclick={closeEditor}>{t('common.cancel')}</Button>
              <Button onclick={() => (resetTarget = selected)} tone="danger">
                {t('counters.reset')}
              </Button>
            </div>
          </div>
        {/if}
      </InspectorSurface>
    {/if}
  </DeckLayout>
</section>

<ConfirmDialog
  open={discard.open}
  title={t('counters.discardTitle')}
  body={t('counters.discardBody')}
  confirmLabel={t('counters.discard')}
  cancelLabel={t('counters.keepEditing')}
  onCancel={discard.cancel}
  onConfirm={discard.confirm}
  tone="danger"
/>

<ConfirmDialog
  open={deleteTarget !== null}
  title={t('counters.deleteTitle')}
  body={t('counters.deleteBody', { name: deleteTarget?.name ?? '' })}
  confirmLabel={t('counters.del')}
  cancelLabel={t('common.cancel')}
  busy={deleting}
  onCancel={() => (deleteTarget = null)}
  onConfirm={() => deleteForm?.requestSubmit()}
  tone="danger"
/>
<form method="POST" action="?/delete" use:enhance={deleteSubmit} bind:this={deleteForm} hidden>
  <input type="hidden" name="name" value={deleteTarget?.name ?? ''} />
</form>

<form
  id="counter-rename-form"
  method="POST"
  action="?/rename"
  use:enhance={renameSubmit}
  bind:this={renameForm}
  hidden
>
  <input type="hidden" name="name" value={selected?.name ?? ''} />
</form>

<ConfirmDialog
  open={resetTarget !== null}
  title={t('counters.resetTitle')}
  body={t('counters.resetBody', { name: resetTarget?.name ?? '' })}
  confirmLabel={t('counters.reset')}
  cancelLabel={t('common.cancel')}
  busy={resetting}
  onCancel={() => (resetTarget = null)}
  onConfirm={() => resetForm?.requestSubmit()}
  tone="danger"
/>
<form method="POST" action="?/set" use:enhance={resetSubmit} bind:this={resetForm} hidden>
  <input type="hidden" name="name" value={resetTarget?.name ?? ''} />
  <input type="hidden" name="value" value="0" />
</form>

<ConfirmDialog
  open={entryDeleteTarget !== null}
  title={t('counters.entryDeleteTitle')}
  body={t('counters.entryDeleteBody', { name: entryDeleteTarget ? entryLabel(entryDeleteTarget) : '' })}
  confirmLabel={t('counters.remove')}
  cancelLabel={t('common.cancel')}
  busy={entryDeleting}
  onCancel={() => (entryDeleteTarget = null)}
  onConfirm={() => entryDeleteForm?.requestSubmit()}
  tone="danger"
/>
<form method="POST" action="?/deleteEntry" use:enhance={entryDeleteSubmit} bind:this={entryDeleteForm} hidden>
  <input type="hidden" name="name" value={selected?.name ?? ''} />
  <input
    type="hidden"
    name="viewer_id"
    value={entryDeleteTarget && entryDeleteTarget.viewerId !== '0' ? entryDeleteTarget.viewerId : ''}
  />
  <input type="hidden" name="command" value={entryDeleteTarget?.command ?? ''} />
</form>

<style>
  .toolbar-search { width: 220px; max-width: 100%; }

  .rename-row { display: flex; align-items: center; gap: 8px; }

  .ins-form { display: flex; flex-direction: column; min-height: 0; flex: 1; }
  .ins-foot {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: var(--bb-space-2);
    padding: var(--bb-space-3) var(--bb-space-4);
    background: var(--bb-bg-1);
    flex: none;
  }

  .entry-err { min-height: 24px; }

  .ins-sub { margin: 0 0 16px; }

  .sec { padding: 0 0 16px; }
  .sec + .sec { padding-top: 16px; }
  .sec-util { --input-fs: var(--bb-text-xs); }

  .sec-head { display: flex; align-items: center; gap: 8px; margin: 0 0 12px; }
  .sec-count { display: inline-flex; font-variant-numeric: tabular-nums; }

  .big-num { display: block; max-width: 160px; --input-fs: var(--bb-text-md); }

  .hints { display: flex; flex-direction: column; gap: 8px; }

  .val-col { width: 128px; }
  .act-col { width: 32px; padding-left: 4px; padding-right: 0; text-align: right; }

  .entry-edit {
    --input-w: 90px;
    display: grid;
    grid-template-columns: minmax(0, 1fr) 28px;
    align-items: center;
    gap: 6px;
    justify-items: end;
  }
  .entry-ro {
    width: 90px;
    text-align: right;
    font-variant-numeric: tabular-nums;
    color: var(--bb-white);
  }
  .entry-slot { width: 28px; height: 28px; }
  .entry-check { display: inline-flex; }
  .entry-check.off { visibility: hidden; }

  .add { --field-mb: 12px; }
  .add-foot { display: flex; align-items: flex-end; gap: var(--bb-space-2); }
  .add-val { flex: none; width: 96px; --field-mb: 0; }

  @media (max-width: 760px) {
    .toolbar-search { width: 100%; }
  }
</style>
