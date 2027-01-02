<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import VisuallyHidden from '@bagel/ui/svelte/VisuallyHidden.svelte';
	import '@bagel/ui/styles/elements/layout.css';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import { untrack } from 'svelte';
  import { createInspector } from '@bagel/ui/svelte/inspector';
  import { enhance, type SubmitFunction } from '$app/forms';
  import { invalidateAll } from '$app/navigation';
  import { isShortcut } from '@bagel/ui/lib/hotkeys';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import EditorFooter from '@bagel/ui/svelte/EditorFooter.svelte';
  import InspectorSurface from '@bagel/ui/svelte/InspectorSurface.svelte';
  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import ModulePageHead from '#lib/components/modules/ModulePageHead.svelte';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import PageToolbar from '@bagel/ui/svelte/PageToolbar.svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import DeckLayout from '@bagel/ui/svelte/DeckLayout.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import { createDiscardGuard } from '@bagel/ui/svelte/discard-guard';
  import { focusFirstInvalid } from '@bagel/ui/svelte/forms';
  import { toast } from '@bagel/ui/svelte/toast';
  import {
    getI18n,
    MasterToggle,
    actionPayload,
    toastFailure,
    type ActionOk
  } from '@bagel/kit';
  import { QUOTES_MODULE } from '@bagel/kit/catalog/quotes';
  import { MOD } from '@bagel/kit/catalog';
  import type { QuoteView } from '#lib/wire/quotes';
  import QuoteRow from '#lib/components/quotes/QuoteRow.svelte';
  import QuoteEditor from '#lib/components/quotes/QuoteEditor.svelte';
  import ModuleCommandList from '#lib/components/modules/ModuleCommandList.svelte';
  import { createTriggerToggle, reseedOnChange } from '#lib/client-actions.svelte';
  import { rebaseFields } from '#lib/changed-fields';

  let data = $props();
  const { t } = getI18n();

  // svelte-ignore state_referenced_locally
  let quotes = $state<QuoteView[]>(data.quotes ?? []);
  // svelte-ignore state_referenced_locally
  let enabled = $state<boolean>(data.enabled ?? false);
  // svelte-ignore state_referenced_locally
  let addPerm = $state<string>(data.addPerm ?? 'mod');
  // svelte-ignore state_referenced_locally
  let editPerm = $state<string>(data.editPerm ?? 'mod');
  // svelte-ignore state_referenced_locally
  let savedPerm = { add: addPerm, edit: editPerm };
  reseedOnChange(() => data.quotes, (next) => {
    quotes = next ?? [];
  });
  reseedOnChange(() => data.enabled, (next) => {
    enabled = next ?? false;
  });
  reseedOnChange(() => data.addPerm, (next) => {
    addPerm = next ?? 'mod';
    savedPerm.add = addPerm;
  });
  reseedOnChange(() => data.editPerm, (next) => {
    editPerm = next ?? 'mod';
    savedPerm.edit = editPerm;
  });

  const quoteCommands = QUOTES_MODULE.commands ?? [];
  const triggers = createTriggerToggle(
    () => data.disabledTriggers ?? '',
    () => toast('danger', t('modules.saveFailed'))
  );

  const permOptions = [
    { value: 'mod', label: t('quotes.permMod') },
    { value: 'vip', label: t('quotes.permVip') },
    { value: 'sub', label: t('quotes.permSub') },
    { value: 'everyone', label: t('quotes.permEveryone') }
  ];

  let search = $state('');
  const searching = $derived(search.trim().length > 0);
  const rows = $derived(
    quotes
      .filter((q) => {
        const needle = search.trim().toLowerCase();
        if (!needle) return true;
        return (
          String(q.number).includes(needle) ||
          q.text.toLowerCase().includes(needle) ||
          (q.added_by ?? '').toLowerCase().includes(needle)
        );
      })
      .toSorted((a, b) => b.number - a.number)
  );

  type QuoteActionOk = ActionOk & { code?: string; quote?: QuoteView; number?: number };
  type QuoteDraft = { text: string; quoteDate: string };
  const failed = toastFailure(toast);

  function todayInput(): string {
    const now = new Date();
    const year = now.getFullYear();
    const month = String(now.getMonth() + 1).padStart(2, '0');
    const day = String(now.getDate()).padStart(2, '0');
    return `${year}-${month}-${day}`;
  }

  function snippet(text: string): string {
    const clean = text.trim();
    return clean.length > 48 ? `${clean.slice(0, 48).trimEnd()}…` : clean;
  }

  const NEW = '__new__';
  const inspector = createInspector<QuoteDraft>();
  let draft = $state<QuoteDraft | null>(null);
  let busy = $state(false);
  let validationAttempted = $state(false);
  let formEl = $state<HTMLFormElement | null>(null);
  let editorSession = $state(0);

  $effect(() => {
    const snap = draft ? { ...draft } : null;
    if (snap) untrack(() => inspector.edit(snap));
  });

  const creating = $derived(inspector.selectedId === NEW);
  const canSave = $derived(creating || inspector.dirty);
  const selectedQuote = $derived(
    inspector.selectedId && !creating
      ? (quotes.find((quote) => String(quote.number) === inspector.selectedId) ?? null)
      : null
  );

  const discard = createDiscardGuard(() => inspector.dirty, () => {
    inspector.reset();
    draft = null;
  });
  const guarded = discard.guard;

  function present(id: string, next: QuoteDraft) {
    validationAttempted = false;
    inspector.open(id, { ...next });
    draft = { ...next };
    editorSession++;
  }
  function quoteDraft(quote: QuoteView): QuoteDraft {
    return { text: quote.text, quoteDate: quote.created_at.slice(0, 10) };
  }
  function openNew() {
    guarded(() => present(NEW, { text: '', quoteDate: todayInput() }));
  }
  function openQuote(quote: QuoteView) {
    if (inspector.selectedId === String(quote.number)) {
      closeInspector();
      return;
    }
    guarded(() => present(String(quote.number), quoteDraft(quote)));
  }
  function closeInspector() {
    guarded(() => {
      validationAttempted = false;
      inspector.reset();
      draft = null;
    });
  }
  function clearSearch() {
    search = '';
  }

  function invalidDraft(d: QuoteDraft | null): boolean {
    return !d || !d.text.trim() || !/^\d{4}-\d{2}-\d{2}$/.test(d.quoteDate);
  }

  const saveSubmit: SubmitFunction = (input) => {
    if (invalidDraft(draft)) {
      validationAttempted = true;
      input.cancel();
      void focusFirstInvalid(formEl);
      return;
    }
    const opened = inspector.state.committed;
    const save = inspector.beginSave();
    const requestId = save?.requestId;
    const wasCreating = creating;
    busy = true;
    return async ({ result }) => {
      busy = false;
      const payload = actionPayload<QuoteActionOk>(result);
      const ok = result.type === 'success' && payload?.ok === true;
      const saved = !wasCreating && payload?.quote ? quoteDraft(payload.quote) : undefined;
      const applied = requestId ? inspector.resolved(requestId, ok ? { type: 'success', committed: saved } : { type: 'error' }) : false;
      if (applied && saved && draft?.text === save?.snapshot.text && saved.text !== draft?.text) draft = { ...draft, text: saved.text } as QuoteDraft;
      if (opened && payload?.code === 'conflict') {
        toast('danger', t('quotes.errChanged'));
        await keepEditsOnLatest(opened);
        return;
      }
      if (!ok) {
        failed(payload, t(wasCreating ? 'quotes.toastAddFailed' : 'quotes.toastEditFailed'));
        return;
      }
      toast('success', t(wasCreating ? 'quotes.toastAdded' : 'quotes.toastEdited'));
      if (wasCreating && applied) {
        settleCreated(payload?.quote);
      } else if (payload?.quote) {
        const updated = payload.quote;
        quotes = quotes.map((quote) => (quote.number === updated.number ? updated : quote));
      }
      await invalidateAll();
    };
  };

  async function keepEditsOnLatest(opened: QuoteDraft) {
    const id = inspector.selectedId;
    await invalidateAll();
    const latest = (data.quotes as QuoteView[] | undefined)?.find((quote) => String(quote.number) === id);
    if (!latest || !draft || inspector.selectedId !== id) return;
    const next = rebaseFields(opened, $state.snapshot(draft), quoteDraft(latest));
    present(String(latest.number), quoteDraft(latest));
    draft = next;
  }

  function settleCreated(created: QuoteView | undefined) {
    const latest = inspector.dirty ? draft : null;
    if (created && latest) {
      quotes = [...quotes.filter((quote) => quote.number !== created.number), created];
      inspector.open(String(created.number), quoteDraft(created));
      inspector.edit({ ...latest });
      return;
    }
    inspector.reset();
    draft = null;
  }

  let permPending = $state<'add' | 'edit' | null>(null);
  function permSubmitFor(kind: 'add' | 'edit', set: (value: string) => void): SubmitFunction {
    return () => {
      permPending = kind;
      return async ({ result }) => {
        permPending = null;
        const payload = actionPayload<QuoteActionOk>(result);
        if (result.type === 'success' && payload?.ok) {
          savedPerm[kind] = kind === 'add' ? addPerm : editPerm;
          return;
        }
        set(savedPerm[kind]);
        failed(payload, t('quotes.toastPermFailed'));
      };
    };
  }
  let addPermForm = $state<HTMLFormElement | null>(null);
  let editPermForm = $state<HTMLFormElement | null>(null);
  const addPermSubmit = permSubmitFor('add', (value) => (addPerm = value));
  const editPermSubmit = permSubmitFor('edit', (value) => (editPerm = value));
  function onAddPermChange(e: Event) {
    addPerm = (e.currentTarget as HTMLSelectElement).value;
    addPermForm?.requestSubmit();
  }
  function onEditPermChange(e: Event) {
    editPerm = (e.currentTarget as HTMLSelectElement).value;
    editPermForm?.requestSubmit();
  }

  let deleteTarget = $state<QuoteView | null>(null);
  let deleting = $state(false);
  let deleteForm = $state<HTMLFormElement | null>(null);
  const deleteSubmit: SubmitFunction = () => {
    deleting = true;
    return async ({ result }) => {
      deleting = false;
      const target = deleteTarget;
      deleteTarget = null;
      const payload = actionPayload<QuoteActionOk>(result);
      if (result.type === 'success' && payload?.ok) {
        if (target) {
          quotes = quotes.filter((quote) => quote.number !== target.number);
          if (inspector.selectedId === String(target.number)) {
            inspector.reset();
            draft = null;
          }
          toast('success', t('quotes.toastDeleted'));
        }
        await invalidateAll();
        return;
      }
      failed(payload, t('quotes.toastDeleteFailed'));
      if (result.status === 404) await invalidateAll();
    };
  };

  function onKey(e: KeyboardEvent) {
    if (!isShortcut(e, { alt: true })) return;
    if (e.key === '/') {
      e.preventDefault();
      document.getElementById('quotes-search')?.focus();
    } else if (e.key === 'n' || e.key === 'N') {
      e.preventDefault();
      openNew();
    }
  }
</script>

<section class="screen active quotes" aria-label={t('quotes.eyebrow')}>
  <ModulePageHead id={MOD.quotes} description={t('quotes.description')}>
    {t('quotes.titlePre')}<em>{t('quotes.titleEm')}</em>
    {#snippet trailing()}
      <MasterToggle
        action="?/toggle"
        bind:enabled
        label={t('quotes.botOn')}
        hint={t('quotes.botOnHint')}
        ariaLabel={t('quotes.botOn')}
        failMessage={t('quotes.toastToggleFailed')}
      />
    {/snippet}
  </ModulePageHead>

  {#if data.degraded}
    <AlertBanner>{t('quotes.degraded')}</AlertBanner>
  {/if}

  <PageToolbar>
    {#snippet leading()}
      <div class="toolbar-search">
        <SearchInput id="quotes-search" aria-label={t('quotes.searchLabel')} autocomplete="off"
          placeholder={t('quotes.searchLabel')} clearLabel={t('quotes.searchClear')} bind:value={search} fill />
      </div>
    {/snippet}
    {#snippet trailing()}
      <Button variant="primary" onclick={openNew} disabled={creating}>
        <Icon name="plus" size={16} />
        <bb-fit>{t('quotes.newQuote')}</bb-fit>
      </Button>
    {/snippet}
  </PageToolbar>

  <VisuallyHidden as="p" role="status" aria-live="polite">
    {searching ? t('quotes.resultsCount', { n: rows.length }) : ''}
  </VisuallyHidden>

  <DeckLayout easeOpen inspecting={inspector.isOpen}>
    <DeckList plain>
      {#if rows.length}
        <ul class="bb-list" aria-label={t('quotes.listLabel')}>
          {#each rows as quote (quote.number)}
            <QuoteRow
              {quote}
              expanded={inspector.selectedId === String(quote.number)}
              onExpand={() => openQuote(quote)}
              onDelete={() => (deleteTarget = quote)}
            />
          {/each}
        </ul>
      {:else if quotes.length === 0}
        <EmptyState title={t('quotes.emptyTitle')} body={t('quotes.emptySub')} />
      {:else}
        <EmptyState title={t('quotes.noneMatch')}>
          <Button variant="secondary" onclick={clearSearch}>{t('quotes.searchClear')}</Button>
        </EmptyState>
      {/if}
    </DeckList>

    {#if inspector.isOpen && draft}
      <InspectorSurface
        open
        title={creating ? t('quotes.newQuote') : t('quotes.editQuote')}
        controls="quote-inspector"
        closeLabel={t('common.cancel')}
        onClose={closeInspector}
      >
        <form
          method="POST"
          action={creating ? '?/add' : '?/edit'}
          novalidate
          use:enhance={saveSubmit}
          class="inspector-form"
          bind:this={formEl}
        >
          {#if selectedQuote}
            <input type="hidden" name="number" value={selectedQuote.number} />
            <input type="hidden" name="before_text" value={inspector.state.committed?.text ?? ''} />
            <input type="hidden" name="before_date" value={inspector.state.committed?.quoteDate ?? ''} />
          {/if}
          <Scroller fill padding="16px" smooth>
            {#key editorSession}
              <QuoteEditor bind:draft attempted={validationAttempted} addedBy={selectedQuote?.added_by ?? ''} />
            {/key}
          </Scroller>
          <EditorFooter
            status={inspector.status}
            dirty={inspector.dirty}
            {canSave}
            saveLabel={creating ? t('quotes.addBtn') : t('quotes.editBtn')}
            cancelLabel={t('common.cancel')}
            savingLabel={t('quotes.saving')}
            savedLabel={t('quotes.saved')}
            errorLabel={t(creating ? 'quotes.toastAddFailed' : 'quotes.toastEditFailed')}
            dirtyLabel={t('quotes.unsavedChanges')}
            onCancel={closeInspector}
          />
        </form>
      </InspectorSurface>
    {/if}
  </DeckLayout>

  <section class="permissions" aria-labelledby="quotes-perms-h">
    <div class="perm-copy">
      <Heading level={5} as="h2" id="quotes-perms-h">{t('quotes.permsTitle')}</Heading>
      <Text size="sm" tone="muted">{t('quotes.permsHint')}</Text>
    </div>
    <div class="perm-grid">
      <form method="POST" action="?/perm" use:enhance={addPermSubmit} bind:this={addPermForm}>
        <input type="hidden" name="kind" value="add" />
        <Field label={t('quotes.permLabel')}>
          <Select
            fill
            name="perm" value={addPerm} onchange={onAddPermChange} disabled={permPending !== null}
            aria-busy={permPending === 'add'}
            options={permOptions}
          />
        </Field>
      </form>

      <form method="POST" action="?/perm" use:enhance={editPermSubmit} bind:this={editPermForm}>
        <input type="hidden" name="kind" value="edit" />
        <Field label={t('quotes.permEditLabel')}>
          <Select
            fill
            name="perm" value={editPerm} onchange={onEditPermChange} disabled={permPending !== null}
            aria-busy={permPending === 'edit'}
            options={permOptions}
          />
        </Field>
      </form>
    </div>
  </section>

  {#if quoteCommands.length}
    <div class="cmd-block">
      <DeckList plain>
        <ModuleCommandList
          moduleId={MOD.quotes}
          commands={quoteCommands}
          headingId="quotes-cmds-h"
          disabledTriggers={triggers.value}
          status={triggers.status}
          onDisabledTriggersChange={triggers.save}
        />
      </DeckList>
    </div>
  {/if}
</section>

<svelte:window onkeydown={onKey} />

<ConfirmDialog
  open={discard.open}
  title={t('quotes.discardTitle')}
  body={t('quotes.discardBody')}
  confirmLabel={t('quotes.discard')}
  cancelLabel={t('quotes.keepEditing')}
  onCancel={discard.cancel}
  onConfirm={discard.confirm}
  tone="danger"
/>
<ConfirmDialog
  open={deleteTarget !== null}
  title={t('quotes.deleteTitle')}
  body={deleteTarget ? t('quotes.deleteBodyNamed', { snippet: snippet(deleteTarget.text) }) : undefined}
  confirmLabel={t('quotes.del')}
  cancelLabel={t('common.cancel')}
  busy={deleting}
  onCancel={() => (deleteTarget = null)}
  onConfirm={() => deleteForm?.requestSubmit()}
  tone="danger"
/>
<form method="POST" action="?/delete" use:enhance={deleteSubmit} bind:this={deleteForm} hidden>
  <input type="hidden" name="number" value={deleteTarget?.number ?? ''} />
  <input type="hidden" name="text" value={deleteTarget?.text ?? ''} />
</form>

<style>
  .quotes { container-type: inline-size; --section-gap: clamp(28px, 4vw, 52px); }
  .permissions {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1.45fr);
    align-items: center;
    gap: var(--section-gap);
    margin-top: var(--section-gap);
  }
  .perm-copy { display: grid; gap: 8px; }
  .perm-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--bb-space-4);
    align-items: end;
    --field-mb: 0;
  }
  .cmd-block { margin-top: var(--section-gap); }
  .toolbar-search { flex: 1 1 calc(100% - 220px); min-width: 0; }
  .inspector-form { display: flex; flex-direction: column; min-height: 0; flex: 1; }
  @container (max-width: 740px) {
    .permissions { grid-template-columns: minmax(0, 1fr); gap: 16px; }
  }
  @container (max-width: 480px) {
    .perm-grid { grid-template-columns: minmax(0, 1fr); }
    .toolbar-search { flex-basis: 100%; }
  }
</style>
